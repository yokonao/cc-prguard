# Changelog

## v0.4.0 - 2026-12-13

- New rule `forbid-empty-body-file`: `gh pr create` and `gh pr edit` are denied when `--body-file` (`-F`) names a file that is missing or empty. `--body-file -` (stdin) is allowed, and a path that is not a literal word is denied. It is the only rule that applies to `gh pr edit`.
- Built with Go 1.27.5.

## v0.3.5 - 2026-12-06

- A PR created with `gh api` is now checked. A POST to `repos/<owner>/<repo>/pulls` needs `-F draft=true` under `require-draft`, and is denied under `require-labels` or `require-milestone` with a request to use `gh pr create`. `--input` to that endpoint and a GraphQL `createPullRequest` mutation are denied because they cannot be inspected. Previously these were allowed without checks.

## v0.3.4 - 2026-11-29

- Built with Go 1.27.4, which includes security fixes to cgo, the `go` command, the compiler, the linker, and the `net/http` package.
- README: document that shell commands injected into a skill or slash command are not checked, since they run without PreToolUse hooks.
- README: document that the hook also checks commands run from Code Mode (Claude Code v2.1.323 or later), and that from v2.1.329 a failing hook refuses them only with `"onFailure": "block"`.

## v0.3.3 - 2026-11-11

- `gh pr create` is now checked behind `arch`, `script`, `watch`, and `mise exec` / `mise x`. Previously it was allowed without checks. `watch` without `-x` and `script -c` / `mise exec -c` run their command in a shell, so it is parsed as a script, and `mise -C <dir>` is taken into account like `env -C`.
- `gh` run by `find -exec`, `-execdir`, `-ok`, `-okdir`, or GNU `parallel` is denied with a request to write the command plainly, as for `xargs gh`, because its arguments are assembled at run time. A literal subcommand other than `pr create`, such as `find . -exec gh pr view {} \;`, is still allowed.

## v0.3.2 - 2026-11-07

- Backslash escapes in unquoted words are now removed before matching, so `g\h pr create` and `gh p\r create` are checked. Previously they were allowed without checks.
- `gh pr create` is now checked behind `timeout`, `nice`, `stdbuf`, `caffeinate`, and `sudo`. `sudo -D <dir>` is taken into account like `env -C`.
- `xargs gh` is denied with a request to write the command plainly, because the arguments it reads from stdin cannot be inspected. `xargs gh <subcommand> ...` with a literal subcommand other than `pr create` is still allowed.
- A command that cannot be inspected is now also denied when its `pr create` is partly quoted or escaped, such as `gh 'p'r create "$@"`.

## v0.3.1 - 2026-11-03

- No behavior changes. This is the first release published as an immutable GitHub release, so its tag and assets cannot be changed; earlier releases stay mutable.
- README: document that the hook also checks the commands the Monitor tool starts (Claude Code v2.1.314 or later).

## v0.3.0 - 2026-10-23

- Parse the Bash command as a shell script instead of splitting it into words. `gh pr create` is now checked after a newline or an operator without spaces, in subshells, blocks, command substitutions, and control flow, behind `command`, `builtin`, `env`, `exec`, `time`, and `nohup`, and in `bash -c` scripts. Previously these were allowed without checks.
- `cd <dir>` is now taken into account after `;` and a newline, inside subshells, and as `builtin cd`.
- Every `gh pr create` in a command is checked, not just the first.
- A command that looks like it creates a PR but cannot be inspected statically (`eval`, `$GH pr create`, a non-literal `--label`, `--repo`, or `cd` target, a shell reading from stdin, or a parse error) is denied with a request to write it plainly.

## v0.2.0 - 2026-10-15

- `gh pr create` is now denied when the config cannot be read or parsed. Previously the hook exited with an error, which Claude Code treats as non-blocking, so the command went through.
- README: recommend `"onFailure": "block"` in the hook config.

## v0.1.0 - 2026-10-03

Initial release.
