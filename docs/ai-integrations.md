# MainPath in AI tools

## Full development tools

Install the [latest MainPath CLI release](../README.md#installation) and the
`mainpath-dev` marketplace plugin for Claude Code or Codex. The local MCP
uses your CLI session and account permissions.

- Find projects, inspect setup, and clone repositories.
- Create a project or import an existing local folder.
- Run apps locally using the project workspace.
- Inspect application logs and check the pipeline for a particular commit.
- Use the existing Git and pipeline workflow for deployments.

| Client | Install the development plugin |
|---|---|
| Codex | Run `codex plugin marketplace add https://github.com/MainPath-AI/mainpath-cli.git`, then `codex plugin add mainpath-dev@mainpath`. |
| Claude Code | Run `claude plugin marketplace add https://github.com/MainPath-AI/mainpath-cli.git`, then `claude plugin install mainpath-dev@mainpath --scope user`. |

Sign in and register the local MCP with the bundled configuration. Use the same
commands on macOS, Windows, and Linux. Restart the client after setup.

```bash
mainpath login
mainpath agent install
```

The installer records a stable absolute executable path, including across
Homebrew upgrades. In Codex it registers `mainpath-local` through the native
`codex mcp` command for new installations. The setup and login skill can guide
you through this step inside the agent.

### Manual local setup

If automatic registration needs attention, register the local server with
your client's native command. Keep the arguments `mcp serve`.

```bash
codex mcp add mainpath-local -- "$(command -v mainpath)" mcp serve
claude mcp add --scope user mainpath-local -- "$(command -v mainpath)" mcp serve
```

```powershell
$mainpathExe = (Get-Command mainpath -CommandType Application).Source
codex mcp add mainpath-local -- $mainpathExe mcp serve
claude mcp add --scope user mainpath-local -- $mainpathExe mcp serve
```

## Hosted project access

Connect `https://api.mainpath.ai/mcp`, sign in to MainPath, and authorize an
organization. You can list accessible projects, check their recorded setup and
see their repository pipelines without installing the MainPath CLI.

Organization administrators can grant **Create projects** and **Start
deployments** separately. Reconnect if you already authorized read access and
want to enable a write tool. In Codex you can request the additional permissions
with `codex mcp login mainpath --scopes projects:read,projects:create,deployments:start`.

- Project creation supports empty projects and the Astro, Hugo, and Next.js
  starters, subject to your MainPath plan.
- Deployment starts a waiting MainPath deployment job for the exact current
  `main` commit in a MainPath GitLab repository. Choose the dev or prod
  environment and confirm the commit before running it.

Manage or revoke access in the [MainPath connection settings](https://app.mainpath.ai/connect).

| Tool | Connect MainPath |
|---|---|
| Codex | Run `codex mcp add mainpath --url https://api.mainpath.ai/mcp` and complete the OAuth prompt. If needed, start sign-in with `codex mcp login mainpath`. |
| Claude Code | Run `claude mcp add --transport http --scope user mainpath https://api.mainpath.ai/mcp` and sign in from `/mcp`. |
| Cursor | [Add MainPath to Cursor](https://cursor.com/install-mcp?name=mainpath&config=eyJ1cmwiOiJodHRwczovL2FwaS5tYWlucGF0aC5haS9tY3AifQ%3D%3D) and complete the OAuth prompt. |
| VS Code | [Add MainPath to VS Code](https://vscode.dev/redirect?url=vscode%3Amcp%2Finstall%3F%257B%2522name%2522%253A%2522mainpath%2522%252C%2522type%2522%253A%2522http%2522%252C%2522url%2522%253A%2522https%253A%252F%252Fapi.mainpath.ai%252Fmcp%2522%257D) and complete the OAuth prompt in the editor. |
| ChatGPT and Claude | If your workspace supports custom MCP connections, add the HTTPS URL in its connector settings and sign in. |

Other clients can use the URL if they support Streamable HTTP and OAuth. An editor-independent installer is also available with `npx add-mcp https://api.mainpath.ai/mcp`.

Try “Which MainPath projects can I see?” or “What is the setup status of my
MainPath project?”

### Install from the repository marketplace

Install the hosted MCP and its project skill together.

```bash
codex plugin marketplace add https://github.com/MainPath-AI/mainpath-cli.git
codex plugin add mainpath@mainpath
```

```bash
claude plugin marketplace add https://github.com/MainPath-AI/mainpath-cli.git
claude plugin install mainpath@mainpath --scope user
```

The repository also includes a Cursor marketplace manifest and a Gemini CLI
extension for the same hosted service.

See [Plugin submissions](plugin-submissions.md) for directory packages and
review steps.
