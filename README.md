# EAST-PEMS

**E**ngineering **A**dministration **S**ystem — **P**roject **E**xecution **M**anagement **S**ystem

自用单机工程项目台账管理系统。基于 [go-admin](https://github.com/go-admin-team/go-admin) 二开，支持 SQLite 单文件数据库，目录拷贝即可迁移。

![image-20260622002542060](./assets/image-20260622002542060.png)

**作者：** xcmrfc · **版本：** v1.0.0

## 快速开始

| 场景 | 命令 |
|------|------|
| 后端开发 | `cd east-pems-api && go run -tags sqlite3 main.go server -c config/settings.sqlite.yml` |
| 前端开发 | `cd east-pems-ui && pnpm install && pnpm dev` |
| 一键打包 | `cd release && .\build.ps1` |
| 单机运行 | `cd release/win64 && .\start.bat` |

默认账号：`admin` / `123456`

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端模块 | `east-pems`（Go 1.24 · Gin · GORM · Casbin · JWT） |
| 前端 | Vue 3 · Vite · Arco Design |
| 数据库 | SQLite（pure-go，无 CGO） |
| 权限 | RBAC |

## 功能概览

- **工程看板**：KPI、合同支付进度、待验收/待结算提醒
- **工程档案**：立项信息、状态流转、详情聚合
- **合同台账**：一项目多合同，已付/剩余/支付比例
- **支付流水**：多笔支付、PDF 凭证、Excel 导出
- **工程审计**：审计记录与 PDF 归档
- **资料附件**：按项目/合同/支付/审计关联，预览与下载
- **系统管理**：用户、角色、菜单、字典、日志（框架内置）

## 仓库结构

```
EAST-PEMS/
├── east-pems-api/          # 后端（Go module: east-pems）
│   ├── app/project/        # 工程业务模块
│   ├── config/             # 配置文件与种子库
│   └── cmd/                # 启动、迁移等命令
├── east-pems-ui/           # 前端（Vue 3）
│   └── src/views/project/  # 工程业务页面
├── release/                # 打包与启动脚本
│   ├── build.ps1
│   ├── start.bat / start.sh
│   └── backup.bat / backup.sh
├── docs/                   # 需求与方案文档
├── readme_plan.md          # 迭代记录
└── README.md
```

## 本地开发

### 后端（:8000）

```powershell
cd east-pems-api
go mod download
go run -tags sqlite3 main.go server -c config/settings.sqlite.yml
```

- 种子库：`east-pems-db-fresh.db`
- 开发配置：`config/settings.sqlite.yml`
- 运行时静态资源目录 `web/dist/` 仅打包/单机部署需要，日常开发可不构建

### 前端（:1798）

```powershell
cd east-pems-ui
pnpm install
pnpm dev
```

Vite 将 `/api/v1`、`/static` 代理至 `http://127.0.0.1:8000`。

## 打包与交付

```powershell
cd release
.\build.ps1
```

产出 `release/win64` 与 `release/linux64`：

```
release/win64/
├── east-pems.exe
├── config/settings.sqlite.yml
├── data/main.db              # 由 east-pems-db-fresh.db 初始化
├── data/files/               # 附件目录
├── web/dist/                 # 前端静态资源
├── start.bat
└── backup.bat
```

Linux：

```bash
chmod +x east-pems start.sh backup.sh
./start.sh
```

## 备份与迁移

复制整个 `release/win64`（或 `linux64`）目录即可。关键数据：

- `data/main.db` — 业务数据
- `data/files/` — 附件

也可使用 `backup.bat` / `backup.sh`。

## 命名规范

| 类型 | 规范 | 示例 |
|------|------|------|
| 后端目录/文件 | 小写 | `project/`、`Project.go` |
| 前端目录/页面 | 小写串行 | `project-dashboard/` |
| Go module | `east-pems` | `import "east-pems/app/project/..."` |
| 交付二进制 | `east-pems` / `east-pems.exe` | — |

## 文档索引

| 文档 | 说明 |
|------|------|
| [east-pems-api/README.md](east-pems-api/README.md) | 后端说明 |
| [east-pems-ui/README.md](east-pems-ui/README.md) | 前端说明 |
| [docs/README.md](docs/README.md) | 需求与方案索引 |
| [readme_plan.md](readme_plan.md) | 开发迭代记录 |

## 许可证

后端基于 go-admin MIT 许可证，详见 [east-pems-api/LICENSE.md](east-pems-api/LICENSE.md)。
