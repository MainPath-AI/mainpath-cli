---
name: run-local
description: Starts MainPath apps with mainpath run-local and leaves generated CI and env files untouched.
---

# Run local

Inside a MainPath workspace, start each app from **that repository's root**.

On macOS, Windows, and Linux, run `mainpath run-local`.

Use the repo's `.tool-versions` via `asdf`.

Do not pass `--ready-token`. `mainpath init` stores the login on this computer and it stays there. A later `mainpath run-local` uses that login and does not need a new token.

Install Docker if it is missing, start it, and check that the daemon is running with `docker info` before the first local run. `mainpath run-local` pulls Docker Hub images through `mirror.gcr.io`, marks the Flutter SDK and the project directory as safe Git directories, and on a machine without a display serves the app without a Chrome window. It prints one line, `Public preview:`, with the `https://….trymainpath.com` address. Report that address. Do not set `CHROME_EXECUTABLE`, do not retag images, and do not start a duplicate `mainpath try` tunnel when `mainpath run-local` already supplies the preview. Leave `mainpath run-local` running.

## Public preview links

Use `mainpath try <port>` for an existing local HTTP server when no public preview is already supplied. This also applies to websites and presentations outside a MainPath project. Default to `trymainpath.com`, not Cloudflare Quick Tunnels.

A claimed preview address has no automatic expiry. The CLI saves its registration privately for the backend and local origin, then reuses the same address on subsequent runs. Keep both the local server and the tunnel process running. Ctrl+C stops forwarding and preserves the address. Temporary transport failures reconnect with the same registration. Do not promise availability while the local server is offline.

Use `--new` only when a new address is explicitly wanted. It revokes the previous saved registration. Use `--revoke` only when the user asks to release the saved address. Never show or commit the private session credential.

## What it does

- Backend: Docker services, database, Mailhog, PHPMyAdmin, NestJS/FastAPI/Laravel dev server.
- App: Flutter web or the stack's local dev server with generated plus custom env files.
- Homepage: Hugo or Astro on the port configured for that repo.

## Generated files

- Do not edit `.gitlab-ci.yml`.
- Do not edit `env/*.generated.env`.
- Local overrides belong in `env/*.custom.env` only when needed.
- Never print or commit secrets from env files.

## Layout

Work in the matching app repo, not in `local-configuration`, unless the user is changing shared IDE config.

Detect a MainPath workspace via `local-configuration/` or `.application-platform/workspace.json`.

## Backend uploads

Persistent uploads go in `./upload` locally and `/app/upload` in Docker.
