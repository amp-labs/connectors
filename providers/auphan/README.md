# Auphan connector

Reads Auphan POS reports (sales, payments, tax, labor, and more) and the store list. **It is read-only on purpose.** The Auphan
API has write endpoints, but tokens are often live production tokens (`"write_mode": "live"`), so
Write is not implemented and `Support.Write` is false.

API reference: https://api1.auphansoftware.com/resources/

## Auth and base URLs

- API key in the `X-Auphan-Api-Token` header.
| Provider        | Constructor           | Base URL                                                |
|-----------------|-----------------------|---------------------------------------------------------|
| `auphan`        | `NewConnector`        | `https://{workspace}.gw1.auphansoftware.com/api/v1.php`  |
| `auphanSandbox` | `NewSandboxConnector` | `https://api1.auphansoftware.com/{demoName}/api/v1.php`  |

- In both, the workspace is the store ID.
- The sandbox is a demo install Auphan provisions per partner, with its own seeded store and token.
  The `demoName` metadata picks the install.
- Every call is a `POST {base}/{domain}/{action}` with the body `{"store_id": <int>, "params": {...}}`.
- One connection reads one store. A franchise HQ token can read many stores by changing
  `store_id`, which this connector does not do yet.

## Supported objects

| Object | Endpoint | Pagination |
|---|---|---|
| `stores` | `settings/stores.list` | `data.pagination.page` / `total_pages`, `PageSize` up to 200 (the default) |
| 31 report objects (below) | `reports/execute` | none: one call returns the whole date range |

Every report Auphan lists in `reports/types.list` is an object, named by its report type:

| Date handling | Reports |
|---|---|
| `selection` + date range | `invoices`, `modifiers`, `payments`, `sales`, `tax` (`close_date`) · `purchases` (`purchase_date`) · `screen_stats` (`start_time`) · `waitlist` (`reservation_dt`) · `worked_hours` (`sales_date`) |
| Date range, no `selection` | `adjustments`, `attendance`, `bank_drop`, `costs`, `counts`, `customer_tabs`, `customers`, `employees`, `invoice_logs`, `message_actions`, `payment_txns`, `petty_cash`, `price_change`, `production`, `receiving`, `sales_printer_stats`, `shifts`, `stock_usage`, `transfers` |
| Date-only range (`YYYY-MM-DD`) | `salerules` |
| No date range (a snapshot) | `gfs_sku`, `usergroups` |

All 31 were read live for one day and their metadata loads. Left out, because they fail live:

- `loyalty_trans` needs a loyalty program id (`tgl_id`).
- `giftcards` fails with `EXECUTION_FAILED`.
- `inventory`, `Inventory_Categories` and `inventory_modifier` fail with `INTERNAL_ERROR`, likely
  because the inventory module is off for the store.

Each report's settings live in `objectCategoryReport` in `support.go`. To add a report, check `reports/types.get`:

- whether it has a `selection` filter (reports without one reject it with `UNKNOWN_FILTER`);
- which filters are required without a default (`attendance` needs `status`, sent as Auphan's default `[4]`);
- whether `date_from` is a `datetime`, a `date`, or absent.

### Report reads

- `ObjectName` is the report `type`. `Fields` become `columns`, sorted only so the same fields give
  the same request body. Auphan returns columns in the report's own order whatever order is sent.
  Auphan requires at least one column. Some reports fail on some columns (`shifts` returns
  `INTERNAL_ERROR` for its first columns but not for others).
- **Dates:** `Since` is sent as `date_from` and `Until` as `date_to`. Auphan reads a missing
  `date_from` as the start of today (checked live), so without `Since` the read starts at 2000-01-01
  to get the whole history. A missing `date_to` is left to Auphan, which reads through today. Every
  read goes in 30 day windows (below), so a range of 30 days or less is one call:

  | Read with | First call sends | Auphan returns, over all calls |
  |---|---|---|
  | `Since` and `Until` | `date_from` = `Since` | that range |
  | `Since` only | `date_from` = `Since` | `Since` through the end of today |
  | `Until` only | `date_from` = 2000-01-01 | 2000-01-01 through `Until` |
  | neither | `date_from` = 2000-01-01 | everything through the end of today |

- **Reads go in 30 day windows:** Auphan stops a report that needs more than 128 MB of memory with
  `VALIDATION_ERROR` ("This report needs more memory than the server allows"). A production store's
  whole `sales` history in one call hit that (20,469 source rows, 112 MB). So a read walks its range
  one window per page, like the BigQuery connector's backfill: each call covers 30 days from the
  start of the read on the store's clock, and `NextPage` is where the next window starts. The last
  window stops at `Until`, or sends no `date_to` when there is no `Until`. `salerules` sends dates
  without a time, so its windows start at midnight of `Since`'s day: windows that met partway
  through a day would send that day in two calls. An empty window does not end the read. This also
  keeps a scheduled read that fell behind (a long `Since`) under the limit. From 2000-01-01 to today
  that is about 330 calls. An install's sample read (one record, no `Since`)
  only makes the first call, for January 2000.
- A `NextPage` that is not a window start inside the read's range is rejected with
  `common.ErrNextPageInvalid`. An `Until` before the read's start (before `Since`, or before
  2000-01-01 without `Since`) is rejected with `common.ErrSinceUntilChronOrder`.
- **Timezone:** times are converted to the `timezone` metadata (an IANA name like
  `America/Los_Angeles`) before sending. It defaults to UTC, so it should be set to the store's zone:
  it decides which store day an incremental read covers.
- Dates go out as `YYYY-MM-DD HH:MM:SS`.
- Values come back as strings (`"1411.96"`, `"36"`, `"Nov 05, 2026"`). They are returned as received
  and never converted to float, because this is accounting data.
- Reports have no paging of their own. A top-level `result_limit` or `page` is ignored, and
  `filters.result_limit` is rejected with `UNKNOWN_FILTER` (checked live). One call returns its whole
  range, so the connector's only paging is the 30 day windows above. `PageSize` is not used for reports.

### Paired rows in the summary layout

In `layout: "summary"` each group arrives as two rows. The dimension row has every measure null,
and the measure row that follows has every dimension null:

```json
["Nov 05, 2026", "MC", "", null, null, null],
[null, null, null, "1411.96", "180.76", "36"]
```

Each pair becomes one record. `Raw` is the table as Auphan sent it, cut down to that record's
rows: `{"columns": [...], "rows": [[...], [...]]}`. `Fields` merges those rows into one object
keyed by column `id` (`{"payment_type": "MC", "payment": "1411.96", ...}`). A row that already
has both kinds of values is a record on its own.

Report records are totals, so they have no ID. `stores` records use `store_id`.

### Metadata

- Report objects: built from `reports/types.get`. Each column `id` becomes the field name, `label`
  the display name, and `kind` (dimension or measure) the provider type.
- `stores`: sampled from the first `stores.list` record.

## Errors

Auphan may return failures with HTTP 200 and `{"success": false, "error": {"code", "message"}}`.
Every response is checked for this.

| Code | Error |
|---|---|
| `MISSING_TOKEN`, `INVALID_TOKEN` | `common.ErrAccessToken` |
| `USER_DISABLED`, `STORE_ACCESS_DENIED`, `MODULE_ACCESS_DENIED`, `ACCESS_DENIED`, `GROUP_NOT_ASSIGNABLE` | `common.ErrForbidden` |
| `INVALID_PARAM`, `VALIDATION_ERROR`, `INVALID_REQUEST`, `UNKNOWN_FILTER` | `common.ErrBadRequest` |
| `NOT_FOUND` | `common.ErrBadRequest` + `common.ErrNotFound` |
| any other code | `common.ErrRequestFailed` |

Non-2xx statuses go through the standard status mapping, so 429 becomes `common.ErrLimitExceeded`.

The docs list `401 INVALID_TOKEN`, but live, the gateway rejects an unknown token on its own with a
plain-text `Forbidden` and HTTP 403. A non-JSON 403 is therefore mapped to `common.ErrAccessToken`,
so a revoked token shows up as bad credentials. JSON 403s from the store, like
`MODULE_ACCESS_DENIED`, stay `common.ErrForbidden`.

## Live tests

`test/auphan/read` reads `payments` for 2026-11-05 and checks the result against known totals.
`test/auphan/metadata` lists metadata for every object. Both read `./auphan-creds.json`:

```json
{"provider": "auphan", "apiKey": "<token>", "metadata": {"workspace": "<store id>"}}
```

They only call read endpoints.

## Open questions

- **Timezone.** Auphan returns `null` for the store timezone, so the `timezone` input defaults to
  UTC and is asked for at installation. Someone needs to confirm with Auphan which zone
  `close_date` uses.
- **Presets.** Presets are not used. System presets have negative IDs, and `presets.get` rejects
  them.
