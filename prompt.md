# 项目：家庭药品清单API

从0做一个Go家庭药品清单API，用Gin和SQLite实现。药品记录包含名称、用途、过期日期、存放位置、剩余数量和备注，支持新增、编辑、删除、按过期日期排序列表、标记快过期药品、修改库存数量。代码按Go企业项目结构组织：cmd/server/main.go、internal/config、internal/model、internal/repository、internal/service、internal/handler、internal/router、internal/middleware、migrations。列表接口支持按存放位置筛选和分页，过期判断规则写在service层，数据库操作都经过repository层，避免handler直接访问数据库。
