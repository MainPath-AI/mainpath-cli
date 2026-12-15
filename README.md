# MainPath CLI

Developer CLI for doppelt.digital MainPath projects. Replaces generated `dev-scripts/run-local.sh` shell scripts.

Use `mp` on macOS and Linux and `mainpath` on Windows. The examples below use
`mp`; on Windows, start the same commands with `mainpath`. In PowerShell,
`mp` is already an alias for `Move-ItemProperty`. Existing `ap` scripts still work.

See [MainPath in AI tools](docs/ai-integrations.md) for the MCP setup.

## Installation

Download the CLI from [GitHub Releases](https://github.com/MainPath-AI/mainpath-cli/releases/latest)
or install it with the MainPath installer using the GitHub release manifest.

On macOS and Linux:

```bash
curl -fsSL https://www.mainpath.ai/install.sh | AP_MANIFEST_URL=https://github.com/MainPath-AI/mainpath-cli/releases/latest/download/ap-cli-version.json sh
mp --version
```

On Windows in PowerShell:

```powershell
$previousManifest = $env:AP_MANIFEST_URL
try {
  $env:AP_MANIFEST_URL = 'https://github.com/MainPath-AI/mainpath-cli/releases/latest/download/ap-cli-version.json'
  irm https://www.mainpath.ai/install.ps1 | iex
} finally {
  $env:AP_MANIFEST_URL = $previousManifest
}
mainpath --version
```

The [MainPath downloads page](https://www.mainpath.ai/downloads/) also offers the
MainPath Toolbox. To build the CLI from this checkout:

```bash
go build -o mp ./cmd/ap
./mp --version
```

```powershell
go build -o mainpath.exe ./cmd/ap
.\mainpath.exe --version
```

## Self-update

```bash
mp cli-update check
mp cli-update update-now
```

`ap` checks for updates in the background at most once per hour. Disable with `AP_CLI_DISABLE_AUTO_UPDATE=1`.

## Commands

| Command | Description |
|---------|-------------|
| `mp app metadata-check` | Validate App Store / Play metadata (static or whitelabel, auto-detected) |
| `mp app screenshot generate` | Capture real store screenshots (`--platform ios\|android`, `--variant` for whitelabel) |
| `mp app screenshot frame-frameit` | Frame raw screenshots locally with Fastlane Frameit |
| `mp app screenshot frame-figma` | Frame into the demo-app Figma file (`--figma-file` / `--figma-project`) plus local export |
| `mp app whitelabel apply` | Copy variant assets and `app-icon.png` into the current app repo |
| `mp app whitelabel prepare` | Apply a variant into a generated CI workdir (Fastlane, icons, bundle ids) |
| `mp app whitelabel seed-icons` | Seed launcher / store icons from `app-icon.png` |
| `mp app whitelabel materialize-store-metadata` | Copy Fastlane listing files from `variants/<id>/ios|android/fastlane/` |
| `mp app whitelabel write-config` | Write native runtime config JSON (schema inferred from the output filename) |
| `mp homepage whitelabel apply` | Same asset/`app-icon.png` apply for homepage repos |
| `mp backend whitelabel apply` | Same asset/`app-icon.png` apply for backend repos |
| `mp backend check` | Validate NestJS backend layout (`package.json`, `src/main.ts`) |
| `mp remote-dev up --manage` | Serve the shared project overview and browser VS Code engine |
| `mp remote-dev up --code-server` | Start the cloud workspace primary project and authenticated tunnel |
| `mp remote-dev bootstrap` | Validate/clone the requested checkout and install plus verify the MainPath extension |
| `mp run-local` | Start the dev server for the current repository (`--env`, default `local`) |
| `mp try [port]` | Share a local HTTP server through a reusable `trymainpath.com` address. `--name` is optional |
| `mp devices list` | List iOS (macOS) and Android devices |
| `mp git pre-commit check` | Verify staged files do not modify protected paths and npm projects include package-lock.json |
| `mp git hooks install` | Install the pre-commit hook for the current repository |
| `mp git auto-commit` | Stage all changes, commit, and push the current branch |
| `mp bootstrap` | Ensure `.tool-versions` without starting the app |
| `mp doctor` | Check required developer tools |
| `mp agent install` | Copy bundled skills/rules into Cursor, Claude Code, Codex and write user MCP config with the absolute path to the CLI |
| `mp agent status` | Show whether MainPath skills and MCP are installed |
| `mp agent report` | Report a MainPath blocker to platform operators |
| `mp pipelines list\|get\|wait\|log` | Inspect CI of a MainPath repository and wait for a commit SHA |
| `mp workspace list` | List repositories from `workspace.json` |
| `mp workspace info` | Show current repo in workspace context |
| `mp login` | Sign in to MainPath (OIDC) |
| `mp logout` | Clear stored platform credentials |
| `mp whoami` | Show current user and organization |
| `mp platform` | Manage projects, orgs, servers, workspaces, computers; watch setup status |
| `mp mcp serve` | Start MCP server for Cursor and other MCP clients |
| `mp ports` | Show configured local ports |
| `mp version` | CLI version |

## Public local previews

For a local website, presentation or other HTTP server, share its existing port:

```bash
mp try 4321
# Or specify the local origin:
mp try --url http://127.0.0.1:3031
# Optional public name. Omitted names stay random.
mp try 4321 --name opencode
```

The command prints a public HTTPS address after the backend confirms the first
connection. A claimed address has no automatic expiry. The CLI saves its private
registration under the operating system's user configuration directory and reuses
it for the same backend and local origin on later runs. The credential file is
private and must not be shared or committed.

The local server and tunnel command must be running to serve requests. Ctrl+C
stops forwarding without revoking the address. Temporary connection failures
reconnect with the same registration. A second command using that registration
replaces the previous connection, which then stops instead of fighting to reconnect.

```bash
mp try 4321 --new     # Explicitly create a different address and revoke the old one
mp try 4321 --revoke  # Release the saved address and remove its local credential
```

Use `mp try` and `trymainpath.com` by default for public local previews. For a
MainPath app, prefer the `Public preview:` address already printed by
`mp run-local` and keep that process running. Do not start a duplicate tunnel.
Public previews expose the forwarded server to anyone with the link.

## Platform API and MCP

Sign in once (from a workspace root, or with explicit context):

```bash
mp login
# or outside a workspace:
mp login --backend-url https://api.mainpath.ai --org-slug my-org
```

### Projects (create from demo JSON)

```bash
mp platform projects demo-json -o project.demo.json
# edit project.demo.json …
mp platform projects create --from-json project.demo.json --watch
mp platform projects status <project-id>
mp platform projects update <project-id> --from-json project.demo.json --watch
mp platform projects clone mein-projekt
mp platform projects clone acme/mein-projekt --workspace-root ~/Documents/MainPath
mp platform projects import-android-keystore my-app \
  --frontend-configuration-id android --variant-id demo-live \
  --keystore-file ./keystore.jks --keystore-password-file ./password
mp platform projects export-email sample-app \
  --to developer@example.com --unencrypted
```

Use `--hosting-mode managed` on project create/update for deployment through
MainPath's managed infrastructure. Managed hosting uses the platform GitLab and
CI deployment jobs; it does not require a customer SSH credential.

`--minimal` on `demo-json` emits a smaller starter project. Full demo JSON includes all supported app/homepage/backend/package tech stacks.

`mp platform projects clone` clones or updates all Git repositories for a project into the local workspace (default: `~/Documents/MainPath` or `AP_WORKSPACE_ROOT`). It also installs Git pre-commit hooks and `local-configuration` symlinks unless `--skip-setup` is set. Git credentials come from the platform app credential store, `AP_GIT_TOKEN`, or `--git-token`.

`mp platform projects export-email` builds a Windows-compatible (unencrypted) ZIP and emails a download link. `--unencrypted` is required. Code archives prefer customer Clone-URLs (for example gitlab.com).

### Organizations, servers, workspaces

```bash
mp platform organizations list
mp platform organizations create --name "Acme" --watch
mp platform servers list
mp platform servers create --type managed_hetzner_server --slug app-s --name "App S" \
  --configuration-json '{"managedServerTier":"S"}' --watch
mp platform servers tunnels list
mp platform servers tunnels get <tunnel-id>
mp platform servers tunnels test <tunnel-id>
mp platform servers tunnels test <tunnel-id> --dest-host 10.0.1.20 --dest-port 22
mp platform servers tunnels create --type ssh --slug office-jump --name "Office Jump" \
  --configuration-json '{"sshKind":"jump","jumpHost":"bastion.example","jumpPort":"22","jumpUser":"jump","jumpAuthMethod":"key","jumpPrivateKey":"<private-key>"}'
mp platform workspaces create --flavor ubuntu --watch
mp platform computers list
mp platform credentials list
mp platform credentials sentry-projects <credential-id>
mp platform credentials create --type webspace --slug kunde-ftp --name "Kunde Webspace" \
  --configuration-file webspace.json
```

Homepage-only projects can deploy over FTP/SFTP. Create a `webspace` credential (not `mp platform servers create`). Configuration keys: `ftpHost`, `ftpUser`, `ftpProtocol` (`sftp` or `ftp`), `ftpPort`, `ftpRemotePath`, `ftpAuthMethod` (`password` or `key`), plus `ftpPassword` or `ftpPrivateKey`. Attach it as the project's customer hosting target.

Sentry on an app, homepage, or backend is configured on `repositories[]`:

- `sentryEnabled: true` and `sentryCredentialId` select the customer Sentry connection (sentry.io or self-hosted — not a platform-hosted Sentry).
- Omit `sentryProjectSlug` and set `sentryUseExistingProject: false` to auto-create a project via tenant IaC.
- Set `sentryUseExistingProject: true` and `sentryProjectSlug` to attach an existing Sentry project (`mp platform credentials sentry-projects` lists slugs).
- Set a custom `sentryProjectSlug` with `sentryUseExistingProject: false` to create that slug.

Destructive commands require `--yes`.

### Watch / status

After create/update/delete, setup runs asynchronously. Use `--watch` on mutating commands, or:

```bash
mp platform watch --project <id>
mp platform watch --workspace <id>
mp platform watch --organization <id>
mp platform watch --server <credential-id>
```

Polling defaults match the web UI: **every 5 seconds**, timeout **30 minutes** (`--interval`, `--timeout`). Status messages use product language only (no internal infrastructure terms).


### AI integrations

See [MainPath in AI tools](docs/ai-integrations.md) for desktop plugins and browser connectors.

Install MainPath Development for the full CLI-backed workflow:

```bash
codex plugin marketplace add MainPath-AI/mainpath-cli
codex plugin add mainpath-dev@mainpath
```

In Claude Code:

```text
/plugin install mainpath-dev --marketplace MainPath-AI/mainpath-cli
/plugin install mainpath --marketplace MainPath-AI/mainpath-cli
```

Choose `mainpath-dev` for local development and `mainpath` for hosted project
lookups. For local setup and login, see [Full development tools](docs/ai-integrations.md#full-development-tools).

### Cursor MCP

`mp agent install` writes user-level MCP config with the **absolute path** to
`mp` (macOS and Linux) or `mainpath.exe` (Windows). Sign-in, diagnostics, and CLI
updates also run this setup. Here is a macOS/Linux example:

```json
{
  "mcpServers": {
    "mainpath": {
      "command": "/absolute/path/to/mp",
      "args": ["mcp", "serve"]
    }
  }
}
```

Use an absolute executable path because GUI editors may start without your shell PATH. After install, Cursor can call tools such as `platform_projects_create`, `platform_projects_clone`, `platform_projects_demo_json`, `platform_projects_export_email`, `platform_watch`, `platform_pipelines_wait`, `platform_agent_report`, `platform_organizations_*`, `platform_servers_*`, and `platform_tunnels_*`. Run `mp login` before using MCP tools.

For application logs, run `mp logs <project>` for the latest Dev entries, or use
`mp logs <project> -e prod -q '{service_name=~".+"} |= "error"'` and pass
`--json` for structured output. `mp logs environments <project>` lists the
environments your account can read. The MCP tools
`platform_projects_logs_environments` and `platform_projects_logs_search`
use the same project access rules.

For system-admin MCP tools, use [`ap-admin`](../ap-admin) with `ap-admin mcp serve` (`admin_*` tools).

Context can also be provided via environment variables: `AP_BACKEND_URL`, `AP_ORG_SLUG`, `AP_ORG_ID`.

## Repository detection

`mp` detects the current Git repository and reads `.mainpath/run-local.json` or `.application-platform/run-local.json` (generated by Terraform).

## Examples

```bash
# Backend / homepages
mp run-local

# Flutter web (apps always need a target)
mp run-local chrome

# Use a non-local env stage (loads env/dev.*.env + env/shared.*.env)
mp run-local chrome --env dev

# Flutter desktop (when platform is enabled in the project)
mp run-local macos
mp run-local windows
mp run-local linux

# iOS Simulator
mp run-local ios-simulator ios26|iphone17pro

# Physical device
mp run-local ios-device <UDID>

# Whitelabel (only in whitelabel projects)
mp run --variation my-brand
mp app whitelabel apply --variant my-brand

# Store screenshots (run inside the iOS or Android app repo)
mp app screenshot generate --platform ios --variant berlin
mp app screenshot generate --platform android --variant berlin
mp app screenshot frame-frameit --platform ios --variant berlin
mp app screenshot frame-frameit --platform android --variant berlin
mp app screenshot frame-figma --platform ios --variant berlin
mp app screenshot frame-figma --platform android --variant berlin --figma-project PROJECT_ID

# Devices (JSON for tooling)
mp devices list --platform ios --json

# Git helpers
mp git pre-commit check
mp git auto-commit -m "fix: update feature"
```

## Development

```bash
make build
make test
make cross
```

## Remote development

Cloud workspaces run `mp remote-dev up --code-server`. The CLI owns the project
list, authorized cloning, project start/stop, code-server, extension installation,
HTTP/WebSocket routing and the outbound tunnel. Only the backend's explicit
primary project starts automatically; other assigned projects start on selection.
The overview listens on `127.0.0.1:9400`, and browser VS Code opens under
`/project/<slug>/` with the complete project checkout.

The Toolbox invokes the same engine using:

```bash
mp remote-dev up --manage --projects-file /path/to/projects.json
```

For LAN-only access add `--local-only --listen 0.0.0.0:9400`. The project manifest
contains `projects[]` with `projectId`, `projectSlug`, `projectName`, canonical
`workspaceRoot`, and optional `repositories[]` matching the clone API. It also
supplies the official `extensionVSIX` URL and `gitlabBaseUrl`. Update the file when
the desktop project list changes; the CLI reloads it every 30 seconds.

Pass agent identity via environment: `MP_BACKEND_URL`, `MP_WORKSPACE_ID` and
`MP_WORKSPACE_AGENT_TOKEN`, or `MP_COMPUTER_ID` and `MP_COMPUTER_AGENT_TOKEN`.
Keep tokens out of arguments and project manifests. The Git credential helper
fetches the current workspace user's Git credential only for the configured
GitLab host. Transient credential-service failures are retried and reported;
existing local changes are preserved, and a mismatched checkout is rejected.

Native code-server is preferred so the MainPath CLI, Docker and development tools
run in the workspace environment. The Docker fallback creates only project-tagged
containers and verifies the MainPath CLI and extension before reporting success.
`MainPath: Service starten` in VS Code and `mp run-local` in its terminal use the
same repository development command.
