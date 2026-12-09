# MainPath plugin submissions

## Desktop plugins

Cursor and Grok Build use the repository's `.cursor-plugin/plugin.json`.
Claude Code can add the repository as a marketplace and install `mainpath@mainpath`
from it. Codex recognizes the repo marketplace under `.agents/plugins/`. Each
desktop plugin launches the same local `mp mcp serve` command. Install the CLI and
run `mp login` first. If the editor does not inherit the shell PATH, run
`mp agent install` to configure the absolute path for that editor.

Cursor's public Marketplace requires a submission based on a public repository.
Confirm the publication license before sharing the repository. The CLI's release
workflow and marketplace files can be reviewed and tested in a private checkout.

- [Claude Code marketplace](https://code.claude.com/docs/en/plugins/create-marketplace)
- [OpenAI repository marketplace](https://developers.openai.com/plugins/build/plugins)
- [Cursor publisher terms](https://cursor.com/marketplace-publisher-terms)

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
