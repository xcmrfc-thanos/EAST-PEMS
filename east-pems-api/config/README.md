# 配置说明

EAST-PEMS 后端配置文件目录。

## 文件一览

| 文件 | 用途 |
|------|------|
| `settings.sqlite.yml` | SQLite 开发与打包模板（主配置） |
| `settings.yml` | 通用配置参考 |
| `settings.demo.yml` | 示例配置 |
| `settings.full.yml` | 全量配置参考（MySQL 等） |
| `east-pems-db-fresh.db` | 初始化种子库，打包时复制为 `data/main.db` |
| `db.sql` | 系统基础数据（菜单、角色等） |

## SQLite 关键项

```yaml
settings:
  application:
    mode: dev
    name: east-pems
    port: 8000
  jwt:
    secret: east-pems          # 生产环境请修改
    timeout: 3600
  database:
    driver: sqlite3
    source: east-pems-db-fresh.db   # 开发环境
    # 打包后由 build.ps1 替换为: data/main.db
  gen:
    frontpath: ../east-pems-ui/src
  logger:
    enableddb: true   # 写入 sys_opera_log，系统管理 → 操作日志 可查询
```

## 本地开发配置

复制并修改（已在 `.gitignore` 中忽略）：

```powershell
copy settings.sqlite.yml settings.dev.yml
go run -tags sqlite3 main.go server -c config/settings.dev.yml
```

## 注意事项

- `settings.dev.yml` 含本地敏感信息，勿提交版本库
- 修改 JWT `secret` 后需重新登录
- 重新初始化数据库：删除运行时 `.db` 文件后重启并执行 migrate
