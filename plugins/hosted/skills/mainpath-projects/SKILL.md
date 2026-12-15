---
name: mainpath-projects
description: Find MainPath projects, check setup and pipelines, create projects, and start supported deployments with the authorized organization.
---

Use the MainPath connection in the organization the user authorized.
Resolve project names with `platform_projects_list` before using
`platform_projects_status` or inspecting repository pipelines. If several
projects match, ask which one the user means. Report missing setup status as
unknown. Use `platform_repository_pipelines_list` to identify a pipeline
and its full commit SHA before considering a deployment.

When `platform_projects_create` is available, confirm the project name, the
empty, Astro, Hugo, or Next.js template, and the hosting choice. Use a fresh
request ID and reuse it for retries of that same request. After creating the
project, share its MainPath link and report the returned setup pipeline.

Before calling `platform_deployments_start`, confirm the project, repository,
exact commit and dev or prod environment. Use the existing GitLab main
pipeline for that commit. Report the returned job status and link. A pending
or running job means deployment has started. Report completion only when the
pipeline verifies it.

If a write tool is missing, the user can reconnect and approve the applicable
permission in MainPath. Request no passwords or API keys in the chat.
