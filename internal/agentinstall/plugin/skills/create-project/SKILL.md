---
name: create-project
description: Creates a new MainPath project through MCP (demo JSON, create, watch, clone). Use when the user wants a new empty platform project rather than importing existing local code.
---

# Create project

Use `mainpath` in place of `mp` on Windows.

Create a **new** MainPath project in the signed-in user's organization. For an existing folder, use `import-existing-project` instead.

## Prerequisites

If login or MCP is missing, follow `setup-and-login` first.

## Allowed stacks

Read [supported-stacks.md](../supported-stacks.md). Refuse unsupported stacks.

## Do this

1. Call `platform_whoami`. Use that organization. If the user has several orgs, ask which one.
2. Call `platform_projects_demo_json` with `minimal: true` unless the user asked for every stack.
3. Adapt the JSON (`name`, `repositories[].type` / `techStack`). Leave memberships empty unless the user specified otherwise.
4. Call **`platform_projects_create`** with that payload.
5. Call **`platform_watch`** with `subject: "project"` and the returned project id. Do not skip this.
6. Call **`platform_projects_clone`** with the project slug or id.
7. Tell the user to open the cloned **project folder** (parent of the sibling repos), then start apps with `mainpath run-local`.

CLI equivalents: `mainpath platform projects demo-json`, `create --from-json --watch`, `clone`.

## Never

- Do not create GitLab groups or repos outside these tools.
- Do not edit `.gitlab-ci.yml` or `env/*.generated.env` after clone.
- Do not expose internal infrastructure terms from status/watch payloads.
