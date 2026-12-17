---
name: import-existing-project
description: Imports an existing local codebase into a new MainPath project via platform_projects_import_local.
---

# Import existing project

Use `mainpath` in place of `mp` on Windows.

Bring a folder that already exists on disk onto MainPath. This is not a git remote add.

## Prerequisites

If any of these fail, stop and say what is missing. Use the `setup-and-login` skill.

- MainPath account
- `mp` CLI installed
- Signed in (`mainpath whoami` or MCP `platform_whoami`)
- MainPath CLI MCP connected (`mainpath-local` or `mainpath`)

## Allowed stacks

Read [supported-stacks.md](../supported-stacks.md). If the repo is not a listed stack: stop. Do not map Django to NestJS or Vue to Next.js.

## Do this

1. Confirm the local path (usually the current workspace root) and a project name.
2. Call MCP **`platform_projects_import_local`** with at least `path` and `name`. Optional: `slug`, `description`, `workspaceRoot`, `repositories[]`.
3. Wait for the tool to finish.
4. Tell the user to open the **cloned workspace** from now on, not only the original folder.
5. Start apps with `mainpath run-local`.

## Never

- Do not `git clone` platform repos as a workaround when create/import/watch fails.
- Do not overwrite `.gitlab-ci.yml` or `env/*.generated.env`.
- Do not commit secrets.
