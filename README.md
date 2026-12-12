# cc-prguard

A [Claude Code](https://docs.claude.com/en/docs/claude-code) `PreToolUse` hook that checks `gh pr create` commands against per-repository rules.

When a command misses a requirement (draft, labels, milestone), the hook denies it and tells Claude how to fix the command, so the PR is created correctly on the next try.

## Install

Download a prebuilt binary from [GitHub Releases](https://github.com/yokonao/cc-prguard/releases).
Every release ships with a build provenance attestation.

See [docs/install.md](docs/install.md) for other install methods and how to verify a release.

## Configure the hook

Add the hook to `~/.claude/settings.json`:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [{ "type": "command", "command": "cc-prguard", "onFailure": "block" }]
      }
    ]
  }
}
```

If the config cannot be read or parsed, cc-prguard denies `gh pr create` with the error and allows other commands.
`"onFailure": "block"` (Claude Code v2.1.295 or later) also blocks the Bash call when the hook itself fails, for example when the binary is missing or crashes.
Since the hook runs on every Bash call, such a failure blocks all of them until it is fixed; without the option, Claude Code lets them through.

In Claude Code v2.1.314 or later, the `Bash` matcher also covers the shell commands the Monitor tool starts, so cc-prguard checks `gh pr create` in them too.
Earlier versions do not run the hook for Monitor.
With `"onFailure": "block"`, a failing hook then blocks Monitor calls as well as Bash calls.

In Claude Code's Code Mode (experimental, v2.1.323 or later), each tool call Claude's code makes goes through PreToolUse hooks, so the `Bash` matcher covers the commands it runs and cc-prguard checks `gh pr create` in them too.
In Code Mode, Claude Code v2.1.323 to v2.1.328 refuse the call when the hook fails to run or times out, for example when the binary is missing, even without `onFailure`; v2.1.329 or later need `"onFailure": "block"` for that, as outside Code Mode.

Shell commands injected into a skill or slash command (`` !`<command>` `` and ` ```! ` blocks) run as it loads without PreToolUse hooks, so cc-prguard does not check `gh pr create` in them.
This is out of scope: write such commands in the skill's instructions for Claude to run instead.

## Rules

Rules live in `$XDG_CONFIG_HOME/cc-prguard/config.yaml` (default `~/.config/cc-prguard/config.yaml`). Without the file, every command is allowed.

```yaml
rules:
  # No repos: applies to every repository.
  - require-draft: true
    forbid-web: true
  # repos accepts owner/repo patterns in path.Match syntax.
  - repos: ["my-org/*"]
    require-labels:
      - one-of: [bug, enhancement, chore]
        hint: classify the change
    require-milestone: true
```

| Key | Requirement |
| --- | --- |
| `repos` | Target repositories. Omit to apply to all. |
| `require-draft` | `--draft` |
| `forbid-web` | No `--web`, since the browser flow bypasses the checks |
| `require-milestone` | `--milestone` |
| `require-labels` | For each entry, at least one `--label` from `one-of`. `hint` is shown with the fix. |
| `forbid-empty-body-file` | `--body-file` (`-F`) names a file that exists and is not empty. Also checked for `gh pr edit`. |

`forbid-empty-body-file` is the only rule that applies to `gh pr edit`. `--body-file -` (stdin) is allowed, and a path that is not a literal word is denied.
The file is read when the hook runs, before the command starts, so a body written earlier in the same command (`cat > body.md <<EOF ... EOF; gh pr create -F body.md`) counts as missing: write the body in a separate Bash call.

The target repository is resolved in the same order as `gh`: `-R` / `--repo`, the `gh repo set-default` remote, then `origin`. An earlier `cd <dir>` in the same shell (after `&&`, `;`, or a newline, scoped to its subshell) is taken into account. If the repository cannot be resolved, only rules without `repos` apply.

The whole Bash command is parsed, so every `gh pr create` in it is checked: in lists and pipelines, subshells, blocks, command substitutions, `if` / `for` / `while` bodies, behind `command`, `builtin`, `env`, `exec`, `time`, `nohup`, `timeout`, `nice`, `stdbuf`, `caffeinate`, `sudo`, `arch`, `script`, `watch`, and `mise exec`, and in `bash -c` / `sh -c` scripts.
A command that looks like it creates a PR but cannot be inspected statically, such as `eval`, `$GH pr create`, a non-literal `--label` or `cd` target, a shell reading commands from stdin, `xargs gh`, `find -exec gh`, or `parallel gh`, is denied with a request to write it plainly.

`gh pr create --help` and `--dry-run` are always allowed.

A PR created with `gh api` is checked too. A POST to `repos/<owner>/<repo>/pulls` (implied by `-f` / `-F` fields, as in `gh`) must set `-F draft=true` under `require-draft`, and is denied with a request to use `gh pr create` under `require-labels` or `require-milestone`, since that endpoint cannot set them. `{owner}/{repo}` placeholders resolve like a repository without `-R`. Other endpoints and methods, such as listing PRs or `-X PATCH repos/<owner>/<repo>/pulls/<number>`, are allowed.
A POST to that endpoint whose fields come from `--input`, and a GraphQL query that mentions `createPullRequest`, are denied. A GraphQL query read from a file (`-F query=@file`) is not inspected.

## Development

```sh
go test ./...
golangci-lint run
golangci-lint fmt
```

## License

[MIT](LICENSE)
