---
name: mainpath-projects
description: List accessible MainPath projects and read their recorded setup status.
---

Use the MainPath connection to list projects in the organization the user authorized.
Use `platform_projects_list` to resolve project names to IDs before calling
`platform_projects_status`. If multiple projects match, ask which one the user means.

Report the returned setup state. If MainPath has no recorded status, say so without
inferring that setup is complete. For another organization, ask the user to
connect that organization. Request no passwords or API keys in the chat.
