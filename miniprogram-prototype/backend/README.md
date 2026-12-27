# 绘本 API 后端

Go + Gin + PostgreSQL。服务启动时运行 GORM 建表迁移。小程序接口使用 `/v1`，运营后台接口使用 `/v1/admin`，两种 JWT 带不同 `scope`，不能互用。

React 运营管理端位于 [`../admin`](../admin/README.md)。本地启动后端后，在该目录运行 `npm install && npm run dev`，可通过浏览器管理绘本、素材、分类与首页推荐。

## 启动

```bash
cp .env.example .env
# 编辑 .env，填写数据库和管理账号密码；需要使用 OSS 时再填写 OSS 参数
export DB_PASSWORD='your-local-db-password'
export JWT_SECRET='replace-with-at-least-32-random-characters'
export ADMIN_BOOTSTRAP_ACCOUNT='owner@example.com'
export ADMIN_BOOTSTRAP_PASSWORD='replace-with-at-least-12-characters'
docker compose up --build -d postgres api
```

默认 API 地址为 `http://localhost:18090`，PostgreSQL 仅监听本机 `55432`。环境变量示例见 `.env.example`。第一次启动创建 owner 操作员；之后不会覆盖已有密码。后台素材上传默认自动选择存储：OSS 凭证完整时上传到阿里云 OSS；没有 OSS 凭证时写入 `UPLOAD_DIR`。配置 OSS 需要 `OSS_ENDPOINT`、`OSS_ACCESS_KEY_ID`、`OSS_ACCESS_KEY_SECRET` 和 `OSS_BUCKET_NAME`。可选配置 `OSS_CDN_DOMAIN`，确保该域名能读取这个 Bucket 中的对象。也可通过 `ASSET_STORAGE=oss` 强制 OSS，或设为 `local` 强制本地存储。生产环境还应配置 HTTPS 域名 `PUBLIC_BASE_URL` 和微信 `WECHAT_APPID` / `WECHAT_SECRET`。不要把明文密钥提交进仓库。

小程序登录使用 `wx.login` 的临时 code，由服务端通过微信 `jscode2session` 换取身份，再签发本项目的 access/refresh token。须在 `.env` 中配置与小程序 `project.config.json` 一致的 `WECHAT_APPID` 和对应 `WECHAT_SECRET`，然后执行 `docker compose up -d --build api`。未配置时 `POST /v1/auth/login` 返回 503 `SERVICE_UNAVAILABLE`；小程序会提示登录暂不可用。登录页只显示“微信授权登录”按钮；登录接口会返回当前账号已保存的头像昵称。若资料不全，登录后进入“我的”页选择头像、确认昵称，服务端 `POST /v1/user/profile` 验证并保存昵称。微信密钥仅保存在服务端。

头像与昵称由用户在“我的”页通过微信组件主动选择；已保存的头像昵称会直接显示。头像按钮使用微信 `chooseAvatar`，选定后自动将临时文件提交到小程序专用接口 `POST /v1/user/avatar`（`multipart/form-data`，字段 `file`，需小程序 Bearer token）；接口只接受不超过 2 MB 的 JPG、PNG、WebP，并将头像存入持久化上传目录，返回 `data.avatar_url`。首次选择头像并保存后，昵称输入框自动获得焦点，显示微信昵称候选项；用户确认后自动通过 `POST /v1/user/profile` 保存，无须额外点击保存按钮。两个接口都不接受后台管理 token。

本机运行：配置 `DB_HOST`、`DB_PORT`、`DB_USER`、`DB_PASSWORD`、`DB_NAME`、`JWT_SECRET` 后执行 `go run ./cmd/server`。也可使用 `DATABASE_URL`。`JWT_SECRET` 至少 32 字符。`GET /health` 检查服务状态。

## 路由与鉴权

- `/v1/home`、`/v1/stories`、`/v1/stories/{id}`、`/v1/characters`：小程序公开读取，只显示已发布绘本。
- `/v1/app-config/tab-bar`：小程序公开读取底部菜单配置；运营后台通过 `/v1/admin/app-config/tab-bar` 读取和更新。
- `/v1/app-config/home-layout`：小程序公开读取首页模块配置；`/v1/home` 也会返回 `layout`。运营后台通过 `/v1/admin/app-config/home-layout` 读取和更新。
- `/v1/auth/login`、`/v1/auth/refresh`、`/v1/user/profile`：微信用户。微信 `code` 通过官方 `jscode2session` 换取 openid；未配置微信凭据时返回 503。
- `/v1/feedback`：小程序提交反馈。
- `/v1/admin/auth/login`、`/refresh`、`/logout`、`/me`：运营人员身份。
- `/v1/admin/*`：需要管理端 JWT 和对应权限。提供绘本、页面、素材、分类、推荐、汉字、反馈、用户、统计和审计接口。

完整请求与响应见 [运营后台接口契约](https://github.com/costa92/picturebook-miniapp/blob/master/docs/OPERATIONS-ADMIN-API.md)。小程序真实模式已接入公开内容接口，本机开发地址为 `http://localhost:18090/v1`；真机需要配置 HTTPS 合法域名。TTS 任务是可选能力，当前未实现。阅读事件埋点尚未接入，相关统计返回 `dataAvailable:false` 或空值。

## 运营命令行 pbcli

`cmd/cli` 是运营后台的命令行客户端，只通过 `/v1/admin` HTTP 接口访问，权限、审计日志和 `If-Match` 并发控制都由服务端负责。设计与命令清单见 [docs/cli-design.md](../docs/cli-design.md)。

```bash
go build -o pbcli ./cmd/cli            # 或 go run ./cmd/cli <命令>
export PBCLI_ACCOUNT='owner@example.com'
read -rs PBCLI_PASSWORD && export PBCLI_PASSWORD   # 密码不要写在命令行参数里
./pbcli whoami
./pbcli stories import story.json      # 上传素材 → 建绘本 → 逐页添加 → 可选发布
./pbcli stories list --q 种子 --all
./pbcli api GET /admin/statistics/overview   # 任意有权限的接口
```

默认 API 为 `http://localhost:18090/v1`，用 `--api` 或 `PBCLI_API` 改。删除类命令必须加 `--yes`。退出码：0 成功 / 1 失败 / 2 用法错误 / 3 未登录或无权限。CLI 不进 Docker 镜像（`Dockerfile` 只构建 `cmd/server`）。

## 验证

```bash
go test ./...
TEST_DATABASE_URL='host=127.0.0.1 port=55432 user=picturebook password=... dbname=picturebook sslmode=disable' go test ./internal/api -run TestAdminAndMiniRouteSeparation -count=1
```

已有旧版 `../database/schema.sql` 含 PostgreSQL 不支持的列内 `COMMENT` 写法，不再由 Compose 自动执行。若有旧库数据，先备份并单独迁移；当前自动迁移面向新库。

## 本地演示数据

仅在本机开发库需要样例时运行 `python3 scripts/seed_demo.py`（需要 Pillow）。脚本通过运营接口上传图片、创建并发布带 `【演示】` 标记的 3 页绘本，补充草地分类和首页推荐；在菜单仍是默认值时改为“首页 / 学习 / 发现 / 我的”，在首页布局仍是默认值时将精选提前并隐藏年龄推荐。重复运行不会新增第二本演示绘本，也不会覆盖已有自定义配置。脚本只接受本机 API；所用管理员凭据从未提交的 `.env` 读取。

需要验证多页列表、筛选和搜索时，再运行 `python3 scripts/seed_bulk_demo.py`。它默认新增 100 本带 `【批量测试】` 标记的绘本，每本 5 页，覆盖 3 种风格、6 个场景、4 个年龄段和 36 个学习汉字；可用 `--count` 调整到 1–200 本。脚本复用基础演示绘本的正文插图、为每本生成不同封面，重复运行会跳过已发布的同名绘本并续建未完成的草稿。批量绘本不带朗读音频，用于验证无音频页面；朗读由基础演示绘本验证。另有 `TestPublicEndpointsWithHundredsOfStoriesAndPages` 在独立 PostgreSQL 测试库中生成 150 本、750 页的数据，验证分页、筛选、详情和汉字去重，并在测试后清理。
