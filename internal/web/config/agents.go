package config

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"gopkg.in/yaml.v3"
)

var agentID = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)

// LoadAgentGraphs resolves the graphs for each configured dashboard.
// Agents using the same file share its definitions. Treat them as immutable.
func LoadAgentGraphs(cfg *SystemConfig, configPath, graphsPath string) (map[string][]Graph, error) {
	sets := make(map[string][]Graph, len(cfg.Agents))
	loaded := make(map[string][]Graph)
	for id, agent := range cfg.Agents {
		path := graphsPath
		if agent.Graphs != "" {
			path = agent.Graphs
			if !filepath.IsAbs(path) {
				path = filepath.Join(filepath.Dir(configPath), path)
			}
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, fmt.Errorf("agent %q graphs %q: %w", id, path, err)
		}
		if _, ok := loaded[abs]; !ok {
			graphs, err := LoadGraphs(abs)
			if err != nil {
				return nil, fmt.Errorf("agent %q: %w", id, err)
			}
			loaded[abs] = graphs.Graphs
		}
		sets[id] = loaded[abs]
	}
	return sets, nil
}

// Read fields as nodes to distinguish omission from null, prevent implicit
// scalar conversions and report the full path of a malformed setting.
func systemFields(node *yaml.Node, scope string, allowed ...string) (map[string]*yaml.Node, error) {
	if node == nil {
		return nil, nil
	}
	if node.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%s must be a map", scope)
	}
	fields := make(map[string]*yaml.Node, len(node.Content)/2)
	for i := 0; i < len(node.Content); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		name := key.Value
		if key.Kind != yaml.ScalarNode || key.Tag == "!!null" || (len(allowed) > 0 && !slices.Contains(allowed, name)) {
			return nil, fmt.Errorf("unknown field %s.%s", scope, name)
		}
		if fields[name] != nil {
			return nil, fmt.Errorf("duplicate field %s.%s", scope, name)
		}
		if value.Kind == yaml.AliasNode {
			value = value.Alias
		}
		fields[name] = value
	}
	return fields, nil
}

func parseSystem(root *yaml.Node) (*SystemConfig, error) {
	fields, err := systemFields(root, "config", "agent", "agents", "ui", "refresh")
	if err != nil {
		return nil, err
	}
	if fields["agent"] != nil && fields["agents"] != nil {
		return nil, fmt.Errorf("agent and agents cannot be combined")
	}
	cfg := &SystemConfig{Agents: make(map[string]AgentConfig)}
	if fields["agents"] == nil {
		cfg.Agent, err = parseAgent(fields["agent"], "agent", true)
		if err != nil {
			return nil, err
		}
		cfg.Agents["default"] = cfg.Agent
	} else {
		entries, err := systemFields(fields["agents"], "agents")
		if err != nil {
			return nil, err
		}
		if len(entries) == 0 {
			return nil, fmt.Errorf("agents cannot be empty")
		}
		for id, entry := range entries {
			if !agentID.MatchString(id) || id == "." || id == ".." {
				return nil, fmt.Errorf("invalid agent ID %q in agents", id)
			}
			agent, err := parseAgent(entry, "agents."+id, false)
			if err != nil {
				return nil, err
			}
			cfg.Agents[id] = agent
		}
	}
	ui, err := systemFields(fields["ui"], "ui", "listen")
	if err != nil {
		return nil, err
	}
	if listen := ui["listen"]; listen != nil {
		if listen.Kind != yaml.ScalarNode || listen.Tag != "!!str" {
			return nil, fmt.Errorf("ui.listen must be a string")
		}
		cfg.UI.Listen = listen.Value
	}
	if cfg.UI.Listen == "" {
		cfg.UI.Listen = defaultUIListen
	}
	refresh, err := systemFields(fields["refresh"], "refresh", "interval", "agent_healthcheck_interval")
	if err != nil {
		return nil, err
	}
	cfg.Refresh.Interval, err = positiveDuration(refresh["interval"], "refresh.interval")
	if err != nil {
		return nil, err
	}
	cfg.Refresh.AgentHealthcheckInterval, err = positiveDuration(refresh["agent_healthcheck_interval"], "refresh.agent_healthcheck_interval")
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func parseAgent(node *yaml.Node, scope string, legacy bool) (AgentConfig, error) {
	keys := []string{"host", "port", "timeout"}
	if !legacy {
		keys = append(keys, "description", "environment", "group", "graphs")
	}
	fields, err := systemFields(node, scope, keys...)
	if err != nil {
		return AgentConfig{}, err
	}
	a := AgentConfig{Port: defaultAgentPort}
	for name, dst := range map[string]*string{
		"host": &a.Host, "description": &a.Description, "group": &a.Group,
		"environment": &a.Environment, "graphs": &a.Graphs,
	} {
		if v := fields[name]; v != nil {
			if v.Kind != yaml.ScalarNode || v.Tag != "!!str" {
				return AgentConfig{}, fmt.Errorf("%s.%s must be a string", scope, name)
			}
			*dst = v.Value
		}
	}
	if legacy && a.Host == "" {
		a.Host = defaultAgentHost
	}
	if strings.TrimSpace(a.Group) == "" {
		a.Group = "Default"
	}
	if port := fields["port"]; port != nil {
		if port.Kind != yaml.ScalarNode || port.Tag != "!!int" || port.Decode(&a.Port) != nil || a.Port < 1 || a.Port > 65535 {
			return AgentConfig{}, fmt.Errorf("%s.port must be an integer from 1 to 65535", scope)
		}
	}
	if !validAgentHost(a.Host, a.Port) {
		return AgentConfig{}, fmt.Errorf("%s.host must be a hostname or IP address without a port", scope)
	}
	a.Timeout, err = positiveDuration(fields["timeout"], scope+".timeout")
	return a, err
}

func validAgentHost(host string, port int) bool {
	if host == "" || strings.ContainsAny(host, "/\\@?#") ||
		strings.IndexFunc(host, unicode.IsSpace) >= 0 || strings.IndexFunc(host, unicode.IsControl) >= 0 {
		return false
	}
	if strings.ContainsAny(host, "[]:%") {
		if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
			host = host[1 : len(host)-1]
		}
		ip, err := netip.ParseAddr(host)
		if err != nil || !ip.Is6() {
			return false
		}
	}
	// The HTTP client serializes its base URL and parses it again for each
	// request. Reject host escapes that cannot survive that round trip.
	base := url.URL{Scheme: "http", Host: net.JoinHostPort(host, strconv.Itoa(port))}
	parsed, err := url.Parse(base.String())
	return err == nil && parsed.Host == base.Host
}

func positiveDuration(node *yaml.Node, field string) (*Duration, error) {
	if node == nil {
		return nil, nil
	}
	var d Duration
	if err := d.UnmarshalYAML(node); err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	if d.Duration <= 0 {
		return nil, fmt.Errorf("%s must be a positive duration, got %s", field, d.Duration)
	}
	return &d, nil
}
