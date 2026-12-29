# MainPath CLI

Developer CLI for doppelt.digital MainPath projects. Replaces generated `dev-scripts/run-local.sh` shell scripts.

Use `mainpath` on macOS, Windows, and Linux. Existing `mp` shortcuts on macOS
and Linux and the legacy `ap` command remain supported.

See [MainPath in AI tools](docs/ai-integrations.md) for the MCP setup.

## Installation

### macOS with Homebrew

```bash
brew tap --custom-remote mainpath-ai/tap https://github.com/MainPath-AI/mainpath-cli.git
brew trust --formula mainpath-ai/tap/mainpath
brew install mainpath
mainpath --version
```

If you installed MainPath from the previous tap, run the `brew tap` and
`brew trust` commands above once. Then run `brew update` and
`brew upgrade mainpath`. Homebrew keeps the installed CLI and uses this
repository for future updates.

### Windows with PowerShell

```powershell
irm https://www.mainpath.ai/install.ps1 | iex
mainpath --version
```

### macOS and Linux without Homebrew

```bash
curl -fsSL https://www.mainpath.ai/install.sh | sh
mainpath --version
```

The scripts select the latest stable MainPath release and configure the local
agent setup using the bundled plugin. For Homebrew, run `mainpath agent install`
when you want to configure your local coding agents. Sign in with `mainpath login`.
Download binaries directly from [GitHub Releases](https://github.com/MainPath-AI/mainpath-cli/releases/latest).

Build from source with `go build -o mainpath ./cmd/ap` on macOS and Linux or
`go build -o mainpath.exe ./cmd/ap` on Windows.

## Self-update

For installations made with the standalone installer:

```bash
mainpath cli-update check
mainpath cli-update update-now
```

The CLI checks for updates in the background at most once per hour. Set
`AP_CLI_DISABLE_AUTO_UPDATE=1` to disable these checks.

## Commands

| Command | Description |
|---------|-------------|
| `mainpath app metadata-check` | Validate App Store / Play metadata (static or whitelabel, auto-detected) |
| `mainpath app screenshot generate` | Capture real store screenshots (`--platform ios\|android`, `--variant` for whitelabel) |
| `mainpath app screenshot frame-frameit` | Frame raw screenshots locally with Fastlane Frameit |
| `mainpath app screenshot frame-figma` | Frame into the demo-app Figma file (`--figma-file` / `--figma-project`) plus local export |
| `mainpath app whitelabel apply` | Copy variant assets and `app-icon.png` into the current app repo |
| `mainpath app whitelabel prepare` | Apply a variant into a generated CI workdir (Fastlane, icons, bundle ids) |
| `mainpath app whitelabel seed-icons` | Seed launcher / store icons from `app-icon.png` |
| `mainpath app whitelabel materialize-store-metadata` | Copy Fastlane listing files from `variants/<id>/ios|android/fastlane/` |
| `mainpath app whitelabel write-config` | Write native runtime config JSON (schema inferred from the output filename) |
| `mainpath homepage whitelabel apply` | Same asset/`app-icon.png` apply for homepage repos |
| `mainpath backend whitelabel apply` | Same asset/`app-icon.png` apply for backend repos |
| `mainpath backend check` | Validate NestJS backend layout (`package.json`, `src/main.ts`) |
| `mainpath remote-dev up --manage` | Serve the shared project overview and browser VS Code engine |
| `mainpath remote-dev up --code-server` | Start the cloud workspace primary project and authenticated tunnel |
| `mainpath remote-dev bootstrap` | Validate/clone the requested checkout and install plus verify the MainPath extension |
| `mainpath run-local` | Start the dev server for the current repository (`--env`, default `local`) |
| `mainpath try [port]` | Share a local HTTP server through a reusable `trymainpath.com` address. `--name` is optional |
| `mainpath devices list` | List iOS (macOS) and Android devices |
| `mainpath git pre-commit check` | Verify staged files do not modify protected paths and npm projects include package-lock.json |
| `mainpath git hooks install` | Install the pre-commit hook for the current repository |
| `mainpath git auto-commit` | Stage all changes, commit, and push the current branch |
| `mainpath bootstrap` | Ensure `.tool-versions` without starting the app |
| `mainpath doctor` | Check required developer tools |
| `mainpath agent install` | Copy bundled skills/rules into Cursor, Claude Code, Codex and write user MCP config with the absolute path to the CLI |
| `mainpath agent status` | Show whether MainPath skills and MCP are installed |
| `mainpath agent report` | Report a MainPath blocker to platform operators |
| `mainpath pipelines list\|get\|wait\|log` | Inspect CI of a MainPath repository and wait for a commit SHA |
| `mainpath workspace list` | List repositories from `workspace.json` |
| `mainpath workspace info` | Show current repo in workspace context |
| `mainpath login` | Sign in to MainPath (OIDC) |
| `mainpath logout` | Clear stored platform credentials |
| `mainpath whoami` | Show current user and organization |
| `mainpath platform` | Manage projects, orgs, servers, workspaces, computers; watch setup status |
| `mainpath mcp serve` | Start MCP server for Cursor and other MCP clients |
| `mainpath ports` | Show configured local ports |
| `mainpath version` | CLI version |

## Public local previews

For a local website, presentation or other HTTP server, share its existing port:

```bash
mainpath try 4321
# Or specify the local origin:
mainpath try --url http://127.0.0.1:3031
# Optional public name. Omitted names stay random.
mainpath try 4321 --name opencode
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
mainpath try 4321 --new     # Explicitly create a different address and revoke the old one
mainpath try 4321 --revoke  # Release the saved address and remove its local credential
```

Use `mainpath try` and `trymainpath.com` by default for public local previews. For a
MainPath app, prefer the `Public preview:` address already printed by
`mainpath run-local` and keep that process running. Do not start a duplicate tunnel.
Public previews expose the forwarded server to anyone with the link.

## Local feedback profiles

Use an instance running a Feedback Tool release that supports profile editing.
These commands use local Docker access and work independently of `mainpath login`.

```bash
mainpath feedback users get reviewer@example.com --instance website-a
mainpath feedback users update reviewer@example.com --instance website-a --name "Reviewer"
mainpath feedback users update reviewer@example.com --instance website-a --avatar photo.jpg --crop 0,0,600,600
mainpath feedback users update reviewer@example.com --instance website-a --remove-avatar
```

Avatar files may be JPEG, PNG or WebP up to 2 MiB. A rectangular image needs a
square crop in source pixels in `left,top,width,height` order. Add
`--project <id>` to limit account lookup to reviewers granted access to that project.

To let an MCP client read and update reviewer profiles within a selected project,
explicitly enable the two profile tools on that local connection.

```bash
mainpath mcp serve --feedback-only --feedback-instance website-a --feedback-project <id> --feedback-user-admin
```

`feedback_user_get` reads a profile by email. `feedback_user_update` accepts a
display name, an avatar encoded as raw Base64 with an optional crop, or an avatar
removal request. Without the profile flag, only the usual feedback tools are exposed
in `--feedback-only` mode.

## Platform API and MCP

Sign in once (from a workspace root, or with explicit context):

```bash
mainpath login
# or outside a workspace:
mainpath login --backend-url https://api.mainpath.ai --org-slug my-org
```

### Projects (create from demo JSON)

```bash
mainpath platform projects demo-json -o project.demo.json
# edit project.demo.json …
mainpath platform projects create --from-json project.demo.json --watch
mainpath platform projects status <project-id>
mainpath platform projects update <project-id> --from-json project.demo.json --watch
mainpath platform projects clone mein-projekt
mainpath platform projects clone acme/mein-projekt --workspace-root ~/Documents/MainPath
mainpath platform projects import-android-keystore my-app \
  --frontend-configuration-id android --variant-id demo-live \
  --keystore-file ./keystore.jks --keystore-password-file ./password
mainpath platform projects export-email sample-app \
  --to developer@example.com --unencrypted
```

Use `--hosting-mode managed` on project create/update for deployment through
MainPath's managed infrastructure. Managed hosting uses the platform GitLab and
CI deployment jobs; it does not require a customer SSH credential.

`--minimal` on `demo-json` emits a smaller starter project. Full demo JSON includes all supported app/homepage/backend/package tech stacks.

`mainpath platform projects clone` clones or updates all Git repositories for a project into the local workspace (default: `~/Documents/MainPath` or `AP_WORKSPACE_ROOT`). It also installs Git pre-commit hooks and `local-configuration` symlinks unless `--skip-setup` is set. Git credentials come from the platform app credential store, `AP_GIT_TOKEN`, or `--git-token`.

`mainpath platform projects export-email` builds a Windows-compatible (unencrypted) ZIP and emails a download link. `--unencrypted` is required. Code archives prefer customer Clone-URLs (for example gitlab.com).

### Organizations, servers, workspaces

```bash
mainpath platform organizations list
mainpath platform organizations create --name "Acme" --watch
mainpath platform servers list
mainpath platform servers create --type managed_hetzner_server --slug app-s --name "App S" \
  --configuration-json '{"managedServerTier":"S"}' --watch
mainpath platform servers tunnels list
mainpath platform servers tunnels get <tunnel-id>
mainpath platform servers tunnels test <tunnel-id>
mainpath platform servers tunnels test <tunnel-id> --dest-host 10.0.1.20 --dest-port 22
mainpath platform servers tunnels create --type ssh --slug office-jump --name "Office Jump" \
  --configuration-json '{"sshKind":"jump","jumpHost":"bastion.example","jumpPort":"22","jumpUser":"jump","jumpAuthMethod":"key","jumpPrivateKey":"<private-key>"}'
mainpath platform workspaces create --flavor ubuntu --watch
mainpath platform computers list
mainpath platform credentials list
mainpath platform credentials sentry-projects <credential-id>
mainpath platform credentials create --type webspace --slug kunde-ftp --name "Kunde Webspace" \
  --configuration-file webspace.json
```

Homepage-only projects can deploy over FTP/SFTP. Create a `webspace` credential (not `mainpath platform servers create`). Configuration keys: `ftpHost`, `ftpUser`, `ftpProtocol` (`sftp` or `ftp`), `ftpPort`, `ftpRemotePath`, `ftpAuthMethod` (`password` or `key`), plus `ftpPassword` or `ftpPrivateKey`. Attach it as the project's customer hosting target.

Sentry on an app, homepage, or backend is configured on `repositories[]`:

- `sentryEnabled: true` and `sentryCredentialId` select the customer Sentry connection (sentry.io or self-hosted — not a platform-hosted Sentry).
- Omit `sentryProjectSlug` and set `sentryUseExistingProject: false` to auto-create a project via tenant IaC.
- Set `sentryUseExistingProject: true` and `sentryProjectSlug` to attach an existing Sentry project (`mainpath platform credentials sentry-projects` lists slugs).
- Set a custom `sentryProjectSlug` with `sentryUseExistingProject: false` to create that slug.

Destructive commands require `--yes`.

### Watch / status

After create/update/delete, setup runs asynchronously. Use `--watch` on mutating commands, or:

```bash
mainpath platform watch --project <id>
mainpath platform watch --workspace <id>
mainpath platform watch --organization <id>
mainpath platform watch --server <credential-id>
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

`mainpath agent install` writes user-level MCP config with the **absolute path** to
`mainpath` on every platform. Sign-in, diagnostics, and CLI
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

Use an stable absolute executable path because GUI editors may start without your shell PATH. After install, Cursor can call tools such as `platform_projects_create`, `platform_projects_clone`, `platform_projects_demo_json`, `platform_projects_export_email`, `platform_watch`, `platform_pipelines_wait`, `platform_agent_report`, `platform_organizations_*`, `platform_servers_*`, and `platform_tunnels_*`. Run `mainpath login` before using MCP tools.

For application logs, run `mainpath logs <project>` for the latest Dev entries, or use
`mainpath logs <project> -e prod -q '{service_name=~".+"} |= "error"'` and pass
`--json` for structured output. `mainpath logs environments <project>` lists the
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
mainpath run-local

# Flutter web (apps always need a target)
mainpath run-local chrome

# Use a non-local env stage (loads env/dev.*.env + env/shared.*.env)
mainpath run-local chrome --env dev

# Flutter desktop (when platform is enabled in the project)
mainpath run-local macos
mainpath run-local windows
mainpath run-local linux

# iOS Simulator
mainpath run-local ios-simulator ios26|iphone17pro

# Physical device
mainpath run-local ios-device <UDID>

# Whitelabel (only in whitelabel projects)
mainpath run --variation my-brand
mainpath app whitelabel apply --variant my-brand

# Store screenshots (run inside the iOS or Android app repo)
mainpath app screenshot generate --platform ios --variant berlin
mainpath app screenshot generate --platform android --variant berlin
mainpath app screenshot frame-frameit --platform ios --variant berlin
mainpath app screenshot frame-frameit --platform android --variant berlin
mainpath app screenshot frame-figma --platform ios --variant berlin
mainpath app screenshot frame-figma --platform android --variant berlin --figma-project PROJECT_ID

# Devices (JSON for tooling)
mainpath devices list --platform ios --json

# Git helpers
mainpath git pre-commit check
mainpath git auto-commit -m "fix: update feature"
```

## Development

```bash
make build
make test
make cross
```

## Remote development

Cloud workspaces run `mainpath remote-dev up --code-server`. The CLI owns the project
list, authorized cloning, project start/stop, code-server, extension installation,
HTTP/WebSocket routing and the outbound tunnel. Only the backend's explicit
primary project starts automatically; other assigned projects start on selection.
The overview listens on `127.0.0.1:9400`, and browser VS Code opens under
`/project/<slug>/` with the complete project checkout.

The Toolbox invokes the same engine using:

```bash
mainpath remote-dev up --manage --projects-file /path/to/projects.json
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
`MainPath: Service starten` in VS Code and `mainpath run-local` in its terminal use the
same repository development command.
