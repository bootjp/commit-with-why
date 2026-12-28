# Commit With Why

Commit With Why asks why a change was needed before you commit, then records the reason you confirm in the Git commit message.

```text
Why is this change needed? (Describe the problem or constraint. Leave blank to cancel.)
> Prevent duplicate charges when retrying after a timeout

Proposed commit message:
Prevent duplicate charges when retrying after a timeout
```

[日本語](README.ja.md)

## Quick start

### Install

#### Homebrew on macOS

If you use Homebrew, run these commands. Homebrew selects the prebuilt binary for Apple silicon or Intel. You need Git to use the CLI.

```sh
brew tap bootjp/commit-with-why https://github.com/bootjp/commit-with-why.git
brew install bootjp/commit-with-why/commit-with-why
git commit-with-why -h
```

#### Download a binary on macOS or Linux

You need Git and a terminal. Download the archive for your system from the [latest GitHub release](https://github.com/bootjp/commit-with-why/releases/latest). The prebuilt binary runs without Go.

| System | Archive |
| --- | --- |
| macOS on Apple silicon | `commit-with-why-macos-arm64.tar.gz` |
| macOS on Intel | `commit-with-why-macos-amd64.tar.gz` |
| Linux on ARM64 (aarch64) | `commit-with-why-linux-arm64.tar.gz` |
| Linux on x86-64 | `commit-with-why-linux-amd64.tar.gz` |

From the download directory, run the following commands with the archive name for your system. This example uses macOS on Apple silicon.

```sh
mkdir -p "$HOME/.local/bin"
tar -xzf commit-with-why-macos-arm64.tar.gz -C "$HOME/.local/bin" git-commit-with-why
export PATH="$HOME/.local/bin:$PATH"
git commit-with-why -h
```

If a new terminal cannot find the command, add the `export PATH` line to your shell startup file.

### Preview a commit message

Sign in to the Codex CLI or Claude Code to receive suggestions. Stage the
changes you intend to commit. If the change includes a design
document, stage it too so the provider can cite the reason.

```sh
git commit-with-why --provider=codex --dry-run
```

Use `--provider=claude` for Claude Code. Even a dry run can send the staged
diff and matching documents after you consent. [Check the quote and the
suggested reason](#use-ai-with-a-design-document) before accepting. If no
document qualifies, the CLI asks for a reason directly. With an empty index,
it previews your file selection and exits.

To commit, run the same command without `--dry-run`. Review the new proposal
and press `y` at the final commit prompt, `e` to edit or Enter to cancel.

### Sign off a commit

If the project requires a Developer Certificate of Origin (DCO), read its terms before signing off. Use `--signoff` or `-s` to preview the reason and the `Signed-off-by` trailer together.

```sh
git commit-with-why --provider=codex --signoff --dry-run
git commit-with-why --provider=codex -s
```

Check the name and email before confirming. Git uses the committer identity for the trailer, which can differ from the author. A DCO sign-off is separate from a GPG or SSH signature. If `git commit-with-why -h` omits `-signoff`, [build from source](#build-from-source) with a revision that supports it.

Sign-off is off by default. To enable it for this repository, run the following command.

```sh
git config --local commit-with-why.signoff true
```

Use `--global` for a user-wide default. A local Git boolean overrides the global value. Explicit flags take priority. Use `--no-signoff` or `--signoff=false` to omit the trailer for one commit where the project permits it.

## Agent skill

The [commit-with-why skill](skills/commit-with-why/SKILL.md) guides an agent through reviewing the staged changes, checking a provider's citation and verifying the commit. If the design was committed separately, the agent can use it to compose the reason at the prompt. Copy the `skills/commit-with-why` directory into your agent's skills directory. Install the CLI separately and make sure `git commit-with-why -h` works in the agent's shell.

Example request: “Use `$commit-with-why` to preview why the staged change is needed. Check the DCO sign-off and stop before committing.”

## Use AI with a design document

Stage a design document such as `docs/adr/retry.md` along with your changes. To use Codex, sign in to its CLI and run the following command.

```sh
git commit-with-why --provider=codex
```

To use Claude Code, sign in to its CLI and run `git commit-with-why --provider=claude`. If you use the same provider regularly, [set it as your default](#default-provider).

If you answer `y` at the send prompt, the tool sends the staged diff and the full staged text of matching documents to the selected provider. This also applies with `--dry-run`. [Inspect the provider input](skills/commit-with-why/SKILL.md#inspect-the-provider-input) before approving. The tool expands renamed files into deletions and additions, which can include text hidden by Git's usual rename summary.

The tool captures the input before it asks to send. If HEAD or the index changes while the prompt is open, decline, exit and review the new input before restarting. Paths such as `docs/architecture_overview.md` can match even outside a design directory. See `designDoc` in [git.go](git.go) for the path rules.

The tool checks that the quote appears in the staged version of the document. If it finds a match, review the proposed reason and quote, then choose whether to accept it, enter your own reason, or cancel. Decide whether the quote explains the change. Even if you accept the reason, the commit still requires a final confirmation.

If you decline to send the data, the tool asks you to enter a reason yourself. It does the same if the provider is unavailable, supplies no evidence, or the document is too large. When the output language is English, translating a reason you typed requires separate consent. The translation request includes only the reason you entered.

## Selecting files to stage

If you have staged changes, the tool uses only those changes. To stage individual hunks, run `git add -p` first. If you have no staged changes, the tool opens a file selector.

Use Up and Down to move, Left and Right to collapse and expand directories, and Space to toggle a checkbox. Press Enter to review the selection or `q` to cancel.

Checking a directory selects all changed files under it. Expand a directory to check individual files, or uncheck files after selecting the entire directory. A partially selected directory shows `[-]`. When the tree is unavailable, such as with piped input, select by number, for example `1,4,6`.

The selector includes modified or deleted files and untracked files that Git does not ignore. Changes inside submodules are outside its scope. The CLI lists the selected files and stages them after you confirm. The files stay staged if you later cancel the commit.

## Optional alias and old command name

Run `git config --show-origin --get alias.w` in your working repository to check whether `w` is already set. If it is available, add the alias as follows.

```sh
git config --global alias.w '!f() { if [ "${1-}" != commit ]; then printf "%s\n" "Usage: git w commit [options]" >&2; return 2; fi; shift; git commit-with-why "$@"; }; f'
git w commit --provider=codex --dry-run
```

Use `--local` in place of `--global` to set the alias for the current repository only. Quote option values that contain spaces.

If you already use `git whycommit`, you can also install the binary under that name.

```sh
install -m 755 "$HOME/.local/bin/git-commit-with-why" "$HOME/.local/bin/git-whycommit"
```

## Default provider

Starting with v0.1.1, set your default with the Git config key `commit-with-why.provider`. With v0.1.0, use `--provider` to choose a provider for each run.

To use Claude Code by default across your repositories, run the following command.

```sh
git config --global commit-with-why.provider claude
```

To use Codex in a particular repository, run this command there.

```sh
git config --local commit-with-why.provider codex
```

Accepted values are `codex`, `claude`, and `manual`. Repository settings take precedence over user-wide settings. The `--provider` flag overrides Git config for that run. If you leave both unset, Commit With Why uses `codex`. Choosing a provider in Git config still requires you to approve any request before data is sent.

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

## Implementation and limits

- The Go module is `commit-with-why`. The implementation uses only the Go standard library.
- New commits honor your Git hooks and signing settings. Use Git directly to amend a commit, push, or pass options beyond those listed in `git commit-with-why -h`.
- Eligible document paths include `docs/adr/retry.md`, `docs/design/cache.md`, `RFC-storage.md`, and `設計.md`. See `designDoc` in [`git.go`](git.go) for the path rules. Only documents with staged changes can serve as evidence.
- The tool reads the diff and documents from the Git index and object database. Documents must be regular files. An oversized diff, an unreadable document, missing evidence, or an invalid provider response leads to manual entry. The tool stops if it cannot verify the full set of changes, for example if the index exceeds its size limit.
- The tool treats provider output as text and never executes it as a shell command, Git argument, or instruction. AI features use the Codex or Claude Code CLI with your account. Communication, billing, and data retention depend on the CLI and account settings.
- On final confirmation, the tool rechecks HEAD, the branch, and the index. It cancels the commit if any of them changed. Git locks the index after this check, so avoid staging or committing concurrently in the same working tree.
- The tool runs `git commit --cleanup=verbatim -F -`. With sign-off enabled, it rechecks the previewed committer identity and passes `--signoff` to Git. If a hook refuses the commit, the command returns an error without skipping the hook or retrying. Changes made by hooks follow normal Git behavior.

## Development

### Build from source

With Git and Go 1.21 or later installed, run these commands from the source directory.

```sh
mkdir -p "$HOME/.local/bin"
go build -trimpath -o "$HOME/.local/bin/git-commit-with-why" .
export PATH="$HOME/.local/bin:$PATH"
git commit-with-why -h
```

### Tests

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
