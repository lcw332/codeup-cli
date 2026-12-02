---
name: codeup-cli
description: Operate Aliyun Yunxiao Codeup repositories and pull requests with the codeup CLI, or maintain the codeup-cli Go project when requested. Use for Codeup/云效 workflows or codeup.aliyun.com remotes, not GitHub or GitLab PRs.
---

# Codeup CLI

Use `codeup` for Aliyun Yunxiao Codeup work instead of hand-writing OpenAPI requests or using a browser. Use GitHub's `gh` only when the target repository is hosted on GitHub.

## Confirm the tool and credentials

Check the executable before choosing an install method:

```bash
command -v codeup
codeup --help
```

If it is missing, report it and install only after the user authorizes dependency installation. On macOS, prefer the prebuilt Homebrew cask:

```bash
brew install --cask codeup
```

Otherwise install from source:

```bash
go install github.com/lcw332/codeup-cli/cmd/codeup@latest
```

Inside the `codeup-cli` source repository, use `go run ./cmd/codeup ...` when testing local changes.

Configuration priority is command-line flags, then environment variables, then `~/.config/codeup/config.json`. Check the effective non-secret configuration with:

```bash
codeup config get
```

Required credentials:

- `CODEUP_TOKEN` or `codeup config set token ...`
- `CODEUP_DOMAIN` or `codeup config set domain ...`
- `CODEUP_ORG_ID` or `codeup config set org-id ...` only for the centralized deployment

Never print, echo, commit, or place a real token directly in a shell command if the user can instead provide it through the environment or CLI config. Do not repeat a token even if a configuration command unexpectedly displays it. If credentials or the deployment domain are missing, ask the user to configure them rather than guessing.

## Resolve the repository first

Repositories accept either a numeric Codeup repository ID or a full path such as `myorg/demo-repo`.

```bash
codeup repo list --search demo --json
codeup repo get myorg/demo-repo --json
codeup repo get 2813489 --json
```

When working in a checkout, inspect `git remote get-url origin`. For a Codeup remote, the repository path is the portion after `codeup.aliyun.com/` with any trailing `.git` removed. If the remote or target repository is ambiguous, list or get the repository before mutating anything.

Use `--json` when another command or script will consume the result.

## List and inspect PRs

```bash
codeup pr list --repo 2813489 --state opened --json
codeup pr list --repo myorg/demo-repo --search login --per-page 100 --json
codeup pr list --repo myorg/demo-repo --author USER_ID --reviewer USER_ID --page 2 --json
```

Key details:

- Accepted `--state` values are `opened`, `merged`, and `closed`.
- API JSON may return state in uppercase, such as `MERGED`.
- PR IDs in commands are the repository-local ID from a URL like `change/15`, not a global request ID.
- `--repo`, `--author`, and `--reviewer` accept repeated values or comma-separated values.

## Create or update a PR

For a numeric repository ID, the source and target project IDs default to that ID:

```bash
codeup pr create --repo 2813489 \
  --source feat/login --target master \
  --title "支持登录" --description "实现登录功能"
```

For a repository-path form, provide the source and target project IDs explicitly:

```bash
codeup pr create --repo myorg/demo-repo \
  --source-project-id 2813489 --target-project-id 2813489 \
  --source feat/login --target master \
  --title "支持登录" --json
```

Optional create flags include `--description`, repeated `--reviewer`, comma-separated `--work-items`, and `--ai-review`.

Update a PR by local ID:

```bash
codeup pr update 15 --repo 2813489 --title "新的标题"
codeup pr update 15 --repo 2813489 --description "新的描述" --json
```

`pr update` requires at least one of `--title` or `--description`. An explicitly empty `--description ""` clears the description.

## Change PR lifecycle state

```bash
codeup pr wip on 15 --repo 2813489
codeup pr wip off 15 --repo 2813489
codeup pr close 15 --repo 2813489
codeup pr reopen 15 --repo 2813489
```

WIP is represented by a `[wip]` prefix in the PR title. The command updates the title idempotently.

`codeup pr delete` does not hard-delete: Codeup OpenAPI has no hard-delete operation, so this command closes the PR. Use `close` when that is the intended behavior, and explain the limitation before using `delete` in response to a request that expects permanent deletion.

Before lifecycle mutations, confirm the repository and local PR ID with `pr list` or `repo get` when either is not already unambiguous.

## Maintain the codeup-cli project

When asked to change this CLI:

- Command definitions live in `internal/cli/`; HTTP models and methods live in `internal/api/`; configuration and environment loading live in `internal/config/`.
- Keep Cobra handlers thin and put reusable API behavior in the `internal/api` client.
- Use `pr`, not `mr`, for new user-facing commands, files, and concepts. Codeup's wire/API terminology may still contain `changeRequests`.
- Use API tests with `httptest` for request paths, query parameters, payloads, and response decoding.
- Run `go test ./...` and `go vet ./...`; when the repository instructions require it, run `make test` as well.
- Preserve JSON output and keep human-readable output separate from machine-readable output.
