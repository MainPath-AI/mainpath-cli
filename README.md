# MainPath CLI (`mp`)

Developer CLI for doppelt.digital MainPath projects. Replaces generated `dev-scripts/run-local.sh` shell scripts.

The command is `mp`. `ap` remains available and runs the same CLI.

See [MainPath in AI tools](docs/ai-integrations.md) for the MCP setup.

## Installation

Download the latest binary for your platform from the [MainPath homepage](https://www.mainpath.ai/downloads/) or install from source:

```bash
go install github.com/MainPath-AI/mainpath-cli/cmd/ap@latest
cp "$(go env GOPATH)/bin/ap" "$(go env GOPATH)/bin/mp"
```

Or build locally:

```bash
make install
```

## Self-update

```bash
ap cli-update check
ap cli-update update-now
```

`ap` checks for updates in the background at most once per hour. Disable with `AP_CLI_DISABLE_AUTO_UPDATE=1`.

## Commands

| Command | Description |
|---------|-------------|
| `ap app metadata-check` | Validate App Store / Play metadata (static or whitelabel, auto-detected) |
| `ap app screenshot generate` | Capture real store screenshots (`--platform ios\|android`, `--variant` for whitelabel) |
| `ap app screenshot frame-frameit` | Frame raw screenshots locally with Fastlane Frameit |
| `ap app screenshot frame-figma` | Frame into the demo-app Figma file (`--figma-file` / `--figma-project`) plus local export |
| `ap app whitelabel apply` | Copy variant assets and `app-icon.png` into the current app repo |
| `ap app whitelabel prepare` | Apply a variant into a generated CI workdir (Fastlane, icons, bundle ids) |
| `ap app whitelabel seed-icons` | Seed launcher / store icons from `app-icon.png` |
| `ap app whitelabel materialize-store-metadata` | Copy Fastlane listing files from `variants/<id>/ios|android/fastlane/` |
| `ap app whitelabel write-config` | Write native runtime config JSON (schema inferred from the output filename) |
| `ap homepage whitelabel apply` | Same asset/`app-icon.png` apply for homepage repos |
| `ap backend whitelabel apply` | Same asset/`app-icon.png` apply for backend repos |
| `ap backend check` | Validate NestJS backend layout (`package.json`, `src/main.ts`) |
| `mp remote-dev up --manage` | Serve the shared project overview and browser VS Code engine |
| `mp remote-dev up --code-server` | Start the cloud workspace primary project and authenticated tunnel |
| `mp remote-dev bootstrap` | Validate/clone the requested checkout and install plus verify the MainPath extension |
| `ap run-local` | Start the dev server for the current repository (`--env`, default `local`) |
| `mp try [port]` | Share a local HTTP server through a reusable `trymainpath.com` address. `--name` is optional |
| `ap devices list` | List iOS (macOS) and Android devices |
| `ap git pre-commit check` | Verify staged files do not modify protected paths and npm projects include package-lock.json |
| `ap git hooks install` | Install the pre-commit hook for the current repository |
| `ap git auto-commit` | Stage all changes, commit, and push the current branch |
| `ap bootstrap` | Ensure `.tool-versions` without starting the app |
| `ap doctor` | Check required developer tools |
| `ap agent install` | Copy bundled skills/rules into Cursor, Claude Code, Codex and write user MCP config with an absolute `mp` path |
| `ap agent status` | Show whether MainPath skills and MCP are installed |
| `ap agent report` | Report a MainPath blocker to platform operators |
| `ap pipelines list\|get\|wait\|log` | Inspect CI of a MainPath repository and wait for a commit SHA |
| `ap workspace list` | List repositories from `workspace.json` |
| `ap workspace info` | Show current repo in workspace context |
| `ap login` | Sign in to MainPath (OIDC) |
| `ap logout` | Clear stored platform credentials |
| `ap whoami` | Show current user and organization |
| `ap platform` | Manage projects, orgs, servers, workspaces, computers; watch setup status |
| `ap mcp serve` | Start MCP server for Cursor and other MCP clients |
| `ap ports` | Show configured local ports |
| `ap version` | CLI version |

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
ap login
# or outside a workspace:
ap login --backend-url https://api.mainpath.ai --org-slug my-org
```

### Projects (create from demo JSON)

```bash
ap platform projects demo-json -o project.demo.json
# edit project.demo.json …
ap platform projects create --from-json project.demo.json --watch
ap platform projects status <project-id>
ap platform projects update <project-id> --from-json project.demo.json --watch
ap platform projects clone mein-projekt
ap platform projects clone acme/mein-projekt --workspace-root ~/Documents/MainPath
ap platform projects import-android-keystore my-app \
  --frontend-configuration-id android --variant-id demo-live \
  --keystore-file ./keystore.jks --keystore-password-file ./password
ap platform projects export-email sample-app \
  --to developer@example.com --unencrypted
```

Use `--hosting-mode managed` on project create/update for deployment through
MainPath's managed infrastructure. Managed hosting uses the platform GitLab and
CI deployment jobs; it does not require a customer SSH credential.

`--minimal` on `demo-json` emits a smaller starter project. Full demo JSON includes all supported app/homepage/backend/package tech stacks.

`ap platform projects clone` clones or updates all Git repositories for a project into the local workspace (default: `~/Documents/MainPath` or `AP_WORKSPACE_ROOT`). It also installs Git pre-commit hooks and `local-configuration` symlinks unless `--skip-setup` is set. Git credentials come from the platform app credential store, `AP_GIT_TOKEN`, or `--git-token`.

`ap platform projects export-email` builds a Windows-compatible (unencrypted) ZIP and emails a download link. `--unencrypted` is required. Code archives prefer customer Clone-URLs (for example gitlab.com).

### Organizations, servers, workspaces

```bash
ap platform organizations list
ap platform organizations create --name "Acme" --watch
ap platform servers list
ap platform servers create --type managed_hetzner_server --slug app-s --name "App S" \
  --configuration-json '{"managedServerTier":"S"}' --watch
ap platform servers tunnels list
ap platform servers tunnels get <tunnel-id>
ap platform servers tunnels test <tunnel-id>
ap platform servers tunnels test <tunnel-id> --dest-host 10.0.1.20 --dest-port 22
ap platform servers tunnels create --type ssh --slug office-jump --name "Office Jump" \
  --configuration-json '{"sshKind":"jump","jumpHost":"bastion.example","jumpPort":"22","jumpUser":"jump","jumpAuthMethod":"key","jumpPrivateKey":"<private-key>"}'
ap platform workspaces create --flavor ubuntu --watch
ap platform computers list
ap platform credentials list
ap platform credentials sentry-projects <credential-id>
ap platform credentials create --type webspace --slug kunde-ftp --name "Kunde Webspace" \
  --configuration-file webspace.json
```

Homepage-only projects can deploy over FTP/SFTP. Create a `webspace` credential (not `ap platform servers create`). Configuration keys: `ftpHost`, `ftpUser`, `ftpProtocol` (`sftp` or `ftp`), `ftpPort`, `ftpRemotePath`, `ftpAuthMethod` (`password` or `key`), plus `ftpPassword` or `ftpPrivateKey`. Attach it as the project's customer hosting target.

Sentry on an app, homepage, or backend is configured on `repositories[]`:

- `sentryEnabled: true` and `sentryCredentialId` select the customer Sentry connection (sentry.io or self-hosted — not a platform-hosted Sentry).
- Omit `sentryProjectSlug` and set `sentryUseExistingProject: false` to auto-create a project via tenant IaC.
- Set `sentryUseExistingProject: true` and `sentryProjectSlug` to attach an existing Sentry project (`ap platform credentials sentry-projects` lists slugs).
- Set a custom `sentryProjectSlug` with `sentryUseExistingProject: false` to create that slug.

Destructive commands require `--yes`.

### Watch / status

After create/update/delete, setup runs asynchronously. Use `--watch` on mutating commands, or:

```bash
ap platform watch --project <id>
ap platform watch --workspace <id>
ap platform watch --organization <id>
ap platform watch --server <credential-id>
```

Polling defaults match the web UI: **every 5 seconds**, timeout **30 minutes** (`--interval`, `--timeout`). Status messages use product language only (no internal infrastructure terms).


### AI integrations

See [MainPath in AI tools](docs/ai-integrations.md) for desktop plugins and browser connectors.

### Cursor MCP

`mp agent install` (also run by `mp login`, `mp doctor`, and `mp cli-update update-now`) writes user-level MCP config with the **absolute path** to `mp`:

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

Do not use a bare `mp` or `ap` without a path — GUI editors often have no PATH. After install, Cursor can call tools such as `platform_projects_create`, `platform_projects_clone`, `platform_projects_demo_json`, `platform_projects_export_email`, `platform_watch`, `platform_pipelines_wait`, `platform_agent_report`, `platform_organizations_*`, `platform_servers_*`, and `platform_tunnels_*`. Run `mp login` before using MCP tools.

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
ap run-local

# Flutter web (apps always need a target)
ap run-local chrome

# Use a non-local env stage (loads env/dev.*.env + env/shared.*.env)
ap run-local chrome --env dev

# Flutter desktop (when platform is enabled in the project)
ap run-local macos
ap run-local windows
ap run-local linux

# iOS Simulator
ap run-local ios-simulator ios26|iphone17pro

# Physical device
ap run-local ios-device <UDID>

# Whitelabel (only in whitelabel projects)
ap run --variation my-brand
ap app whitelabel apply --variant my-brand

# Store screenshots (run inside the iOS or Android app repo)
ap app screenshot generate --platform ios --variant berlin
ap app screenshot generate --platform android --variant berlin
ap app screenshot frame-frameit --platform ios --variant berlin
ap app screenshot frame-frameit --platform android --variant berlin
ap app screenshot frame-figma --platform ios --variant berlin
ap app screenshot frame-figma --platform android --variant berlin --figma-project PROJECT_ID

# Devices (JSON for tooling)
ap devices list --platform ios --json

# Git helpers
ap git pre-commit check
ap git auto-commit -m "fix: update feature"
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
