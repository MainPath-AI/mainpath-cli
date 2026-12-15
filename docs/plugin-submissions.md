# MainPath plugin submissions

## Desktop plugins

The Claude Code and Codex repository marketplaces offer `mainpath-dev@mainpath`
for the CLI-backed development workflow and `mainpath@mainpath` for hosted
project lookup. Cursor and Grok Build use the root `.cursor-plugin/plugin.json`.
The hosted plugin bundles the project lookup skill from `plugins/hosted/skills/`.

The development plugin bundles the same skills as the CLI installer. Sign in
and run `mp agent install` (Windows: `mainpath agent install`) to register the
local MCP. The installer records the absolute executable path. The local
workflow includes project creation, import, clone, local startup, logs, and
pipeline diagnosis.

Cursor's public Marketplace requires a submission based on a public repository.
Confirm the publication license before sharing the repository. The CLI's release
workflow and marketplace files can be reviewed and tested in a private checkout.

- [Claude Code marketplace](https://code.claude.com/docs/en/plugins/create-marketplace)
- [OpenAI repository marketplace](https://developers.openai.com/plugins/build/plugins)
- [Cursor publisher terms](https://cursor.com/marketplace-publisher-terms)

## MCP Registry and VS Code

The root `server.json` describes the production HTTPS connector. It ships no
local executable, OAuth secrets or customer data. Verify the MainPath-AI GitHub
namespace before publishing it with the official MCP Registry publisher.

Use the VS Code install URL while the listing is under review. It opens the
remote MCP configuration for inspection, installation and sign-in:

[Open MainPath in VS Code](https://vscode.dev/redirect?url=vscode%3Amcp%2Finstall%3F%257B%2522name%2522%253A%2522mainpath%2522%252C%2522type%2522%253A%2522http%2522%252C%2522url%2522%253A%2522https%253A%252F%252Fapi.mainpath.ai%252Fmcp%2522%257D)

Test sign-in, project listing, setup status and revocation with a review
organization before linking the registry entry from the MainPath dashboard.

- [Registry publisher guide](https://github.com/modelcontextprotocol/registry/blob/main/docs/modelcontextprotocol-io/quickstart.mdx)
- [VS Code install links](https://code.visualstudio.com/api/extension-guides/ai/mcp#create-an-mcp-installation-or-lookup-url)

## Claude directory

Use the developer portal to submit the HTTPS remote MCP endpoint. Install it
privately first and verify the consent and revocation flow with a dedicated
review organization. Use the existing MainPath icon in `assets/mainpath-icon.png`.

> List the MainPath projects you can access and check whether setup for a project
> has completed.

The connector gives read access to projects in the authorized organization.
Use the project list and setup status as the examples. Provide the public
privacy and support links, and follow the portal's instructions for reviewer
access. Copy the live listing link into the dashboard only after publication.

[Claude directory submission portal](https://claude.com/changelog/claude-directory-submission-portal)

## ChatGPT and Codex public directory

Use the same HTTPS MCP service. Build the public package with the production or
review issuer, public legal and support pages, an accessible demo recording and
the name of a project in the isolated review organization.

```sh
python3 plugins/hosted/build_openai_submission.py \
  --issuer "$MAINPATH_PUBLIC_MCP_ISSUER" \
  --support-url "$MAINPATH_PUBLIC_SUPPORT_URL" \
  --privacy-url "$MAINPATH_PUBLIC_PRIVACY_URL" \
  --terms-url "$MAINPATH_PUBLIC_TERMS_URL" \
  --review-project "$MAINPATH_REVIEW_PROJECT" \
  --demo-recording-url "$MAINPATH_REVIEW_RECORDING_URL" \
  out/mainpath-openai.zip
```

The optional `--draft` flag allows an initial upload before the demo recording is
ready. A recording and reviewer credentials are required for review.

Create the output directory first. The ZIP uses OpenAI's supported Codex
manifest layout. It declares the protected remote MCP transport and MainPath's OAuth endpoints with dynamic client registration and
`projects:read` scope. It includes a read-only skill, the icon, five positive
review cases and three negative ones. The ZIP can be generated without any
account secrets. Configure reviewer access using the submission portal.

Upload the ZIP with a verified developer identity, add the domain-verification
challenge exactly as shown in the portal, and complete the OAuth and tool scan.
Verify the single-organization boundary and token revocation with the review
organization before submitting. Use the resulting directory links for the
dashboard after publication.

[OpenAI package and submission requirements](https://developers.openai.com/plugins/deploy/submission)
