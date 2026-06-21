# east-pems-ui

EAST-PEMS 前端工程（Vue 3 + Vite + Arco Design）。

**作者：** xcmrfc · **包名：** `east-pems-ui`

## 目录结构

```
east-pems-ui/
├── src/
│   ├── views/project/           # 工程业务页面 ★
│   │   ├── dashboard/           # 工程看板
│   │   ├── project/             # 工程档案
│   │   ├── contract/            # 合同管理
│   │   ├── payment/             # 支付记录
│   │   ├── audit/               # 工程审计
│   │   └── attachment/          # 资料附件
│   ├── api/project/             # 业务 API 封装
│   ├── components/
│   │   └── ProjectListLayout.vue  # 列表页统一搜索栏布局
│   ├── layout/                  # 框架布局
│   └── router/                  # 路由
├── vite.config.js
└── package.json
```

## 常用命令

```powershell
pnpm install
pnpm dev      # 开发 http://localhost:1798
pnpm build    # 产出 dist/
pnpm preview  # 预览构建结果
```

## 开发联调

Vite 代理（见 `vite.config.js`）：

| 路径 | 目标 |
|------|------|
| `/api/v1/*` | `http://127.0.0.1:8000` |
| `/static/*` | `http://127.0.0.1:8000` |

需先启动 `east-pems-api`。

## UI 约定

- 工程列表页使用 `ProjectListLayout`：搜索区一行三列，首行末列放搜索/重置，操作按钮在表格左上方
- 页面标题与 Tab 不重复展示
- 主题包：`@arco-themes/vue-go-admin`（上游 Arco 主题，与项目命名无关）

## 构建与打包

`pnpm build` 输出至 `dist/`，由 `release/build.ps1` 复制到 `release/win64/web/dist/`。
