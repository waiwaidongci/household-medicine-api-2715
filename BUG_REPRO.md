# BUG_REPRO

## Bug 是什么

并发修改库存时存在读写竞争，多个加库存请求会丢失更新，最终数量小于并发请求数。

## 如何触发

```bash
cd env
go test -race ./internal/service -run TestConcurrentStockAdjustmentsAreAtomic -count=20
```

## 错误信息

```text
WARNING: DATA RACE
--- FAIL: TestConcurrentStockAdjustmentsAreAtomic
    concurrent_stock_test.go:65: final quantity = 2, want 20
```
