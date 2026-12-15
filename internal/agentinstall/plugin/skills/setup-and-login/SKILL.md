---
name: setup-and-login
description: Verifies the MainPath CLI, runs interactive login, installs agent skills, and checks whoami. Use when the user mentions MainPath setup, mp login, mainpath login, MCP not connected, not logged in, missing mp/ap CLI, or installing this plugin.
---

# Setup and login

MCP tools talk to MainPath through the local CLI. On macOS and Linux the command is `mp`. On Windows it is `mainpath`, because PowerShell already uses `mp` as an alias for Move-ItemProperty. `ap` is the same binary on every platform. Auth lives in that CLI session. Do not put API keys into `mcp.json`.

## Checklist

1. Check that the CLI is on PATH (`mainpath --version` on Windows, `mp --version` on macOS and Linux). If it is missing, use the platform instructions on https://www.mainpath.ai/downloads/ to install it, then check the version again.
2. Run `mainpath agent install` on Windows, otherwise `mp agent install`, so skills, rules, and user-level MCP are in place. The CLI writes the absolute path of the binary into Cursor/Claude/Codex MCP config.
3. If MCP tools fail with `not logged in` or `session expired`, run `mainpath login` on Windows or `mp login` elsewhere in the terminal (interactive browser OIDC). Do not invent tokens.
4. Confirm with `mainpath whoami` or `mp whoami`, or MCP `platform_whoami`.
5. Reload the editor after installing MCP. The local server can appear as `mainpath-local` in Codex or `mainpath` in other clients. If it is unavailable after reload, use the native MCP commands in [the MainPath integration guide](https://github.com/MainPath-AI/mainpath-cli/blob/main/docs/ai-integrations.md#full-development-tools).
6. Cloud agents without a local CLI binary cannot use this stdio MCP. Say so.

## After login

Continue with the user's goal: import (`import-existing-project`) or create (`create-project`).
