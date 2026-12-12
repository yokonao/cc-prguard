package prguard

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

type config struct {
	Rules []rule `yaml:"rules"`
}

// rule is a set of requirements for PRs to repos matching Repos. An empty Repos matches every repository.
type rule struct {
	Repos            []string    `yaml:"repos"`
	RequireDraft     bool        `yaml:"require-draft"`
	ForbidWeb        bool        `yaml:"forbid-web"`
	RequireMilestone bool        `yaml:"require-milestone"`
	RequireLabels    []labelRule `yaml:"require-labels"`
	// ForbidEmptyBodyFile reads the file when the hook runs, so a file written earlier in the same command fails.
	ForbidEmptyBodyFile bool `yaml:"forbid-empty-body-file"`
}

// labelRule requires at least one label from OneOf. Hint is appended to the deny reason.
type labelRule struct {
	OneOf []string `yaml:"one-of"`
	Hint  string   `yaml:"hint"`
}

func configPath() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "cc-prguard", "config.yaml"), nil
}

// loadConfig returns an empty config when the file does not exist.
func loadConfig(p string) (*config, error) {
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return &config{}, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", p, err)
	}
	for i, r := range cfg.Rules {
		for j, l := range r.RequireLabels {
			if len(l.OneOf) == 0 {
				return nil, fmt.Errorf("parse %s: rules[%d].require-labels[%d]: one-of is empty", p, i, j)
			}
		}
	}
	return &cfg, nil
}

// matches reports false for an empty (unresolved) repo unless the rule has no Repos.
func (r *rule) matches(repo string) bool {
	if len(r.Repos) == 0 {
		return true
	}
	return slices.ContainsFunc(r.Repos, func(p string) bool {
		ok, _ := path.Match(p, repo)
		return ok
	})
}

// check returns the deny reason, or an empty string when pr satisfies every rule. cwd is the directory gh runs in.
func (c *config) check(repo, cwd string, pr *prCreate) string {
	var fixes []string
	add := func(s string) {
		if !slices.Contains(fixes, s) {
			fixes = append(fixes, s)
		}
	}
	for _, r := range c.Rules {
		if !r.matches(repo) {
			continue
		}
		if r.ForbidEmptyBodyFile {
			if fix := bodyFileFix(cwd, pr); fix != "" {
				add(fix)
			}
		}
		if pr.edit {
			continue
		}
		if r.ForbidWeb && pr.web {
			add("remove --web (rules cannot be checked in the browser flow)")
		}
		if pr.api {
			if r.RequireDraft && !pr.draft {
				add("add -F draft=true")
			}
			if r.RequireMilestone || len(r.RequireLabels) > 0 {
				add("use gh pr create instead, since the API endpoint for creating a PR cannot set labels or a milestone")
			}
			continue
		}
		if r.RequireDraft && !pr.draft {
			add("add --draft")
		}
		if r.RequireMilestone && pr.milestone == "" {
			add("add --milestone <name>")
		}
		for _, l := range r.RequireLabels {
			if !slices.ContainsFunc(l.OneOf, func(s string) bool { return slices.Contains(pr.labels, s) }) {
				fix := "add --label with one of: " + strings.Join(l.OneOf, ", ")
				if l.Hint != "" {
					fix += " (" + l.Hint + ")"
				}
				add(fix)
			}
		}
	}
	if len(fixes) == 0 {
		return ""
	}

	target := repo
	if target == "" {
		target = "this repository"
	}
	var b strings.Builder
	cmd := "gh pr create"
	switch {
	case pr.api:
		cmd = "gh api"
	case pr.edit:
		cmd = "gh pr edit"
	}
	fmt.Fprintf(&b, "%s does not satisfy the PR rules for %s. Fix the command and re-run:\n", cmd, target)
	for _, f := range fixes {
		fmt.Fprintf(&b, "  - %s\n", f)
	}
	return b.String()
}

// bodyFileFix returns the fix when --body-file names a file that is missing or empty. cwd is empty when it is not
// statically known.
func bodyFileFix(cwd string, pr *prCreate) string {
	if !pr.bodyFileSet || (pr.bodyFile.known && pr.bodyFile.val == "-") {
		return ""
	}
	if !pr.bodyFile.known {
		return "pass --body-file a literal path, so that cc-prguard can check that the body is written"
	}
	p := pr.bodyFile.val
	if !filepath.IsAbs(p) {
		if cwd == "" {
			return "pass --body-file an absolute path, since the directory gh runs in is not a literal path"
		}
		p = filepath.Join(cwd, p)
	}
	if fi, err := os.Stat(p); err != nil || fi.Size() == 0 {
		return fmt.Sprintf("--body-file %s is empty or missing; write the body in an earlier command, then re-run", pr.bodyFile.val)
	}
	return ""
}
