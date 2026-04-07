# How To Share This Repro With The GoFrame Community

## Recommended Way

The best way is to publish this directory as a small public GitHub repository and put that link into the issue.

Why this is the best option:

- maintainers can clone and run it directly
- the reproduction steps are already documented in `README.md`
- the issue stays short, while the full code stays available
- if maintainers ask for a tweak, you can update the repo without rewriting the issue

## Suggested Repository Name

Use a very explicit name, for example:

- `goframe-query-slice-repro`
- `goframe-repeated-query-bug-repro`

## Suggested Repository Contents

Keep only the minimal files:

- `go.mod`
- `go.sum`
- `main.go`
- `proto/repro.proto`
- `proto/repro.pb.go`
- `README.md`
- `ISSUE.md`

This is already enough for maintainers to reproduce the problem.

## Recommended README Structure

Your current `README.md` is already close. It should clearly contain:

1. what the bug is
2. exact commands to run
3. exact curl command
4. expected result
5. actual result

## How To Publish It

If you want to publish this folder as a repo, the usual flow is:

```bash
git init
git add .
git commit -m "Add minimal repro for repeated query binding bug"
git branch -M main
git remote add origin <your-github-repo-url>
git push -u origin main
```

Then open the GoFrame issue and include:

- a short summary
- the exact curl request
- the actual vs expected output
- a link to the repro repo

## If You Do Not Want To Create A Repo

Second-best options:

1. Upload a zip file to the issue if GitHub allows it.
2. Put the reproduction code in a Gist and link it.
3. Paste only the minimal code snippets into the issue body.

These options work, but they are less convenient for maintainers than a dedicated repo.

## Recommended Issue Workflow

1. Create the public repro repo.
2. Open a GoFrame GitHub issue.
3. Paste the content from `ISSUE.md`.
4. Add the repro repo link near the top of the issue.
5. Mention that the problem reproduces for both protobuf-generated types and plain structs.

## Short Issue Comment Version

If you want a shorter issue body, keep this structure:

1. Problem summary
2. Reproduction steps
3. Actual result
4. Expected result
5. Repro repo link

That is usually enough for maintainers to start.
