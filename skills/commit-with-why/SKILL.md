---
name: commit-with-why
description: Preview or create a Git commit with git commit-with-why when the user or repository asks for it. Ground the reason in the task and staged changes, and verify any required DCO sign-off.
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

## Preview and commit

Use manual mode to keep the diff and reason local. Add `--signoff` to both
commands when appropriate. The Git setting `commit-with-why.signoff` can also
enable it. If a preview shows an unexpected sign-off, resolve it before committing.

```sh
git commit-with-why --provider=manual --dry-run
```

Enter the reason at the prompt. Check the staged paths, proposed message and
any trailer. For an authorized commit, run the following command and enter the
same reason again.

```sh
git commit-with-why --provider=manual
```

Read the actual prompts. Confirm with `y` only at the final commit prompt
after checking the preview. Use `e` to edit or a blank line to cancel.
If a hook fails or the branch, index or identity changes, inspect the cause
and review the staged changes again before retrying.

Cancellation can exit successfully. Verify that HEAD advanced and check
`git show -1 --format=full --name-status` and `git status --short`. Confirm
the committed paths, reason and any required `Signed-off-by` trailer.
Publishing or rewriting history requires separate authorization.
