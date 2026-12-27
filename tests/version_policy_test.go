package tests

import (
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestVersionPolicy(t *testing.T) {
	t.Chdir("..")
	version, err := os.ReadFile("VERSION")
	if err != nil {
		t.Fatal(err)
	}
	proposals, err := activeVersionProposals(filepath.Join("openspec", "changes"))
	if err != nil {
		t.Fatalf("find active OpenSpec proposals: %v", err)
	}
	switch len(proposals) {
	case 0:
		if _, err := parsePolicyVersion(string(version)); err != nil {
			t.Fatalf("VERSION: %v", err)
		}
		return
	case 1:
		// The active proposal supplies the impact checked against HEAD.
	default:
		t.Fatalf("expected one active OpenSpec proposal, found %d: %s", len(proposals), strings.Join(proposals, ", "))
	}

	proposal, err := os.ReadFile(proposals[0])
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := readVersionBaseline()
	if err != nil {
		t.Fatalf("read committed version baseline: %v", err)
	}
	if err := checkVersionDecision(string(version), baseline, string(proposal)); err != nil {
		t.Fatalf("%s: %v", proposals[0], err)
	}
}

func TestVersionPolicyProposalDiscovery(t *testing.T) {
	t.Run("missing changes directory", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "changes")
		proposals, err := activeVersionProposals(root)
		if err != nil || len(proposals) != 0 {
			t.Fatalf("missing changes directory: got %v, %v, want no proposals or error", proposals, err)
		}
	})

	t.Run("file in place of changes directory", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "changes")
		if err := os.WriteFile(root, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if proposals, err := activeVersionProposals(root); err == nil {
			t.Fatalf("file in place of changes directory: got %v, want a discovery error", proposals)
		}
	})

	t.Run("archive and pending change", func(t *testing.T) {
		root := t.TempDir()
		for _, dir := range []string{"archive", "pending", "active"} {
			if err := os.Mkdir(filepath.Join(root, dir), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		active := filepath.Join(root, "active", "proposal.md")
		for _, path := range []string{active, filepath.Join(root, "archive", "proposal.md")} {
			if err := os.WriteFile(path, nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		proposals, err := activeVersionProposals(root)
		if err != nil || !slices.Equal(proposals, []string{active}) {
			t.Fatalf("got proposals %v, %v, want [%s]", proposals, err, active)
		}
	})

	t.Run("directory in place of proposal", func(t *testing.T) {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "active", "proposal.md"), 0o700); err != nil {
			t.Fatal(err)
		}
		if proposals, err := activeVersionProposals(root); err == nil {
			t.Fatalf("directory in place of proposal: got %v, want a discovery error", proposals)
		}
	})
}

func activeVersionProposals(root string) ([]string, error) {
	if _, err := os.Lstat(root); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	changes, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var proposals []string
	for _, change := range changes {
		if change.Name() == "archive" {
			continue
		}
		dir := filepath.Join(root, change.Name())
		isDir := change.IsDir()
		if change.Type()&os.ModeSymlink != 0 {
			target, err := os.Stat(dir)
			if err != nil {
				return nil, err
			}
			isDir = target.IsDir()
		}
		if !isDir {
			continue
		}
		files, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			if file.Name() != "proposal.md" {
				continue
			}
			path := filepath.Join(dir, file.Name())
			info, err := os.Stat(path)
			if err != nil {
				return nil, err
			}
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("%s: expected a regular proposal file", path)
			}
			proposals = append(proposals, path)
		}
	}
	return proposals, nil
}

func TestVersionPolicyFormat(t *testing.T) {
	for _, version := range []string{"0.1.0", "0.4.10\n", "1.4.9\r\n", "0.0.0"} {
		if _, err := parsePolicyVersion(version); err != nil {
			t.Errorf("parsePolicyVersion(%q): %v", version, err)
		}
	}
	for _, version := range []string{
		"", "0.1", "0.1.0.0", "01.1.0", "0.01.0", "0.1.00", "-1.1.0",
		"v0.1.0", "0.1.0-dev", "0.1.0+git", "0.1.0\n0.2.0\n",
	} {
		if _, err := parsePolicyVersion(version); err == nil {
			t.Errorf("parsePolicyVersion(%q) accepted a malformed version", version)
		}
	}
}

func TestVersionPolicyDeclaration(t *testing.T) {
	baseline := "0.4.9\n"
	tests := []struct {
		name     string
		proposal string
		wantErr  string
	}{
		{"single declaration", "# Impact\n\nVersion impact: none\r\n\nNo behavior change.\n", ""},
		{"missing", "No behavior change.\n", "one Version impact:"},
		{"not plain", "- Version impact: none\n", "one Version impact:"},
		{"malformed", "Version impact:none\n", "plain Version impact:"},
		{"unknown", "Version impact: feature\n", "unknown version impact"},
		{"duplicate", "Version impact: none\nVersion impact: none\n", "one Version impact:"},
		{"conflicting", "Version impact: none\nVersion impact: patch\n", "one Version impact:"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertVersionPolicyResult(t, checkVersionDecision("0.4.9\n", &baseline, test.proposal), test.wantErr)
		})
	}
}

func TestVersionPolicyTransition(t *testing.T) {
	preStable, stable := "0.4.9\n", "1.4.9\n"
	empty, malformed := "", "0.04.9"
	large := "0.4.18446744073709551615"
	tests := []struct {
		name     string
		baseline *string
		impact   string
		version  string
		wantErr  string
	}{
		{"introduce version", nil, "initial", "0.1.0", ""},
		{"wrong initial version", nil, "initial", "0.2.0", "expected VERSION 0.1.0"},
		{"absent baseline requires initial", nil, "none", "0.1.0", "requires initial"},
		{"initial cannot recur", &preStable, "initial", "0.1.0", "requires an absent"},
		{"empty committed VERSION", &empty, "initial", "0.1.0", "HEAD:VERSION"},
		{"malformed committed VERSION", &malformed, "patch", "0.4.10", "HEAD:VERSION"},
		{"patch", &preStable, "patch", "0.4.10", ""},
		{"patch skipped", &preStable, "patch", "0.4.9", "expected VERSION 0.4.10"},
		{"patch doubled", &preStable, "patch", "0.4.11", "expected VERSION 0.4.10"},
		{"patch cannot increment minor", &preStable, "patch", "0.5.0", "expected VERSION 0.4.10"},
		{"large patch", &large, "patch", "0.4.18446744073709551616", ""},
		{"minor", &preStable, "minor", "0.5.0", ""},
		{"minor resets patch", &preStable, "minor", "0.5.9", "expected VERSION 0.5.0"},
		{"minor cannot skip", &preStable, "minor", "0.6.0", "expected VERSION 0.5.0"},
		{"minor cannot stabilize", &preStable, "minor", "1.0.0", "expected VERSION 0.5.0"},
		{"pre-stable break", &preStable, "breaking", "0.5.0", ""},
		{"pre-stable break cannot stabilize", &preStable, "breaking", "1.0.0", "expected VERSION 0.5.0"},
		{"stable break", &stable, "breaking", "2.0.0", ""},
		{"stable break cannot increment minor", &stable, "breaking", "1.5.0", "expected VERSION 2.0.0"},
		{"stable break resets lower fields", &stable, "breaking", "2.4.9", "expected VERSION 2.0.0"},
		{"first stable version", &preStable, "stable", "1.0.0", ""},
		{"first stable version cannot skip", &preStable, "stable", "2.0.0", "expected VERSION 1.0.0"},
		{"already stable", &stable, "stable", "1.0.0", "requires a 0.x baseline"},
		{"no increase", &preStable, "none", "0.4.9", ""},
		{"unnecessary increase", &preStable, "none", "0.4.10", "expected VERSION 0.4.9"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			proposal := "Version impact: " + test.impact + "\n"
			assertVersionPolicyResult(t, checkVersionDecision(test.version, test.baseline, proposal), test.wantErr)
		})
	}
}

func assertVersionPolicyResult(t *testing.T, err error, wantErr string) {
	t.Helper()
	switch {
	case wantErr == "" && err != nil:
		t.Errorf("unexpected policy error: %v", err)
	case wantErr != "" && (err == nil || !strings.Contains(err.Error(), wantErr)):
		t.Errorf("policy error = %v, want error containing %q", err, wantErr)
	}
}

var policyVersionFormat = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

func parsePolicyVersion(version string) (string, error) {
	if trimmed, ok := strings.CutSuffix(version, "\n"); ok {
		version = strings.TrimSuffix(trimmed, "\r")
	}
	if !policyVersionFormat.MatchString(version) {
		return "", fmt.Errorf("expected numeric MAJOR.MINOR.PATCH without leading zeroes, got %q", version)
	}
	return version, nil
}

func checkVersionDecision(current string, baseline *string, proposal string) error {
	current, err := parsePolicyVersion(current)
	if err != nil {
		return fmt.Errorf("VERSION: %w", err)
	}
	impact, err := readVersionImpact(proposal)
	if err != nil {
		return err
	}
	expected, err := expectedPolicyVersion(impact, baseline)
	if err != nil {
		return err
	}
	if current != expected {
		return fmt.Errorf("expected VERSION %s for %s impact, got %s", expected, impact, current)
	}
	return nil
}

func readVersionImpact(proposal string) (string, error) {
	var decisions []string
	for _, line := range strings.Split(proposal, "\n") {
		if decision, ok := strings.CutPrefix(strings.TrimSuffix(line, "\r"), "Version impact:"); ok {
			decisions = append(decisions, decision)
		}
	}
	if len(decisions) != 1 {
		return "", fmt.Errorf("expected one Version impact: <kind> line, found %d", len(decisions))
	}
	impact, ok := strings.CutPrefix(decisions[0], " ")
	if !ok || impact == "" {
		return "", fmt.Errorf("expected a plain Version impact: <kind> line")
	}
	switch impact {
	case "initial", "none", "patch", "minor", "breaking", "stable":
		return impact, nil
	default:
		return "", fmt.Errorf("unknown version impact %q (use initial, none, patch, minor, breaking or stable)", impact)
	}
}

func expectedPolicyVersion(impact string, baseline *string) (string, error) {
	if baseline == nil {
		if impact != "initial" {
			return "", fmt.Errorf("an absent HEAD:VERSION requires initial impact")
		}
		return "0.1.0", nil
	}
	version, err := parsePolicyVersion(*baseline)
	if err != nil {
		return "", fmt.Errorf("HEAD:VERSION: %w", err)
	}
	fields := strings.Split(version, ".")
	switch impact {
	case "initial":
		return "", fmt.Errorf("initial impact requires an absent HEAD:VERSION")
	case "stable":
		if fields[0] != "0" {
			return "", fmt.Errorf("stable impact requires a 0.x baseline, got %s", version)
		}
		return "1.0.0", nil
	case "none":
		return version, nil
	case "patch":
		return bumpPolicyVersion(fields, 2), nil
	case "minor":
		return bumpPolicyVersion(fields, 1), nil
	case "breaking":
		if fields[0] == "0" {
			return bumpPolicyVersion(fields, 1), nil
		}
		return bumpPolicyVersion(fields, 0), nil
	default:
		return "", fmt.Errorf("unknown version impact %q", impact)
	}
}

func bumpPolicyVersion(fields []string, index int) string {
	field, _ := new(big.Int).SetString(fields[index], 10)
	fields[index] = field.Add(field, big.NewInt(1)).String()
	for lower := index + 1; lower < len(fields); lower++ {
		fields[lower] = "0"
	}
	return strings.Join(fields, ".")
}

func readVersionBaseline() (*string, error) {
	// An empty tree listing from a readable HEAD means VERSION is absent.
	entry, err := versionPolicyGit("ls-tree", "--full-tree", "HEAD", "--", "VERSION")
	if err != nil || entry == "" {
		return nil, err
	}
	version, err := versionPolicyGit("show", "HEAD:VERSION")
	if err != nil {
		return nil, err
	}
	return &version, nil
}

func versionPolicyGit(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) > 0 {
			return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(exit.Stderr)))
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return string(out), nil
}
