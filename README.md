# larder-service

The HTTP service of **Larder**, a small demo product that keeps track of
what a kitchen has in stock. It serves the contract in
[larder-api](https://github.com/jimmidyson/larder-api) (`openapi.json`) and
keeps its items in memory. [larder-web](https://github.com/jimmidyson/larder-web)
is the page in front of it.

## Running it

```sh
make run            # or: go run ./cmd/larderd
curl localhost:8080/items
```

`larderd` listens on port 8080 and starts with a few sample items.

| Flag | Meaning |
|---|---|
| `-addr` | where to listen |
| `-empty` | start with an empty larder |

## The calls

| Call | Answer |
|---|---|
| `GET /items` | every item, sorted by name |
| `POST /items` | adds an item (`name`, `quantity`, `unit`, optional `expires`), answers 201 with it |
| `GET /items/{id}` | one item |
| `POST /items/{id}/consume` | takes `quantity` out of an item, answers with what is left; refuses, with 400 `/problems/invalid`, a quantity greater than what is left |
| `DELETE /items/{id}` | removes an item, answers 204 |
| `GET /healthz` | `ok` |

Errors are [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457) problem
details (`application/problem+json`). The kinds:

| `type` | Status | When |
|---|---|---|
| `/problems/invalid` | 400 | the request is not valid for the call |
| `/problems/not-found` | 404 | no item has that id |

## Checks

`make test` runs `go vet` and the tests. The tests call the service with
larder-api's own client.
