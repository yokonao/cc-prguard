package prguard

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func parseOne(t *testing.T, cmd string) *prCreate {
	t.Helper()
	an := parseCommand(cmd)
	require.Empty(t, an.unknown)
	require.Len(t, an.prs, 1)
	return an.prs[0]
}

func TestParseCommand(t *testing.T) {
	t.Setenv("HOME", "/home/me")
	draft := []*prCreate{{draft: true}}
	none := []*prCreate{{}}
	tests := []struct {
		name    string
		cmd     string
		want    []*prCreate
		unknown bool
	}{
		{name: "not create", cmd: `gh pr view 1`},
		{name: "not gh", cmd: `echo gh pr create`},
		{name: "gh after an operator and env assignment", cmd: `true && GH_HOST=github.com gh pr create -d`, want: draft},
		{name: "no flags", cmd: `gh pr create`, want: none},
		{name: "new alias and absolute path", cmd: `/opt/homebrew/bin/gh pr new -d`, want: draft},
		{
			name: "label and milestone",
			cmd:  `gh pr create --label "type:3,feature request" -l wip --milestone=Q3`,
			want: []*prCreate{{labels: []string{"type:3", "feature request", "wip"}, milestone: "Q3"}},
		},
		{name: "ignores flag-like values", cmd: `gh pr create --body "--draft --web" --title -w`, want: none},
		{name: "ignores flags of the next command", cmd: `gh pr create --title x && echo --draft`, want: none},
		{name: "global -R", cmd: `gh -R acme/example pr create --draft`, want: []*prCreate{{repo: "acme/example", draft: true}}},
		{name: "-R between subcommands", cmd: `gh pr -R acme/example create`, want: []*prCreate{{repo: "acme/example"}}},
		{name: "--repo as URL", cmd: `gh pr create --repo https://github.com/acme/example.git`, want: []*prCreate{{repo: "acme/example"}}},
		{name: "help and dry-run", cmd: `gh pr create --help --dry-run`, want: []*prCreate{{help: true, dryRun: true}}},
		{name: "quoted words", cmd: `"gh" 'pr' create -l 'a b' -d`, want: []*prCreate{{labels: []string{"a b"}, draft: true}}},
		{name: "partly quoted words", cmd: `g'h' "p"r create`, want: none},

		{name: "after a newline", cmd: "echo a\ngh pr create -t x -b y", want: none},
		{name: "operator without spaces", cmd: `echo a&&gh pr create -t x`, want: none},
		{name: "subshell", cmd: `(gh pr create -t x -b y)`, want: none},
		{name: "block", cmd: `{ gh pr create -t x -b y; }`, want: none},
		{name: "pipeline", cmd: `echo y | gh pr create -d`, want: draft},
		{name: "background", cmd: `gh pr create -d & wait`, want: draft},
		{name: "command substitution in an assignment", cmd: `x=$(gh pr create -t x)`, want: none},
		{name: "command substitution in an argument", cmd: `echo "$(gh pr create -d)"`, want: draft},
		{name: "backquotes", cmd: "echo `gh pr create`", want: none},
		{name: "process substitution", cmd: `cat <(gh pr create)`, want: none},
		{name: "if body", cmd: `if true; then gh pr create; fi`, want: none},
		{name: "else body", cmd: `if false; then :; else gh pr create; fi`, want: none},
		{name: "for body", cmd: `for i in 1; do gh pr create; done`, want: none},
		{name: "while condition", cmd: `while gh pr create; do :; done`, want: none},
		{name: "case body", cmd: `case x in x) gh pr create ;; esac`, want: none},
		{name: "function body", cmd: `f() { gh pr create; }; f`, want: none},
		{name: "every invocation", cmd: `gh pr create -d && gh pr create -R a/b`, want: []*prCreate{{draft: true}, {repo: "a/b"}}},

		{name: "command", cmd: `command gh pr create -t x`, want: none},
		{name: "command -p", cmd: `command -p gh pr create -d`, want: draft},
		{name: "command -v only looks up", cmd: `command -v gh pr create`},
		{name: "env", cmd: `env gh pr create`, want: none},
		{name: "env options and assignments", cmd: `env -i A=1 -u B "C=$D" gh pr create -d`, want: draft},
		{name: "env -C", cmd: `env -C ../other gh pr create && gh pr create -d`, want: []*prCreate{{cdDir: "../other"}, {draft: true}}},
		{name: "time keyword", cmd: `time gh pr create`, want: none},
		{name: "time command", cmd: `/usr/bin/time -o out gh pr create`, want: none},
		{name: "exec", cmd: `exec -a x gh pr create`, want: none},
		{name: "nohup", cmd: `nohup gh pr create`, want: none},
		{name: "nested wrappers", cmd: `nohup env A=1 command gh pr create -d`, want: draft},
		{name: "bash -c", cmd: `bash -c "gh pr create -t x"`, want: none},
		{name: "sh with combined -c", cmd: `/bin/sh -ec 'cd ../other && gh pr create'`, want: []*prCreate{{cdDir: "../other"}}},
		{name: "bash -c does not change the outer directory", cmd: `bash -c 'cd ../other' && gh pr create`, want: none},
		{name: "bash running a script file", cmd: `bash ./create-pr.sh`},
		{name: "timeout", cmd: `timeout 30 gh pr create -t x`, want: none},
		{name: "timeout options", cmd: `timeout -s KILL --kill-after 5 --foreground -v 1m gh pr create -d`, want: draft},
		{name: "timeout attached option values", cmd: `timeout -sKILL --signal=TERM 30 gh pr create -d`, want: draft},
		{name: "nice", cmd: `nice gh pr create -t x`, want: none},
		{name: "nice -n", cmd: `nice -n 10 gh pr create -d`, want: draft},
		{name: "nice -n attached", cmd: `nice -n10 --adjustment 3 -5 gh pr create -d`, want: draft},
		{name: "stdbuf", cmd: `stdbuf -o L -eL --input=0 gh pr create -d`, want: draft},
		{name: "caffeinate", cmd: `caffeinate -i gh pr create -d`, want: draft},
		{name: "caffeinate with values", cmd: `caffeinate -dt 3600 -w 123 gh pr create -d`, want: draft},
		{name: "sudo", cmd: `sudo gh pr create -t x`, want: none},
		{name: "sudo options and assignments", cmd: `sudo -E -u me -g staff --prompt=p -h A=1 gh pr create -d`, want: draft},
		{name: "sudo -D", cmd: `sudo -D ../other gh pr create && gh pr create -d`, want: []*prCreate{{cdDir: "../other"}, {draft: true}}},
		{name: "sudo --chdir to a variable", cmd: `sudo --chdir "$D" gh pr create`, want: []*prCreate{{dirUnknown: true}}},
		{name: "wrappers in a chain", cmd: `sudo -u me nice -n 5 timeout 30 caffeinate -i gh pr create -d`, want: draft},
		{name: "arch", cmd: `arch -arm64 gh pr create -t x`, want: none},
		{name: "arch options", cmd: `arch -x86_64 -arch arm64 -e A=1 -d B -c gh pr create -d`, want: draft},
		{name: "script", cmd: `script -q /dev/null gh pr create -t x`, want: none},
		{name: "script options", cmd: `script -aFkq -t 0 log gh pr create -d`, want: draft},
		{name: "script -c", cmd: `script -q -c 'gh pr create -t x' /dev/null`, want: none},
		{name: "script -c draft", cmd: `script --command='gh pr create -d' log`, want: draft},
		{name: "watch", cmd: `watch -n1 gh pr create -t x`, want: none},
		{name: "watch options", cmd: `watch -d -n 1 --interval=2 -q 3 gh pr create -d`, want: draft},
		{name: "watch runs a shell", cmd: `watch -n1 'cd ../other && gh pr create -d'`, want: []*prCreate{{cdDir: "../other", draft: true}}},
		{name: "watch -x", cmd: `watch -tx gh pr create -t 'a && b'`, want: none},
		{name: "watch --exec", cmd: `watch --exec -n1 gh pr create -d`, want: draft},
		{name: "mise exec", cmd: `mise exec -- gh pr create -t x`, want: none},
		{name: "mise x", cmd: `mise x node@22 -- gh pr create -d`, want: draft},
		{name: "mise -C", cmd: `mise -C ../other exec -- gh pr create`, want: []*prCreate{{cdDir: "../other"}}},
		{name: "mise exec -c", cmd: `mise exec --command 'gh pr create -t x'`, want: none},
		{name: "timeout of something else", cmd: `timeout 30 make test`},
		{name: "watch of something else", cmd: `watch -n1 ls`},
		{name: "mise exec of something else", cmd: `mise exec -- go test`},
		{name: "mise run is not unwrapped", cmd: `mise run lint -- gh`},
		{name: "find of something else", cmd: `find . -name x`},
		{name: "find -exec of something else", cmd: `find . -name '*.go' -exec gofmt -l {} +`},
		{name: "find -exec gh of another subcommand", cmd: `find . -exec gh pr view {} \;`},
		{name: "parallel of something else", cmd: `parallel echo ::: a b`},
		{name: "parallel gh of another subcommand", cmd: `parallel gh pr view ::: 1 2`},
		{name: "xargs of something else", cmd: `echo a | xargs -n 1 echo gh pr create`},
		{name: "xargs gh of another subcommand", cmd: `echo 1 | xargs gh pr view`},

		{name: "preceding cd", cmd: `cd ../other && gh pr create --web`, want: []*prCreate{{cdDir: "../other", web: true}}},
		{name: "cd before ;", cmd: `cd ../other; gh pr create`, want: []*prCreate{{cdDir: "../other"}}},
		{name: "cd before a newline", cmd: "cd ../other\ngh pr create", want: []*prCreate{{cdDir: "../other"}}},
		{name: "cd in the same subshell", cmd: `(cd ../other && gh pr create)`, want: []*prCreate{{cdDir: "../other"}}},
		{name: "cd in another subshell", cmd: `(cd ../other) && gh pr create`, want: none},
		{name: "cd in a block", cmd: `{ cd ../other; } && gh pr create`, want: []*prCreate{{cdDir: "../other"}}},
		{name: "builtin cd", cmd: `builtin cd ../other && gh pr create`, want: []*prCreate{{cdDir: "../other"}}},
		{name: "cd -P", cmd: `cd -P ../other && gh pr create`, want: []*prCreate{{cdDir: "../other"}}},
		{name: "successive cd", cmd: `cd ../a && cd b && gh pr create`, want: []*prCreate{{cdDir: "../a/b"}}},
		{name: "absolute cd", cmd: `cd ../a && cd /src/b && gh pr create`, want: []*prCreate{{cdDir: "/src/b"}}},
		{name: "cd home", cmd: `cd && gh pr create`, want: []*prCreate{{cdDir: "/home/me"}}},
		{name: "cd tilde", cmd: `cd ~/src && gh pr create`, want: []*prCreate{{cdDir: "/home/me/src"}}},
		{name: "cd to a variable", cmd: `cd "$DIR" && gh pr create`, want: []*prCreate{{dirUnknown: true}}},
		{name: "cd -", cmd: `cd - && gh pr create`, want: []*prCreate{{dirUnknown: true}}},
		{name: "absolute cd after an unknown one", cmd: `cd "$DIR" && cd /src && gh pr create`, want: []*prCreate{{cdDir: "/src"}}},

		{name: "dynamic title and body", cmd: "gh pr create -d -t \"$T\" --title=\"$T\" --body \"$(cat <<'EOF'\nbody\nEOF\n)\"", want: draft},
		{name: "dynamic milestone", cmd: `gh pr create -m "$M"`, want: []*prCreate{{milestone: "(non-literal)"}}},

		{name: "eval", cmd: `eval "gh pr create"`, unknown: true},
		{name: "variable command name", cmd: `$GH pr create`, unknown: true},
		{name: "variable wrapped command name", cmd: `command "$GH" pr create`, unknown: true},
		{name: "variable global flags", cmd: `gh $FLAGS pr create`, unknown: true},
		{name: "variable label", cmd: `gh pr create -l "$L"`, unknown: true},
		{name: "variable repo", cmd: `gh pr create --repo="$R"`, unknown: true},
		{name: "variable flags", cmd: `gh pr create "$@"`, unknown: true},
		{name: "variable bash -c script", cmd: `bash -c "$CMD pr create"`, unknown: true},
		{name: "shell reading stdin", cmd: `echo 'gh pr create' | bash`, unknown: true},
		{name: "shell reading a here-string", cmd: `bash <<<'gh pr create'`, unknown: true},
		{name: "env -S", cmd: `env -S 'gh pr create'`, unknown: true},
		{name: "xargs gh pr create", cmd: `echo x | xargs gh pr create`, unknown: true},
		{name: "xargs with options", cmd: `xargs -I {} -n1 -P 4 gh pr create -t {}`, unknown: true},
		{name: "xargs gh with the subcommand from stdin", cmd: `echo create | xargs gh pr`, unknown: true},
		{name: "xargs gh with every argument from stdin", cmd: `echo pr create | xargs gh`, unknown: true},
		{name: "xargs behind wrappers", cmd: `xargs sudo env A=1 gh pr create`, unknown: true},
		{name: "find -exec gh pr create", cmd: `find . -exec gh pr create -t x -b y \;`, unknown: true},
		{name: "find -execdir", cmd: `find . -name x -execdir gh pr create -d {} +`, unknown: true},
		{name: "find -ok", cmd: `find . -ok gh pr create \;`, unknown: true},
		{name: "find -okdir behind wrappers", cmd: `find . -okdir sudo gh pr create ';'`, unknown: true},
		{name: "find -exec after another -exec", cmd: `find . -exec echo {} \; -exec gh pr create \;`, unknown: true},
		{name: "find -exec gh with the subcommand from find", cmd: `find create -exec gh pr {} \;`, unknown: true},
		{name: "parallel gh pr create", cmd: `parallel gh pr create ::: a`, unknown: true},
		{name: "parallel with options", cmd: `parallel -j 4 --tag gh pr create -t {} ::: a b`, unknown: true},
		{name: "parallel gh with the subcommand from input", cmd: `parallel gh pr {} ::: create`, unknown: true},
		{name: "parallel command line", cmd: `parallel 'gh pr view {}' ::: 1`, unknown: true},
		{name: "parallel commands as input", cmd: `parallel ::: 'gh pr create -t x'`, unknown: true},
		{name: "escaped command name", cmd: `g\h pr create -t x`, want: none},
		{name: "escaped subcommand", cmd: `gh p\r create -t x`, want: none},
		{name: "escaped create", cmd: `gh pr cr\eate -t x`, want: none},
		{name: "escaped flag", cmd: `gh pr create -\d`, want: draft},
		{name: "escaped wrapper", cmd: `ti\meout 30 gh pr create -t x`, want: none},
		{name: "escaped tilde is not expanded", cmd: `cd \~/src && gh pr create`, want: []*prCreate{{cdDir: "~/src"}}},
		{name: "backslash in double quotes is kept", cmd: `"g\h" pr create`},
		{name: "escaped subcommand with variable flags", cmd: `gh p\r create "$@"`, unknown: true},
		{name: "quoted subcommand with variable flags", cmd: `gh 'p'r "cr"eate "$@"`, unknown: true},
		{name: "unparsable", cmd: `gh pr create -t "unterminated`, unknown: true},
		{name: "unparsable bash -c script", cmd: `bash -c 'gh pr create -t "x'`, unknown: true},

		{name: "eval of something else", cmd: `eval "$X"`},
		{name: "variable command name of something else", cmd: `"$EDITOR" notes.txt`},
		{name: "unparsable command of something else", cmd: `echo "unterminated`},
		{name: "dynamic gh api call", cmd: `gh api -f q="$Q" graphql`},

		{name: "gh api POST to pulls", cmd: `gh api repos/acme/api/pulls -f title=x -f head=b -f base=main`, want: []*prCreate{{repo: "acme/api", api: true}}},
		{name: "gh api placeholders resolve from the directory", cmd: `cd ../other && gh api 'repos/{owner}/{repo}/pulls' -F draft=true`, want: []*prCreate{{cdDir: "../other", api: true, draft: true}}},
		{name: "gh api draft forms", cmd: `gh api /repos/a/b/pulls --raw-field=draft=true && gh api repos/a/b/pulls -Fdraft=false -X POST`, want: []*prCreate{{repo: "a/b", api: true, draft: true}, {repo: "a/b", api: true}}},
		{name: "gh api explicit POST without fields", cmd: `gh api --method post https://api.github.com/repos/a/b/pulls`, want: []*prCreate{{repo: "a/b", api: true}}},
		{name: "gh api behind wrappers", cmd: `sudo env A=1 gh api repos/a/b/pulls -f title=x`, want: []*prCreate{{repo: "a/b", api: true}}},
		{name: "gh api listing PRs", cmd: `gh api repos/a/b/pulls --paginate --jq '.[].number'`},
		{name: "gh api listing PRs with query fields", cmd: `gh api -X GET repos/a/b/pulls -f state=closed`},
		{name: "gh api PR comment", cmd: `gh api repos/a/b/pulls/1/comments -f body=x`},
		{name: "gh api PR merge", cmd: `gh api -X PUT repos/a/b/pulls/1/merge`},
		{name: "gh api PR update", cmd: `gh api -X PATCH repos/a/b/pulls/1 -F draft=false`},
		{name: "gh api issue", cmd: `gh api repos/a/b/issues -f title=x`},
		{name: "gh api GET with a variable endpoint", cmd: `gh api "repos/$R/pulls"`},
		{name: "gh api POST with a variable endpoint elsewhere", cmd: `gh api "repos/$R/issues/$N/comments" -f body=x`},
		{name: "gh api graphql query", cmd: `gh api graphql -f query='query { viewer { login } }'`},
		{name: "gh api graphql query from a file", cmd: `gh api graphql -F query=@q.graphql`},
		{name: "gh api graphql variable query of something else", cmd: `gh api graphql -f query="$Q"`},
		{name: "xargs gh api of another endpoint", cmd: `echo 1 | xargs gh api repos/a/b/issues`},
		{name: "xargs gh api with endpoints from stdin", cmd: `cat urls | xargs -n1 gh api`},
		{name: "gh api POST to pulls with a variable endpoint", cmd: `gh api "repos/$R/pulls" -f title=x`, unknown: true},
		{name: "gh api POST to pulls with variable flags", cmd: `gh api repos/a/b/pulls "$@"`, unknown: true},
		{name: "gh api pulls with a variable method", cmd: `gh api -X "$M" repos/a/b/pulls`, unknown: true},
		{name: "gh api pulls with --input", cmd: `gh api repos/a/b/pulls --input pr.json`, unknown: true},
		{name: "gh api pulls with a variable draft", cmd: `gh api repos/a/b/pulls -F draft="$D"`, unknown: true},
		{name: "gh api graphql createPullRequest", cmd: `gh api graphql -f query='mutation { createPullRequest(input: {}) { clientMutationId } }'`, unknown: true},
		{name: "gh api graphql variable createPullRequest", cmd: `gh api graphql -f query="mutation { createPullRequest($I) }"`, unknown: true},
		{name: "xargs gh api pulls", cmd: `echo x | xargs gh api repos/a/b/pulls`, unknown: true},
		{name: "eval gh api pulls", cmd: `eval "gh api repos/a/b/pulls -f title=x"`, unknown: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseCommand(tt.cmd)
			assert.Equal(t, tt.want, got.prs)
			assert.Equal(t, tt.unknown, got.unknown != "", got.unknown)
		})
	}
}

func TestPRCreateDir(t *testing.T) {
	assert.Equal(t, "/w", (&prCreate{}).dir("/w"))
	assert.Equal(t, "/x", (&prCreate{cdDir: "/x"}).dir("/w"))
	assert.Equal(t, "/other", (&prCreate{cdDir: "../other"}).dir("/w"))
}

func TestNormalizeRepo(t *testing.T) {
	for in, want := range map[string]string{
		"acme/api":                         "acme/api",
		"github.com/acme/api":              "acme/api",
		"git@github.com:acme/api.git":      "acme/api",
		"https://github.com/acme/api.git/": "acme/api",
		"ssh://git@github.com/acme/api":    "acme/api",
		"api":                              "",
	} {
		assert.Equal(t, want, normalizeRepo(in), in)
	}
}

func TestResolveRepo(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		require.NoError(t, runGit(dir, args...))
	}
	git("init", "-q")
	assert.Empty(t, resolveRepo(dir), "no remote")

	git("remote", "add", "origin", "git@github.com:me/fork.git")
	assert.Equal(t, "me/fork", resolveRepo(dir))

	git("remote", "add", "upstream", "https://github.com/org/repo.git")
	git("config", "remote.upstream.gh-resolved", "base")
	assert.Equal(t, "org/repo", resolveRepo(dir), "prefers gh repo set-default")
}

func TestParseBodyFile(t *testing.T) {
	tests := []struct {
		name string
		cmd  string
		want *prCreate // nil: no PR is recorded
	}{
		{name: "create -F", cmd: `gh pr create -F body.md`, want: &prCreate{bodyFile: token{val: "body.md", known: true}, bodyFileSet: true}},
		{name: "create --body-file=", cmd: `gh pr create --body-file=/tmp/b`, want: &prCreate{bodyFile: token{val: "/tmp/b", known: true}, bodyFileSet: true}},
		{name: "create non-literal", cmd: `gh pr create -F "$f"`, want: &prCreate{bodyFileSet: true}},
		{
			name: "edit with number and other flags",
			cmd:  `gh pr edit 12 --add-label x -t "-F" --body-file b.md`,
			want: &prCreate{edit: true, bodyFile: token{val: "b.md", known: true}, bodyFileSet: true},
		},
		{
			name: "edit with a PR URL",
			cmd:  `gh pr edit https://github.com/acme/api/pull/3 -F b.md`,
			want: &prCreate{edit: true, repo: "acme/api", bodyFile: token{val: "b.md", known: true}, bodyFileSet: true},
		},
		{name: "edit with a non-literal number", cmd: `gh pr edit "$n" -F -`, want: &prCreate{edit: true, bodyFile: token{val: "-", known: true}, bodyFileSet: true}},
		{name: "edit without body file", cmd: `gh pr edit 12 --add-label x`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			an := parseCommand(tt.cmd)
			require.Empty(t, an.unknown)
			if tt.want == nil {
				assert.Empty(t, an.prs)
				return
			}
			require.Len(t, an.prs, 1)
			got := an.prs[0]
			assert.Equal(t, tt.want, got)
		})
	}
}
