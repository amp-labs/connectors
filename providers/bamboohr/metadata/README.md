# BambooHR metadata

`objectsMetadata.json.gz` is generated from the BambooHR OpenAPI spec in `scripts/openapi/bamboohr/internal/files/openapi.yaml` ([BambooHR OpenAPI spec](https://openapi.bamboohr.io/main/latest/docs/openapi/public-openapi.yaml)). The YAML is stored with **Git LFS**. After clone, run `git lfs pull` before regenerating.

Regenerate:

```bash
go run ./scripts/openapi/bamboohr/metadata
```

Manual object overlays live in `scripts/openapi/bamboohr/internal/files/manual-objects.json` and merge via `output.WithManualObjects` when flushing metadata.

Each object `path` is the URL segment after `https://{workspace}.bamboohr.com/api/v1` (for example OpenAPI `/api/v1/employees` → `path` `/employees`). The connector adds the `v1` prefix when building request URLs.

Read responses that wrap rows in a `data` array use `readRecordsArrayKeys` in `objects.go`; keyed-object lists (`training/category`, `training/type`) are handled in `read.go`.