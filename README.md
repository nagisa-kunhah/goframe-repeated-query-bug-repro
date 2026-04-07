# GoFrame repeated query repro

This project reproduces a GoFrame HTTP GET binding issue when the request type is generated from `proto` and contains a `repeated string names` field.

## Run

1. Install the protobuf Go plugin if needed:
   `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest`
2. Generate code:
   `PATH="$PATH:$(go env GOPATH)/bin" protoc --go_out=paths=source_relative:. proto/repro.proto`
3. Start the server:
   `go run .`
4. Reproduce with:
   `curl 'http://127.0.0.1:8000/names?names=a&names=b'`

Expected for a repeated field: `parsedNames` should be `["a", "b"]`.

Observed bug to verify: `parsedNames` becomes only `["b"]`, while `rawQueryNames` still shows `["a", "b"]`.

## Observed output

```json
{"getQueryValue":"b","parsedNames":["b"],"rawQueryNames":["a","b"],"url":"/names?names=a&names=b"}
```
