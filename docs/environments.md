# Umgebungen

Packages werden nicht als Dienst deployed.

## Lokal

Unter Windows heißen die Befehle `mainpath doctor` und `mainpath bootstrap`.

```bash
mp doctor
mp bootstrap
```

`mp run-local` startet den eingerichteten Entwicklungsablauf. Die CLI unterstützt `.mainpath/run-local.json` sowie den bisherigen Pfad `.application-platform/run-local.json`. Siehe [ap-run-local.md](./ap-run-local.md).

## CI und Release

Die Pipeline auf `main` baut, testet und veröffentlicht (GitLab Package Registry, Container Registry, S3 oder Terraform Registry — je nach Stack).

Apps und Backends pinnen die veröffentlichte Version in GitOps unter `configurations/<env>/versions.yaml`. Dynamische Feature-Umgebungen betreffen dieses Package-Repo nicht direkt.
