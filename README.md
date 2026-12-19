# Commit With Why

**A Git CLI that asks why before committing.**

Git already shows what changed. This Go CLI asks for the reason before creating a local commit. If you include a design document in the staged changes, you can let Codex or Claude Code propose a reason and show the supporting quote. You decide whether it is right. Without a usable source, the tool asks you rather than guessing.

[日本語](README.ja.md)

## Quick start

Requirements: Git and Go 1.21 or later. A provider is **not** required for manual mode.

From the source directory, run these commands in a shell on macOS or Linux:

```sh
mkdir -p "$HOME/.local/bin"
GOBIN="$HOME/.local/bin" go install -trimpath .
export PATH="$HOME/.local/bin:$PATH"
git commit-with-why -h
```

The Go module is `commit-with-why`. If you still use `git whycommit` locally, you can install the same binary under its old name as a compatibility alias:

```sh
install -m 755 "$HOME/.local/bin/git-commit-with-why" "$HOME/.local/bin/git-whycommit"
```

In a Git working tree with a change you can experiment with:

```sh
git commit-with-why --provider=manual --dry-run
```

With nothing staged, select files or directories to preview the staging list. The index is not changed. To preview a commit reason instead, stage an intended change first and run the same command again. Remove `--dry-run` when you want to stage and, after a separate confirmation, commit.

## Usage

| Command | What it does |
|---|---|
| `git commit-with-why` | Uses Codex when an eligible design document is staged and you approve sending the context. |
| `git commit-with-why --provider=claude` | Same workflow using Claude Code. |
| `git commit-with-why --provider=manual` | Ask for the reason without contacting an AI provider. |
| `git commit-with-why --provider=manual --dry-run` | Preview without staging or committing and without contacting a provider. |
| `git commit-with-why -h` | Show command options. |

**1. Choose what goes in.** If anything is staged, only the staged changes are considered. If the index is empty of changes, use the checkbox tree. Up/Down moves, Left/Right collapses or expands without selecting, Space toggles a file or all changed files under a directory, and Enter reviews the selection. Expand a directory and tick only the files you want, or tick the whole directory and untick individual files; `[-]` indicates a partial selection. Press `q` to cancel. Non-interactive input and terminals that cannot show the tree keep the numbered selector (e.g. `1,4,6`). Only the listed changed files are eligible; ignored paths and submodule changes are not picked up by the selector. Review the expanded file list before staging. Use `git add -p` yourself to select part of a file.

**2. Confirm why.** Examples of eligible files are `docs/adr/retries.md` and `docs/design/cache.md` when they are **changed and staged in this commit**. To use an AI provider, you must approve sending the staged diff and the full staged text of the automatically detected design documents. The tool checks that the quoted text appears in the staged document, then asks you to accept the reason, replace it, or cancel. Review the quote and decide whether it explains the change.

**3. Commit or cancel.** Review the proposed message and confirm. Example: `Prevent retries from charging the same order twice.` The tool runs the ordinary `git commit` flow, retaining your commit hooks and signing settings. It never pushes. If you cancel at this point, files you explicitly agreed to stage remain staged.

With changes already staged, `--dry-run` prevents a commit. It can still call a provider if you explicitly authorize it. Use the manual provider for an offline preview. The integration tests use mock provider responses. Live provider calls depend on your CLI and account settings. Consult the provider's data handling and retention policies before approving a request.

## Optional shorthand: `git w commit`

Check whether `git config --show-origin --get alias.w` already returns an alias in your working repository before setting it. If the name is free:

```sh
git config --global alias.w '!f() { if [ "${1-}" != commit ]; then printf "%s\n" "Usage: git w commit [options]" >&2; return 2; fi; shift; git commit-with-why "$@"; }; f'
git w commit --provider=manual --dry-run
```

Use `--local` instead of `--global` to set the alias for just the current repository. Quote any individual option value containing shell spaces, as you would with the full command.

## Output language

With `en`, prompts and the final commit message are in English. If you type a reason containing Japanese or other CJK text, Codex or Claude can translate **only what you typed**, after a separate opt-in; the translation is shown before you commit. Decline, or select `--provider=manual`, to enter English yourself without a translation request. This check catches clear script mismatches, not all non-English writing. Under `ja`, AI suggestions use Japanese and manual wording is kept as typed.

Quoted evidence remains in its original language.

| Priority | Configuration |
|---:|---|
| 1 | Personal override in the current repository: `git config --local commit-with-why.language en`. |
| 2 | Shared repository setting in `.commit-with-why.json` at the Git root. This project ships with `{"language":"en"}`. |
| 3 | User-wide config: `${XDG_CONFIG_HOME}/commit-with-why/config.json`, or `~/.config/commit-with-why/config.json` if XDG is unset. Example: `{"language":"ja"}`. |
| 4 | Default: Japanese. |

At each priority level, the new name takes precedence. If the new setting is absent at that level, the tool also checks the old key `whycommit.language`, repository file `.whycommit.json`, or user config `${XDG_CONFIG_HOME}/whycommit/config.json` (or `~/.config/whycommit/config.json`).

Remove the new personal override with `git config --local --unset commit-with-why.language`. If you also set the old key, unset it to remove that fallback. The repository JSON config controls language only; it does not configure which commands run.

## How it compares

These comparisons describe documented workflows, not a feature benchmark.

| Tool | What it is good at | How this project differs |
|---|---|---|
| [smartcommit](https://github.com/arpxspace/smartcommit) | Asks clarifying questions about the staged diff and writes Conventional Commits. | Closest to the human interview. This tool asks one direct question or presents a candidate grounded in a staged document and an exact quote. |
| [aic](https://www.ai-commit.dev/docs/usage/) | Interactive staging, generated commit messages, and optional grouping into separate commits. | This tool is narrower: one commit, no AI-driven regrouping, and no inferred reason when evidence is missing. |
| [git-ai-commit](https://github.com/takai/git-ai-commit) | Uses existing LLM CLIs, accepts extra context files, and supports layered configuration. | Instead of simply passing context to the generator, this tool checks the returned quote and asks the author to confirm the reason. |
| [git why](https://github.com/maledadams/git-why) | Records a reason, prompt, or alternatives in Git trailers that can be queried later. | This tool focuses on collecting a human-confirmed reason **before** committing, not a trailer schema or history queries. |
| [groktools/whycommit](https://github.com/groktools/whycommit) | An earlier, unrelated project that uses a commit template and hook to prompt for a Why section. | This tool adds interactive staging and optional evidence-backed suggestions. |

## Limits

- This is not a secret scanner. Review what you stage before granting provider access. Oversized or unreadable AI context falls back to manual input.
- The tool rechecks HEAD and the staged index before committing. Do not edit the same index or run another commit concurrently; the final comparison is not an atomic transaction with `git commit`.
- The local staging and commit workflows were tested on macOS. Linux and Windows were cross-built, with runtime behavior still unverified.
- The tool creates local commits and leaves publishing to you. Evaluate each AI suggestion before accepting it.

## Development

```sh
go test ./...
go vet ./...
```

## License

[MIT](LICENSE)

