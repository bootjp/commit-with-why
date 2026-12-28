---
name: commit-with-why
description: Use git commit-with-why when a user or repository requests it. Preview or create a commit, check a provider's suggested reason against the evidence, and verify any required DCO sign-off.
---

# Commit With Why

Use the [Commit With Why CLI](https://github.com/bootjp/commit-with-why) to record
the problem a change solves. Preview requests stop at the preview. Only create
a commit when the user authorized it.

## Prepare the reason

1. Read the repository's commit and sign-off rules. Inspect `git status --short`
   and `git diff --cached`. The tool commits the **entire index**. If it includes
   unrelated changes, preserve them and resolve the scope before proceeding.
   When staging is authorized, stage only the intended paths or hunks. An empty
   index opens a file picker, even for a dry run.
2. Find the reason in the request, failing test or design and check that the
   staged changes address it. Use a single line in the project's language and
   style. For example, `Prevent duplicate charges when a payment times out`
   explains why the retry logic changed. Ask for missing intent if the evidence
   does not establish it.
3. Check `git commit-with-why -h`. For a required or requested sign-off, use
   `--signoff` with a supporting version. Verify that the contributor can
   certify this change. Compare `git var GIT_AUTHOR_IDENT` and
   `git var GIT_COMMITTER_IDENT` with the project's requirements. Git signs
   off as the committer. Never invent a trailer for another author.

## Inspect the provider input

When the CLI offers to send a diff, inspect this view from the repository
root. Git's usual rename summary can hide an entire file that the CLI
includes as a deletion and an addition.

```sh
git --no-optional-locks --no-pager --no-replace-objects \
  -c core.fsmonitor=false -c core.quotePath=true diff --cached \
  --no-ext-diff --no-textconv --no-color --no-renames --submodule=short \
  --ignore-submodules=dirty --ita-invisible-in-index --no-relative \
  --unified=2 --no-indent-heuristic --
```

Read the full staged text of every matching document. Paths such as
`docs/architecture_overview.md` can match outside a design directory.
Check `designDoc` in the installed version's `git.go` for exact rules.

This Bash example lists a superset of the documents by extension. It
passes NUL-delimited paths from Git directly to the index lookup. Never
paste a filename from the diff into a shell command.

```bash
(
  set -o pipefail
  git --no-pager --no-replace-objects -c core.fsmonitor=false diff --cached \
    --name-only -z --no-renames --diff-filter=AMT --ita-invisible-in-index \
    --no-ext-diff --no-textconv --no-relative -- \
    ':(icase)*.md' ':(icase)*.mdx' ':(icase)*.rst' ':(icase)*.adoc' \
    ':(icase)*.txt' ':(icase)*.markdown' |
  while IFS= read -r -d '' path; do
    printf '\n%q\n' "$path"
    git --no-replace-objects -c core.fsmonitor=false cat-file blob ":0:$path" || exit 1
  done
)
```

Compare the output with the staged paths. A document may contain lines
outside the diff. If the command fails or you cannot verify every input,
decline transmission.

The CLI captures its input before it asks to send. If HEAD or the index
changes, decline the prompt and exit. Inspect the new diff and staged
documents, then restart the command. Restaging cannot update an open prompt.

## Preview and commit

Use the provider requested by the user or project. The examples use Codex.
For Claude Code, substitute `--provider=claude`. Add `--signoff` when required
or requested. Check the preview even if `commit-with-why.signoff` is set.

```sh
git commit-with-why --provider=codex --dry-run
```

Respond to the prompt you actually see. Sending evidence and creating a
commit are separate decisions.

- **Send evidence.** Even a dry run can send the staged diff and the full
  staged text of matching design documents. Answer `y` only
  when sharing that content with this provider is authorized. Otherwise
  decline. A translation prompt sends only the reason and also needs consent.
- **Check a suggestion.** Compare the quotation with the staged document
  and the change. Choose `1` if the quote supports the reason and the subject
  fits the project, `2` to write a better subject, or `3` to cancel.
- **Supply a reason.** If the CLI asks directly, derive the subject from the
  request, failing test or approved design. A design committed earlier can
  guide you even though the CLI only checks staged documents. Keep unrelated
  files out of the index.

For a preview request, stop here. For an authorized commit, run the command
below and apply the same checks. A separate dry run is optional. A second
provider call can give a different answer.

```sh
git commit-with-why --provider=codex
```

At the final commit prompt, check the paths, reason and sign-off. Record
the current HEAD or note that this will be the first commit. Save the
reviewed index's tree ID with `git write-tree` before confirming with `y`.
Use `e` to edit the subject or a blank line to cancel.

Cancellation can exit successfully. Verify that HEAD advanced or that
the first commit exists. Compare `git rev-parse --verify "HEAD^{tree}"`
with the saved ID. A hook can stage another hunk in the same file without
changing the list of paths. Check `git show -1 --format=full --name-status`
and `git status --short` for the paths, reason and any required
`Signed-off-by` trailer. If a hook fails or any check disagrees, inspect
the result before retrying. Git may already have created a commit.
Publishing or rewriting history requires separate authorization.
