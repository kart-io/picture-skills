# 运营 CLI（pbcli）设计

> 状态：2026-12-27 设计并实现。位置：`backend/cmd/cli` + `backend/internal/cli`。与 skill 侧的 `python3 -m engine validate` 无关，二者互不替代。

## 目标
用命令行完成运营后台 `/v1/admin/*` 的数据管理，覆盖：绘本（含页面、发布）、素材上传、分类 / 推荐位 / 汉字、用户 / 反馈 / 统计只读，以及账号**有权限的其他接口**。取代 `scripts/seed_demo.py` 这类一次性脚本。

## 关键决策
| 项 | 结论 | 理由 |
|---|---|---|
| 访问方式 | 调用 `/v1/admin` HTTP 接口 | 服务端权限（`require`）、审计日志（`s.audit`）、发布校验、`If-Match` 并发控制全部照常生效；CLI 不重复鉴权 |
| 依赖 | 仅标准库 | `go.mod` 无 CLI 框架；命令表驱动，约 600 行 |
| 权限 | 以服务端 403 为准 | “有权限的都能操作”由 `pbcli api` 万能入口 + 表驱动命令共同保证 |
| 凭据 | 环境变量 `PBCLI_ACCOUNT` / `PBCLI_PASSWORD`，或 `login` 后缓存令牌 | 密码不进命令行参数（避免进 shell 历史） |

## 用法
```
pbcli [--api URL] <分组> <动作> [参数] [--data JSON|@文件|-] [--set k=v]... [--if-match N] [--all] [--yes]
```
`--api` 默认 `$PBCLI_API`，再默认 `http://localhost:18090/v1`。

| 分组 | 动作 |
|---|---|
| `login` / `logout` / `whoami` | 登录（密码来自 `PBCLI_PASSWORD` 或 `--password-stdin`）、登出、当前身份与权限 |
| `stories` | `list get create update delete validate publish unpublish preview import` |
| `pages` | `add update delete reorder`（第一个位置参数为绘本 ID） |
| `assets` | `list upload delete` |
| `taxonomies` | `list add update` |
| `featured` | `get set` |
| `characters` | `list add update` |
| `users` | `list get favorites history delete` |
| `feedback` | `list get update` |
| `stats` | `overview stories` |
| `audit-logs` / `operators` | `list`；operators 另有 `create update` |
| `config` | `get set <tab-bar\|home-layout\|learning-layout\|profile-layout>` |
| `api` | `pbcli api METHOD /admin/...`：任意接口的万能入口 |

约定：
- 输出：成功时 `data` 以 JSON 打印到 stdout；分页信息打到 stderr，`--all` 拉取全部页。
- 绘本和页面的修改命令自动先 `GET` 取 `revision` 作为 `If-Match`；可用 `--if-match` 覆盖。
- 删除类命令必须加 `--yes`。
- 退出码：0 成功；1 失败；2 用法错误；3 未登录或无权限（401 / 403）。

### `stories import`
文件为 JSON：`{"story": {...}, "pages": [{...}], "publish": true}`。任何值为字符串、键以 `Asset` 结尾的字段（如 `coverAsset`、`imageAsset`、`audioZhAsset`）视为相对该 JSON 文件的素材路径，先上传，再写入对应的 `…AssetId`。按顺序创建绘本、逐页添加（用上一次返回的 `revision`），最后按 `publish` 发布。同名（`titleZh`）绘本已存在时拒绝，`--force` 忽略。

## 风险与缓解
| 风险 | 缓解 |
|---|---|
| import 中途失败留下半成品 | 绘本此时是 `draft`，公开接口不可见；报错信息带 story ID，可续做或删除 |
| 令牌落盘被读取 | 缓存文件 `0600`、目录 `0700`；只存令牌不存密码；`logout` 删除；也可只用环境变量不缓存 |
| 误删数据 | 删除类命令需 `--yes`；服务端审计日志仍记录 |
| 写错环境（连到生产） | 每次写操作前不做拦截，但 `whoami` 与所有错误信息都带 `--api` 目标；文档要求生产使用独立账号 |
| 契约漂移（接口改了 CLI 不知道） | 集成测试直接装配真实 `api.NewRouter`（需 `TEST_DATABASE_URL`），接口变动会让测试失败 |
| `Dockerfile` 只构建 `cmd/server` | CLI 不进镜像，本机 `go run ./cmd/cli` 或 `go build -o pbcli ./cmd/cli` |
