# larder-service

The HTTP service of the Larder demo product, in Go. It serves the contract
defined in the repository larder-api.

## Commands

- Everything: `make test` (go vet, go test). Must pass before you report done.
- Run it: `make run` (listens on `LARDER_ADDR`, else `:8088`).

## Layout

- `cmd/larderd/`: the binary: flags, the sample items, the HTTP server.
- `internal/store/`: the items, in memory. All rules about items live here
  (what may be stored, what a call does to an item).
- `internal/httpapi/`: the HTTP handler: decoding, status codes, problem
  documents. It holds no rule about items; it maps the store's errors.

## Rules

- The types that travel over HTTP come from
  `github.com/jimmidyson/larder-api`. Do not declare a copy of one here.
  A change to them is a change in larder-api first; this repository then
  requires the version that has it.
- Only the standard library and larder-api. Do not add a dependency.
- Every error answer is a problem document (`problem` in
  `internal/httpapi`), and every kind of problem is in the README's table.
- A new rule about items gets a test in `internal/store`, and a test in
  `internal/httpapi` through larder-api's client for what a caller sees.
- The README describes how the service behaves: change it with the behaviour.
