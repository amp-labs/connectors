# OpenAPI

## Obtain files

Brex publishes one OpenAPI file per API. Each file can be downloaded from
`https://developer.brex.com/_bundle/openapi/<name>.json`:

- https://developer.brex.com/_bundle/openapi/budgets_api.json
- https://developer.brex.com/_bundle/openapi/expenses_api.json
- https://developer.brex.com/_bundle/openapi/fields_api.json
- https://developer.brex.com/_bundle/openapi/payments_api.json
- https://developer.brex.com/_bundle/openapi/team_api.json
- https://developer.brex.com/_bundle/openapi/transactions_api.json
- https://developer.brex.com/_bundle/openapi/travel_api.json

To understand how this was discovered:
1. Navigate to [Brex API Docs](https://developer.brex.com/) and open the reference of any API.
2. Open browser network tab.
3. Reload the page, and look through the responses for the OpenAPI file.

Save each file in this directory under the same name. The files are used as is, without modifications.

## Generate metadata

From the root of the repository run:

```bash
go run ./scripts/openapi/brex/metadata
```
