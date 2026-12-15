---
name: diagnose-mainpath-project
description: Inspect MainPath projects, setup, application logs, and pipelines using the signed-in local MainPath CLI.
---

# Diagnose a MainPath project

Use the local MainPath MCP. If it is unavailable, follow the
`setup-and-login` skill and check organization access first.

1. Call `platform_whoami` to confirm the organization. Use
   `platform_projects_list` to resolve the project the user named.
2. Use `platform_projects_status` for recorded setup status. To track
   running setup, call `platform_watch` for that project.
3. For application errors, use `platform_projects_logs_environments` to
   resolve the environment, then `platform_projects_logs_search`. Use a
   bounded time window and avoid repeating credentials or customer data.
4. For build and deployment failures, use `platform_pipelines_list`,
   `platform_pipelines_wait` and `platform_pipelines_job_log`. Match the
   repository and exact commit SHA before reporting success.
5. For a requested deployment, use the project's established Git and
   pipeline workflow. Follow its rules for production approval.

For a new project, use `create-project`. For an existing folder, use
`import-existing-project`. For an existing project that must run on this
computer, use `platform_projects_clone` and the `run-local` skill.
