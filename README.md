# hdrfold

HTTP 风格头折叠。按 `-` 分段规范大小写，同名多值按登记顺序保留。

```go
h := hdrfold.New()
_ = h.Add("a-request-id", "1")
fmt.Println(h.Get("A-Request-Id"))
```

演示命令：

```bash
go run ./cmd/hdrfold x-id:1 X-Id:2
```
