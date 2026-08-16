# BUG_REPRO

## Bug 是什么

列表查询遇到过期日期为空的历史脏数据时，会解引用空记录并触发 panic。

## 如何触发

```bash
cd env
go test ./internal/service -run TestListDoesNotPanicOnMalformedRecord -count=20
```

## 错误信息

```text
--- FAIL: TestListDoesNotPanicOnMalformedRecord
    nil_scan_test.go:17: List() panicked on malformed record
```
