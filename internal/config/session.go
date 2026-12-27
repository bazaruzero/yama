package config

import (
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// SessionParam holds the original name and scalar text of a PostgreSQL setting.
type SessionParam struct {
	Name  string
	Value string
}

var sessionParamName = regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9]*(\.[A-Za-z_][A-Za-z_0-9]*)*$`)

func (p *PostgresConfig) loadSessionParams(node *yaml.Node) error {
	if node.IsZero() {
		return nil
	}
	node = resolveYAMLAlias(node)
	if node.Kind != yaml.MappingNode || node.ShortTag() != "!!map" {
		return fmt.Errorf("postgres.session_params must be a mapping")
	}
	seen := make(map[string]bool, len(node.Content)/2)
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i]
		// A key alias could put a password or another private value in a diagnostic.
		if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" || !sessionParamName.MatchString(key.Value) {
			return fmt.Errorf("postgres.session_params has an invalid parameter name on line %d", key.Line)
		}
		field := "postgres.session_params." + key.Value
		name := strings.ToLower(key.Value)
		if seen[name] {
			return fmt.Errorf("%s is specified more than once", field)
		}
		seen[name] = true

		value := resolveYAMLAlias(node.Content[i+1])
		if strings.ContainsRune(value.Value, 0) {
			return fmt.Errorf("%s must not contain a NUL byte", field)
		}
		if name == "application_name" {
			if value.Kind != yaml.ScalarNode || value.ShortTag() != "!!str" {
				return fmt.Errorf("%s must be a string", field)
			}
			p.ApplicationName = value.Value
			continue
		}
		if !sessionScalar(value) {
			return fmt.Errorf("%s must be a string, boolean or number", field)
		}
		p.SessionParams = append(p.SessionParams, SessionParam{Name: key.Value, Value: value.Value})
	}
	return nil
}

func sessionScalar(value *yaml.Node) bool {
	if value.Kind != yaml.ScalarNode {
		return false
	}
	switch value.ShortTag() {
	case "!!str":
		return true
	case "!!bool", "!!int", "!!float":
		// Validate explicit type tags without replacing the original text.
		return value.Decode(new(any)) == nil
	}
	return false
}
