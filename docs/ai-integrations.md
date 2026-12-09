# MainPath in AI tools

Install the MainPath CLI, put `mp` on your PATH, then run `mp login`.

| Tool | Connect the local CLI |
|---|---|
| Cursor / Grok Build | Use the MainPath plugin in this repository or run `mp agent install` to configure the local server. |
| Claude Code | Install `mainpath@mainpath` from the repository marketplace, or run `claude mcp add --scope user mainpath -- mp mcp serve`. |
| Codex | Use the MainPath repository marketplace, or run `codex mcp add mainpath -- mp mcp serve`. |
| GitHub Copilot in VS Code | Add the stdio config below to your MCP settings. |
| Gemini CLI | Install this repository as an extension. Its manifest launches the local MainPath MCP. |
| OpenCode | Use a local MCP entry with the command array `["mp", "mcp", "serve"]`. |

```json
{
  "servers": {
    "mainpath": {
      "type": "stdio",
      "command": "mp",
      "args": ["mcp", "serve"]
    }
  }
}
```

In the connected tool, ask “Which MainPath projects can I see?” The MCP uses the
permissions of the account signed in through the CLI.

Claude and ChatGPT in the browser use a hosted MainPath MCP with organization
authorization. Their directory entries link to that hosted service.

See [Plugin submissions](plugin-submissions.md) for directory packages and review steps.
