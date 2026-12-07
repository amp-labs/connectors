# BambooHR metadata

`objectsMetadata.json.gz` is generated from the BambooHR OpenAPI spec checked into `scripts/openapi/bamboohr/internal/files/openapi.yaml`. That file is stored with **Git LFS**; after clone, run `git lfs pull` before regenerating.

## Locating the OpenAPI specification

BambooHR publishes API docs on [documentation.bamboohr.com](https://documentation.bamboohr.com/). Use these pages to find the spec (or a fresh download) if the direct file URL moves:

1. **[Getting Started With The API](https://documentation.bamboohr.com/docs/getting-started)** — entry point for BambooHR’s REST API and links into the rest of the docs.
2. **[Postman Collection](https://documentation.bamboohr.com/docs/postman-collection)** — describes the downloadable **OpenAPI specification** for the BambooHR API. Use the **“Download the OpenAPI Specification”** link on that page (BambooHR may update the target URL; this page is the maintained entry point).
3. **[Technical Overview](https://documentation.bamboohr.com/docs/api-details)** — API conventions, base URLs (`https://{companyDomain}.bamboohr.com/api/`), and auth context.
4. **[API Reference](https://documentation.bamboohr.com/reference)** — per-endpoint reference; many operations embed an OpenAPI 3.1 fragment for that route (useful when verifying a single path without opening the full file).

After downloading a new spec, replace `scripts/openapi/bamboohr/internal/files/openapi.yaml` (keep Git LFS in sync per repo conventions) and re-run the metadata script below.

**Direct spec URL (convenience; may change):** [public-openapi.yaml](https://openapi.bamboohr.io/main/latest/docs/openapi/public-openapi.yaml) on `openapi.bamboohr.io`.

Regenerate:

```bash
go run ./scripts/openapi/bamboohr/metadata
```

Manual object overlays live in `scripts/openapi/bamboohr/internal/files/manual-objects.json` and merge via `output.WithManualObjects` when flushing metadata.

Each object `path` is the URL segment after `https://{workspace}.bamboohr.com/api/v1` (for example OpenAPI `/api/v1/employees` → `path` `/employees`). The connector adds the `v1` prefix when building request URLs.

Read responses that wrap rows in a `data` array use `readRecordsArrayKeys` in `objects.go`; keyed-object lists (`training/category`, `training/type`) are handled in `read.go`.