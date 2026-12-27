package config

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// FamilyRank selects up to Limit members by max or mean, optionally
// matching a literal substring of the latest member label.
type FamilyRank struct {
	Limit    int    `yaml:"limit"`
	By       string `yaml:"by"`
	Contains string `yaml:"contains,omitempty"`
}

func parseFamilyRank(node *yaml.Node) (*FamilyRank, error) {
	fields, err := derivedFields(node, "rank", "limit", "by", "contains")
	if err != nil {
		return nil, err
	}
	rank := &FamilyRank{By: derivedString(fields["by"]), Contains: derivedString(fields["contains"])}
	if n := fields["limit"]; n == nil || n.Kind != yaml.ScalarNode || n.Tag != "!!int" ||
		n.Decode(&rank.Limit) != nil || rank.Limit < 1 || rank.Limit > 256 {
		return nil, fmt.Errorf("rank.limit must be an integer from 1 to 256")
	}
	if rank.By != "max" && rank.By != "mean" {
		return nil, fmt.Errorf("rank.by must be max or mean")
	}
	if fields["contains"] != nil && strings.TrimSpace(rank.Contains) == "" {
		return nil, fmt.Errorf("rank.contains must be a nonblank string")
	}
	return rank, nil
}
