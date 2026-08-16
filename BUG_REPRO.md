# BUG_REPRO

## Bug 是什么

药品列表分页会重复切页，第二页返回空列表，第一页也会漏掉数据。

## 如何触发

```bash
cd env
go test ./...
```

## 错误信息

```text
--- FAIL: TestRepositoryCreateGetAndList
    repository_test.go:82: List() len(items) = 0, want 2
--- FAIL: TestListDoesNotRepaginateRepositoryPage
    list_pagination_test.go:26: List() page items = [], want one item with ID 2
```
