# BUG_REPRO

## Bug 是什么

查询不存在的药品时，HTTP 状态码错误地变成 500，而不是预期的 404。

## 如何触发

```bash
cd env
go test ./...
```

## 错误信息

```text
--- FAIL: TestGetMissingMedicineReturnsNotFound
    handler_test.go:36: GET missing medicine status = 500, want 404; body={"error":"internal server error"}
```
