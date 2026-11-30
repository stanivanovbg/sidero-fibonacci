# sidero-fibonacci

An HTTP service which returns the first `n` Fibonacci numbers as JSON.

```
$ curl 'localhost:8080/fibonacci?n=10'
[0,1,1,2,3,5,8,13,21,34]
```

## Run

With Go 1.27:

```
go run ./cmd/fibonacci
```

Or as a container, with only Docker and Make installed:

```
make image TAG=local
docker run --rm -p 8080:8080 -p 9090:9090 fibonacci:local
```

| Flag            | Default | Description                                         |
|-----------------|---------|-----------------------------------------------------|
| `-addr`         | `:8080` | Address the API listens on                          |
| `-metrics-addr` | `:9090` | Address the metrics are served on, empty to disable |
| `-max-n`        | `1000`  | Largest accepted value of `n`                       |
| `-log-level`    | `info`  | `debug`, `info`, `warn` or `error`                  |

## API

### `GET /fibonacci?n=<count>`

Returns the first `n` Fibonacci numbers, starting from 0, as a JSON array. `n` must be an integer
between 0 and `-max-n`; `n=0` returns `[]`.

Anything else is answered with `400` and a JSON error:

```
$ curl 'localhost:8080/fibonacci?n=-1'
{"error":"n must not be negative"}
```

Numbers are exact at any size. From `n=80` on the largest ones exceed 2^53, so a client which reads
JSON numbers as floating point (JavaScript, for example) has to use a parser which keeps big integers.

### `GET /healthz`

Returns `200` and `{"status":"ok"}` while the service is running.

### `GET /metrics` (metrics port)

Prometheus metrics: request durations by route and status code, and the Go runtime metrics.

Every response has an `X-Request-ID` header, which is also in the log line of the request. A valid
ID sent by the client is kept.

## Test

`make` runs everything in containers with pinned tool versions, and CI calls the same targets:

```
make lint               # golangci-lint
make unit-tests         # unit tests with the race detector
make integration-tests  # unit and integration tests with the race detector
make lint-govulncheck   # known vulnerabilities in the code and its dependencies
```

Without Docker: `go test ./...`, and `go test -tags integration ./...` to include the integration
tests, which start the service and call it over HTTP.

## Design decisions

- **Arbitrary precision.** F(94) does not fit into 64 bits. Instead of limiting `n` to 94, values are
  computed with `math/big` and sent as plain JSON numbers, as in the task's example.
- **`n` is limited.** The response grows quadratically with `n` (about 100 KB at the default limit of
  1000), so the limit protects CPU, memory and response size. A value above it is a `400`.
- **Strict input.** `n` must be given exactly once and be a plain integer. Error messages never repeat
  the input.
- **Metrics on a separate port**, so the API can be exposed without them. The metric is labelled by
  the matched route, not by the path, so clients cannot create new time series.
- **Graceful shutdown.** On `SIGINT` or `SIGTERM` requests in flight get 5 seconds to finish.
- **No cache.** The largest response, `n=1000`, takes about a millisecond to produce.

## Not included

Things I would add before running this for real, depending on where it runs: rate limiting,
multi-arch and signed images with an SBOM, tracing, and automated dependency updates.
