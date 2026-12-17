---
name: report-blocker
description: Reports a MainPath blocker to platform operators via platform_agent_report. Use when generated files, permissions, unsupported stacks, or infra pipelines block the agent and the agent cannot fix them.
---

# Report blocker

Use `mainpath` in place of `mp` on Windows.

Call **`platform_agent_report`** only when you cannot continue without a platform operator.

## Report

- Generated `.gitlab-ci.yml` / `env/*.generated.env` would need a change
- Import/create/watch failed and the error is the answer (do not git-clone around it)
- Stack is not in the wizard
- Pipeline failed for a reason you cannot fix in app code (missing runner, bot token, generated job)
- Missing permission after `mainpath login` / `platform_whoami` succeeded

## Do not report

- Unit test or lint failures you can fix
- Forgotten `mainpath run-local` / wrong repo root
- Ordinary merge conflicts
- The user changing their mind

## Payload

- `subject`: short, specific
- `message`: what you tried, the error, no secrets, no full env files
- Optional: `projectId`, `repositoryName`, `commitSha`, `pipelineUrl`, `category` (`generated-file` | `unsupported-stack` | `pipeline-infra` | `permissions` | `other`)

CLI: `mainpath agent report --subject "…" --message "…"`.

Rate limits apply. Do not retry in a loop.
