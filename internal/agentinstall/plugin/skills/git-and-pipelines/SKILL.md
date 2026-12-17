---
name: git-and-pipelines
description: Commit and push MainPath work on main or a feature branch, then wait for the GitLab pipeline of that commit. Use after code changes, before calling a task done.
---

# Git and pipelines

Use `mainpath` in place of `mp` on Windows.

A MainPath change is not done when it is pushed. It is done when the pipeline for **that commit SHA** has status `success`.

## Branch policy

- Allowed: `main`, or a named feature branch (`feat/…`, `fix/…`, `chore/…`).
- Default to `main` unless the user or a project-local `AGENTS.md` they wrote asks for a feature branch.
- Never work on `cursor/…` or other agent-generated branches. If you are already on one, switch to `main` or a feature branch.
- Never force-push. Never amend someone else's commit. Never rewrite published history.

## After the work is complete

1. Commit with a clear message. Push the current branch.
2. Resolve the MainPath project (open parent folder; `platform_projects_list` / workspace layout).
3. Call **`platform_pipelines_wait`** with `projectId` (or slug), `repositoryName` (the repo you pushed), and `sha` of the commit you pushed.
4. `pending` and `running` are not finished.
5. On `failed` or `canceled`: call `platform_pipelines_job_log` for the failed job, fix the code, push, wait again.
6. Do not edit `.gitlab-ci.yml` to "make CI pass". If the failure is generated CI or platform infra, use `report-blocker`.
7. An older green pipeline does not count.

CLI equivalent: `mainpath pipelines wait --project <id-or-slug> --repo <name> --sha <sha>`.

## Stores

Do not call store deploy MCP tools and do not upload builds to App Store Connect or Play Console. CI does that.
