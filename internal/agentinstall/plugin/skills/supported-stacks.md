# Supported MainPath stacks

Only these values are valid for `platform_projects_import_local` and `platform_projects_create`.

## app

`flutter`, `react-native-expo`, `nextjs`, `native-ios`, `native-android`, `native-macos`, `native-windows`

## homepage

`hugo`, `astro`

## backend

`nestjs`, `fastapi`, `laravel`

## package

Only when the folder is unambiguously a package: `dart-package`, `docker-image`, `npm`, `go`, `kotlin`, `pypi`, `terraform-module`, `terraform-provider`, `vscode-plugin`, `generic-repo`

`generic-repo` is an empty Git repository with only a README. Choose it explicitly. A folder that only contains a README is not detected as a package.

## Stop

If the user's stack is not in this list (Django, Vue, Express, Symfony, Svelte, Spring, …):

- Stop immediately.
- Say clearly that the stack is not in the wizard today.
- Do not suggest a similar stack. Do not stretch the mapping.
