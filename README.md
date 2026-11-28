# Deployagram Go Emailer Demo (Gin, gotest, Proxy)

A minimal Go HTTP service, built with the standard library, and its service tests. It is the Go port of
the Node.js Emailer demo (`deployagram-nodejs-emailer-vitest-proxy-demo`). The application is unchanged
in behaviour. The tests use the standard `testing` package, and reach the Emailer through the Deployagram
HTTP Proxy.

The application plays the part of an **Emailer**. It accepts a request to send an email and logs it. It does
not send anything.

## What it does

The application listens on port `8080` for one request:

```
POST /Emailer/email
Accept: application/json
Content-Type: application/json

{
  "email": "random@anemail.com",
  "subject": "Any subject is valid",
  "body": "Plain text body for an email"
}
```

| Situation                | Response                                           |
|--------------------------|----------------------------------------------------|
| Valid request            | `204 No Content`, `Content-Type: application/json` |
| Body is not valid JSON   | `400 Bad Request`                                  |
| Any method except `POST` | `405 Method Not Allowed`                           |
| Any other path           | `404 Not Found`                                    |

## Tech

* The HTTP server is Gin: `emailer/handler.go` is the only file that changes from the `net/http` demo.

* Go 1.25 (`go 1.25.5` in `go.mod`), standard library only for the application
* `net/http` for the server, `testing` for the tests
* Deployagram: `github.com/deployagram/deployagram-go/gotest`

## Project layout

```
emailer/                 the application
    application.go       HTTP server, start and stop
    handler.go           routing and responses for POST /Emailer/email
    email.go             the request body and its parser
cmd/emailer/main.go      starts the Emailer on port 8080
test/
    main_test.go                          TestMain: starts the Collector and Proxy once
    support_test.go                       proxy routing, and starting the Emailer for a test
    receive_email_test.go                 test for a valid request
    reject_invalid_email_request_test.go  tests for the 400 and 405 responses
```

## Git history

The commits follow the three-step rule in `DEMOS/AGENTS.md`:

1. `Add failing tests for the Emailer`: the tests, before any application code.
2. `Add the Emailer application; the tests pass`: the application, with the tests calling it directly.
3. The Deployagram commit: the tests go through the Proxy, and `go.mod` points at the local library.

## Run the application

```bash
go run ./cmd/emailer
```

## Build

```bash
GOWORK=off go build ./...
```

## Run the tests

The tests need the Docker Collector and Proxy, and a Deployagram licence. `.env` and `.deployagram` are
kept out of git. Copy them from the Node Emailer demo, which is the same app and user. Licences expire, so
check the date first.

```bash
set -a; source .env; set +a
go test ./... -v
```

`TestMain` starts the Collector and Proxy if they are not already running, and stops only what it started.
The Proxy's own output appears in the test output, prefixed with `[deployagram-proxy]`.

## Deployagram instrumentation

* `test/main_test.go` calls `gotest.Main`, once for the package.
* Each test calls `gotest.Setup(t, gotest.Config{Name: ..., ProxyConfig: ...})`. That posts the routing to the
  Proxy and marks the test's end on the Collector as `<Name>.<test name>`. A subtest's name drops the
  top-level test's name, so `TestReceiveEmail/acceptsAnEmailRequest` is marked `ReceiveEmailTest.acceptsAnEmailRequest`.
* The routing sends `ORG_ctm_01m33xaqvq0975h46w6bb18098:DontForget` to `Emailer`, through `host.docker.internal:8080`.

## Known limits

* The `deployagram-go` packages are pinned to their published versions, so this repository can be checked out alone.

## License Files

You will need to obtain a license to be able to use Deployagram. This can be done through the deployagram.com site.
