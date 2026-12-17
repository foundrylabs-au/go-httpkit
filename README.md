# go-httpkit

Small, dependency-free Go utilities for building HTTP services.

## Requirements

- Go 1.26 or later

## Install

```sh
go get github.com/foundrylabs-au/go-httpkit
```

## Packages

- `httpjson` provides JSON response encoding, request decoding, and decode-error mapping.
- `middleware` provides a generic middleware type and a helper for chaining middleware.
- `requestid` stores and retrieves request IDs in a `context.Context`.
- `requestscope` adapts HTTP handlers to receive a typed dependency bundle, such as services, alongside the request and logger.
- `typederror` lets service layers return errors with a kind, detail, and cause, so the API boundary can log and handle them appropriately.

## Run tests

```sh
go test ./...
```
