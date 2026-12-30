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

	"github.com/bazaruzero/yama/internal/config"
	"gopkg.in/yaml.v3"
)

// Only echo ordinary identifiers in errors. A malformed key may contain a URL.
var identifier = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)

// AgentGraphError identifies the configured agent whose graphs failed to load.
type AgentGraphError struct {
	AgentID string
	Err     error
}

func (e *AgentGraphError) Error() string {
	return fmt.Sprintf("agent %q: %v", e.AgentID, e.Err)
}

// Unwrap exposes the underlying configuration error.
func (e *AgentGraphError) Unwrap() error { return e.Err }

func graphPath(configPath, graphsPath, override string) (string, error) {
	if override != "" {
		graphsPath = override
		if !filepath.IsAbs(graphsPath) {
			graphsPath = filepath.Join(filepath.Dir(configPath), graphsPath)
		}
	}
	path, err := filepath.Abs(graphsPath)
	if err != nil {
		return "", fmt.Errorf("resolve graphs config %q: %w", DiagnosticPath(graphsPath), fileCause(err))
	}
	return path, nil
}

// LogInputs protects system settings, TLS files, CLI graphs and graph overrides
// from log creation, rotation and archive maintenance.
func (cfg *SystemConfig) LogInputs(configPath, graphsPath string) ([]string, error) {
	common, err := graphPath(configPath, graphsPath, "")
	if err != nil {
		return nil, err
	}
	// Keep the exact system path passed to os.ReadFile, including symlink/.. steps.
	inputs := []string{configPath, common}
	if h := cfg.HTTPS; h != nil {
		inputs = append(inputs, h.ServerCert, h.ServerKey)
		if h.CACert != "" {
			inputs = append(inputs, h.CACert)
		}
	}
	seen := map[string]bool{common: true}
	for id, agent := range cfg.Agents {
		if agent.Graphs == "" {
			continue
		}
		path, err := graphPath(configPath, graphsPath, agent.Graphs)
		if err != nil {
			return nil, &AgentGraphError{AgentID: id, Err: err}
		}
		if !seen[path] {
			inputs = append(inputs, path)
			seen[path] = true
		}
	}
	return inputs, nil
}

// LoadAgentGraphs resolves the graphs for each configured dashboard.
// Agents using the same file share its definitions. Treat them as immutable.
func LoadAgentGraphs(cfg *SystemConfig, configPath, graphsPath string) (map[string]GraphsConfig, error) {
	sets := make(map[string]GraphsConfig, len(cfg.Agents))
	loaded := make(map[string]GraphsConfig)
	for id, agent := range cfg.Agents {
		abs, err := graphPath(configPath, graphsPath, agent.Graphs)
		if err != nil {
			return nil, &AgentGraphError{AgentID: id, Err: err}
		}
		if _, ok := loaded[abs]; !ok {
			graphs, err := LoadGraphs(abs)
			if err != nil {
				return nil, &AgentGraphError{AgentID: id, Err: err}
			}
			loaded[abs] = *graphs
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
		if scope == "agents" && (!identifier.MatchString(name) || name == "." || name == "..") {
			return nil, fmt.Errorf("invalid agent ID in agents at line %d", key.Line)
		}
		if key.Kind != yaml.ScalarNode || key.Tag == "!!null" || !identifier.MatchString(name) {
			return nil, fmt.Errorf("invalid field name in %s at line %d", scope, key.Line)
		}
		if len(allowed) > 0 && !slices.Contains(allowed, name) {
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

func parseSystem(root *yaml.Node, configPath string) (*SystemConfig, error) {
	fields, err := systemFields(root, "config", "agent", "agents", "ui", "https", "refresh", "log", "export")
	if err != nil {
		return nil, err
	}
	if fields["agent"] != nil && fields["agents"] != nil {
		return nil, fmt.Errorf("agent and agents cannot be combined")
	}
	cfg := &SystemConfig{Agents: make(map[string]AgentConfig)}
	if fields["https"] != nil {
		cfg.HTTPS, err = parseHTTPS(fields["https"], configPath)
		if err != nil {
			return nil, err
		}
	}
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
			agent, err := parseAgent(entry, "agents."+id, false)
			if err != nil {
				return nil, err
			}
			cfg.Agents[id] = agent
		}
	}
	ui, err := systemFields(fields["ui"], "ui", "listen", "name")
	if err != nil {
		return nil, err
	}
	for key, dest := range map[string]*string{"listen": &cfg.UI.Listen, "name": &cfg.UI.Name} {
		if v := ui[key]; v != nil {
			if v.Kind != yaml.ScalarNode || v.Tag != "!!str" {
				return nil, fmt.Errorf("ui.%s must be a string", key)
			}
			*dest = v.Value
		}
	}
	if cfg.UI.Listen == "" {
		cfg.UI.Listen = defaultUIListen
	}
	if strings.TrimSpace(cfg.UI.Name) != "" && !SafeLogName(cfg.UI.Name) {
		return nil, fmt.Errorf("ui.name must be a plain display name")
	}
	port, err := cfg.UI.listenPort()
	if err != nil && strings.TrimSpace(cfg.UI.Name) == "" {
		return nil, err
	}
	cfg.Log, err = config.DashboardLogging(fields["log"], cfg.UI.Name, port)
	if err != nil {
		return nil, err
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
	export, err := systemFields(fields["export"], "export", "max_size", "timeout")
	if err != nil {
		return nil, err
	}
	if size := export["max_size"]; size != nil {
		if err := config.SizeField(&cfg.Export.MaxSize)(size, "export.max_size"); err != nil {
			return nil, err
		}
	}
	cfg.Export.Timeout, err = positiveDuration(export["timeout"], "export.timeout")
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func parseHTTPS(node *yaml.Node, configPath string) (*HTTPSConfig, error) {
	fields, err := systemFields(node, "https", "server_cert", "server_key", "ca_cert")
	if err != nil {
		return nil, err
	}
	// Preserve symlink/.. components in both the system path and its inputs.
	dir, _ := filepath.Split(configPath)
	var h HTTPSConfig
	for _, field := range []struct {
		name string
		dest *string
	}{
		{"server_cert", &h.ServerCert},
		{"server_key", &h.ServerKey},
		{"ca_cert", &h.CACert},
	} {
		v := fields[field.name]
		if v == nil && field.name == "ca_cert" {
			continue
		}
		if v == nil || v.Kind != yaml.ScalarNode || v.Tag != "!!str" || strings.TrimSpace(v.Value) == "" {
			return nil, fmt.Errorf("https.%s requires a nonblank string path", field.name)
		}
		path := v.Value
		if !filepath.IsAbs(path) {
			path = dir + filepath.FromSlash(path)
		}
		*field.dest = path
	}
	return &h, nil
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
