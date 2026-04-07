# Bug: `Request.Parse` 在绑定 `[]string` 时只保留最后一个重复 query 值

## What did you do?

我写了一个最小复现项目，分别用两种请求类型测试 GoFrame 对 GET query 的绑定行为：

1. protobuf 生成的请求结构

```proto
message ListNamesReq {
  repeated string names = 1;
}
```

2. 普通 Go struct

```go
type plainListNamesReq struct {
    Names []string `json:"names"`
}
```

这两个接口内部都使用了 `r.Parse(&req)` 来做参数绑定。

复现步骤如下：

1. 生成 protobuf 代码：

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
PATH="$(go env GOPATH)/bin:$PATH" protoc --go_out=paths=source_relative:. proto/repro.proto
```

2. 启动服务：

```bash
go run .
```

3. 请求 protobuf 路由：

```bash
curl 'http://127.0.0.1:8000/names?names=a&names=b'
```

4. 请求普通 struct 路由：

```bash
curl 'http://127.0.0.1:8000/names-plain?names=a&names=b'
```

完整可运行复现项目已经准备好，可以直接提供 GitHub 仓库或 zip 包。

## What did you expect to see?

因为目标字段是 `[]string`，并且原始 query 中 `names` 有两个值，所以我期望绑定结果保留全部值：

```json
{"parsedNames":["a","b"]}
```

## What did you see instead?

实际返回中，`r.Parse(&req)` 绑定后的结果只保留了最后一个值 `b`。

protobuf 路由返回：

```json
{"getQueryValue":"b","parsedNames":["b"],"rawQueryNames":["a","b"],"url":"/names?names=a&names=b"}
```

普通 struct 路由返回：

```json
{"getQueryValue":"b","parsedNames":["b"],"rawQueryNames":["a","b"],"url":"/names-plain?names=a&names=b"}
```

这里可以看到：

- 原始 query `r.Request.URL.Query()["names"]` 仍然是 `[]string{"a", "b"}`
- 但是 `r.Parse(&req)` 绑定到 `[]string` 后只剩下 `[]string{"b"}`

这看起来像是 GoFrame 请求绑定阶段把重复 query 参数覆盖成了最后一个值。

## Environment

- GoFrame: `github.com/gogf/gf/v2 v2.10.0`
- Go: `go1.24.0 linux/amd64`
- Protobuf compiler: `libprotoc 3.12.4`
- `protoc-gen-go`: `v1.36.6`
- OS: Linux
