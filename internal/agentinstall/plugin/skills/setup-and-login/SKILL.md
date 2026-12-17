---
name: setup-and-login
description: Verifies the MainPath CLI, runs interactive login, installs agent skills, and checks whoami. Use when the user mentions MainPath setup, mp login, mainpath login, MCP not connected, not logged in, missing mp/ap CLI, or installing this plugin.
---

# Setup and login

MCP tools talk to MainPath through the local CLI. Use `mainpath` on macOS, Windows, and Linux. The CLI session holds credentials. Do not put API keys into `mcp.json`.

## Checklist

1. Check that the CLI is on PATH (`mainpath --version`). If it is missing, use the platform instructions on https://github.com/MainPath-AI/mainpath-cli#installation to install it, then check the version again.
2. Run `mainpath agent install` to install skills, rules, and the user-level MCP configuration. The CLI writes the absolute path of the binary into Cursor/Claude/Codex MCP config.
3. If MCP tools fail with `not logged in` or `session expired`, run `mainpath login` in the terminal (interactive browser OIDC). Do not invent tokens.
4. Confirm with `mainpath whoami` or MCP `platform_whoami`.
5. Reload the editor after installing MCP. The local server can appear as `mainpath-local` in Codex or `mainpath` in other clients. If it is unavailable after reload, use the native MCP commands in [the MainPath integration guide](https://github.com/MainPath-AI/mainpath-cli/blob/main/docs/ai-integrations.md#full-development-tools).
6. Cloud agents without a local CLI binary cannot use this stdio MCP. Say so.

## After login

Continue with the user's goal: import (`import-existing-project`) or create (`create-project`).
