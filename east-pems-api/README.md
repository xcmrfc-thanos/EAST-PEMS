# east-pems-api

EAST-PEMS 后端服务。

**作者：** xcmrfc · **Go module：** `east-pems` · **框架基座：** [go-admin](https://github.com/go-admin-team/go-admin)

## 目录结构

```
east-pems-api/
├── app/
│   ├── admin/          # 系统管理（用户/角色/菜单等）
│   ├── project/        # 工程业务模块 ★
│   ├── jobs/           # 定时任务
│   └── other/          # 文件、代码生成等
├── cmd/                # CLI：server / migrate / version
├── config/             # 配置文件
├── common/             # 中间件、工具
├── main.go
└── go.mod              # module east-pems
```

## 常用命令

```powershell
# 开发启动（SQLite）
go run -tags sqlite3 main.go server -c config/settings.sqlite.yml

# 数据库迁移
go run -tags sqlite3 main.go migrate -c config/settings.sqlite.yml

# 编译
go build -tags sqlite3 -o east-pems.exe .
```

## 配置

| 文件 | 说明 |
|------|------|
| `config/settings.sqlite.yml` | SQLite 开发/打包模板 |
| `config/east-pems-db-fresh.db` | 初始化种子库（勿删） |
| `config/db.sql` | 系统基础数据 SQL |

详见 [config/README.md](config/README.md)。

## 工程业务模块

路径：`app/project/`

| 子模块 | 说明 |
|--------|------|
| `project` | 工程主档案、看板统计 |
| `contract` | 合同台账 |
| `payment` | 支付流水 |
| `audit` | 工程审计 |
| `progress` | 进度记录 |
| `attachment` | 资料附件 |

分层约定：`models` → `service/dto` → `service` → `apis` → `router`。

## 静态资源

运行时前端目录为 `./web/dist/`（相对工作目录）。开发阶段通常由 `east-pems-ui` 的 Vite 服务提供页面；打包时由 `release/build.ps1` 复制到交付目录。

## 许可证

基于 go-admin MIT 许可证，详见 [LICENSE.md](LICENSE.md)。
