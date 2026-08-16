# BUG_REPRO

## Bug 是什么

请求上下文被取消后，列表查询仍继续使用后台上下文执行，不会按调用方取消及时返回。

## 如何触发

```bash
cd env
go test ./internal/service -run TestListHonorsCanceledContext -count=20
```

## 错误信息

```text
--- FAIL: TestListHonorsCanceledContext
    list_context_test.go:33: List() with canceled context returned nil error
```
