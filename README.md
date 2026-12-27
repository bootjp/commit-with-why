# Commit With Why

Commit With Why is a small interactive CLI that records why a change was needed in its Git commit message. It uses only the Go standard library and honors your Git hooks and signing settings.

[日本語](README.ja.md)

## Usage

You need Git and Go 1.21 or later. On macOS or Linux, run these commands from the source directory.

```sh
mkdir -p "$HOME/.local/bin"
GOBIN="$HOME/.local/bin" go install -trimpath .
export PATH="$HOME/.local/bin:$PATH"
git commit-with-why -h
```

The Go module is `commit-with-why`. If you already use `git whycommit`, you can also install the binary under that name.

```sh
install -m 755 "$HOME/.local/bin/git-commit-with-why" "$HOME/.local/bin/git-whycommit"
```

Run the tool in the repository where you want to commit. If you have staged changes, the tool uses only those changes. Otherwise, it opens a file selector.

```sh
git add -p                                     # Optional: stage individual hunks
git commit-with-why                             # Codex CLI
git commit-with-why --provider=claude           # Claude Code CLI
git commit-with-why --provider=manual           # Enter a reason locally
git commit-with-why --dry-run                   # Preview; provider calls require consent
git commit-with-why --provider=manual --dry-run # Offline preview
```

The prompts run in your terminal. Commit With Why creates new commits. Use Git directly to pass options to `git commit`, amend a commit, or push.

## Selecting files to stage

Use Up and Down to move, Left and Right to collapse and expand directories, and Space to toggle a checkbox. Press Enter to review the selection or `q` to cancel.

Checking a directory selects all changed files under it. Expand a directory to check individual files, or uncheck files after selecting the entire directory. A partially selected directory shows `[-]`. When the tree is unavailable, such as with piped input, select by number, for example `1,4,6`.

The selector includes modified or deleted files and untracked files that Git does not ignore. Changes inside submodules are outside its scope. The CLI lists the selected files and stages them after you confirm. The files stay staged if you later cancel the commit.

`--dry-run` previews the operation before any commit is created. If there are no staged changes, it only lists the selected files. With staged changes, it can still contact an AI provider if you approve the request. For an offline preview, use `--provider=manual --dry-run`.

## The `git w commit` alias

Run `git config --show-origin --get alias.w` in your working repository to check whether `w` is already set. If it is available, add the alias as follows.

```sh
git config --global alias.w '!f() { if [ "${1-}" != commit ]; then printf "%s\n" "Usage: git w commit [options]" >&2; return 2; fi; shift; git commit-with-why "$@"; }; f'
git w commit --provider=manual --dry-run
```

Use `--local` in place of `--global` to set the alias for the current repository only. Quote option values that contain spaces.

## Output language

With `en`, the prompts and final commit message are in English. If you enter a reason containing Japanese or other CJK characters, you can review an English translation after separately approving a request to Codex or Claude Code. The translation request includes only the reason you typed. If you decline or use `--provider=manual`, you can enter the reason again in English without contacting a provider. The check uses character scripts as a heuristic.

With `ja`, AI suggestions are in Japanese and the tool uses manually entered reasons as written. Evidence quotes stay in their original language under either setting.

Settings are applied in this order.

1. To set your preference for the current repository, run `git config --local commit-with-why.language en` there. Git ordinarily stores this setting in `.git/config` outside the commit history. To clear it, run `git config --local --unset commit-with-why.language`.
2. To share a setting with the team, put it in `.commit-with-why.json` at the repository root. This project uses `{"language":"en"}`.
3. For a user-wide setting, use `${XDG_CONFIG_HOME}/commit-with-why/config.json`. If `XDG_CONFIG_HOME` is unset, use `~/.config/commit-with-why/config.json`. One example is `{"language":"ja"}`.
4. The default is `ja`.

At each level, the new name takes precedence. When it is absent, the tool checks the old key `whycommit.language`, the repository file `.whycommit.json`, or the user-wide file `${XDG_CONFIG_HOME}/whycommit/config.json`. If `XDG_CONFIG_HOME` is unset, the old user-wide file is `~/.config/whycommit/config.json`. To remove a local override entirely, also unset the old key if you set it before.

This example creates a user-wide configuration file.

```sh
config_dir="${XDG_CONFIG_HOME:-$HOME/.config}/commit-with-why"
mkdir -p "$config_dir"
# For a new file only. If it already exists, edit language in place.
(set -C; printf '%s\n' '{"language":"ja"}' > "$config_dir/config.json")
```

## Example session

If there is no eligible design document, enter the reason yourself. This example shows the English prompts.

```text
Why is this change needed? (Describe the problem or constraint. Leave blank to cancel.)
> Prevent duplicate charges when retrying after a timeout

Proposed commit message:
Prevent duplicate charges when retrying after a timeout

Commit with this message? [y commit / e edit / Enter cancel]
```

If you stage an eligible design document such as an ADR, RFC, or spec, the tool asks for consent before sending data to the AI provider. When you answer `y`, it passes **the staged diff and the full staged text of the matching documents** to the selected CLI. The provider compares the diff with the documents and returns a proposed reason, the path to its source, and a quote.

Commit With Why offers to accept the suggestion, enter your own reason, or cancel only after it finds the quote in the staged version of the cited file. Decide whether the quote explains the change. After accepting a suggestion, review and confirm the commit. The tool sends a reason you type to a provider only if you separately approve a translation request.

You can enter a reason yourself if the provider is unavailable, it returns no evidence, the document is too large, or you decline to send the data. Use `--provider=manual` to skip the provider. Review the diff for secrets or information you cannot share, and decline the request if you find any.

## Implementation and limits

- Eligible document paths include `docs/adr/retry.md`, `docs/design/cache.md`, `RFC-storage.md`, and `設計.md`. See `designDoc` in [`git.go`](git.go) for the path rules. Only documents with staged changes can serve as evidence.
- The tool reads the diff and documents from the Git index and object database. Documents must be regular files. An oversized diff, an unreadable document, missing evidence, or an invalid provider response leads to manual entry. The tool stops if it cannot verify the full set of changes, for example if the index exceeds its size limit.
- The tool treats provider output as text and never executes it as a shell command, Git argument, or instruction. AI features use the Codex or Claude Code CLI with your account. Communication, billing, and data retention depend on the CLI and account settings.
- On final confirmation, the tool rechecks HEAD, the branch, and the index. It cancels the commit if any of them changed. Git locks the index after this check, so avoid staging or committing concurrently in the same working tree.
- The tool runs `git commit --cleanup=verbatim -F -`. If a hook refuses the commit, the command returns an error without skipping the hook or retrying. Changes made by hooks follow normal Git behavior.

## Development

```sh
go test ./...
go vet ./...
```

File selection and committing were tested on macOS. Linux and Windows have been cross-built. Tests use mock provider responses and run without external service access or authentication. See the [Codex CLI](https://developers.openai.com/codex/cli/reference/) and [Claude Code CLI](https://code.claude.com/docs/en/cli-reference) references for their interfaces.

## Related tools

- [smartcommit](https://github.com/arpxspace/smartcommit) asks the user about the staged diff and generates Conventional Commits. Commit With Why shows a quote from a design document staged with the changes and asks you to confirm the reason.
- [aic](https://www.aic-commit.dev/docs/usage/) and [git-ai-commit](https://github.com/takai/git-ai-commit) cover overlapping workflows such as interactive staging or integration with existing AI CLIs. Commit With Why asks for a reason when it has no supporting evidence.
- [git why](https://github.com/maledadams/git-why) records reasons and prompts in Git trailers for later retrieval. Commit With Why focuses on confirming the reason before the commit.
- [groktools/whycommit](https://github.com/groktools/whycommit) is a separate project that prompts for a Why section using Git templates and hooks.

## License

[MIT](LICENSE)
