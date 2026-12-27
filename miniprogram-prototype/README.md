# 儿童双语绘本小程序 - 完整原型

这是一个基于 picture-skills 绘本生成器的儿童双语绘本展示小程序的完整原型代码。

## 📁 项目结构

```
miniprogram-prototype/
├── docs/        # architecture.md、UI-Design-System.md
├── database/    # schema.sql（10 张表）、seed_data.sql
├── backend/     # Go + Gin + GORM + PostgreSQL，详见 backend/README.md
│   ├── cmd/server   # API 服务
│   └── cmd/cli      # pbcli 运营命令行（docs/cli-design.md）
├── admin/       # React + TS + Vite 运营后台，详见 admin/README.md
└── design-mockups/  # 暂为空（git 不跟踪空目录）
```

> 微信小程序前端**不在本仓库**，位于独立仓库 [costa92/picturebook-miniapp](https://github.com/costa92/picturebook-miniapp)；运营后台接口契约见该仓库 `docs/OPERATIONS-ADMIN-API.md`。

## 🚀 快速开始

### 1. 数据库初始化

```bash
# 创建数据库
createdb picturebook

# 初始化表结构
psql -U postgres -d picturebook < database/schema.sql

# 导入测试数据
psql -U postgres -d picturebook < database/seed_data.sql
```

### 2. 后端启动

```bash
cd backend

# 安装依赖
go mod download

# 配置文件
cp configs/config.example.yaml configs/config.yaml
# 编辑 configs/config.yaml 配置数据库连接

# 运行
go run cmd/server/main.go

# 或使用 Docker
docker-compose up -d
```

后端服务将在 `http://localhost:8080` 启动。

### 3. 小程序导入（前端代码不在本仓库）

1. 打开微信开发者工具
2. 导入小程序前端目录
3. 填写你的 AppID
4. 编辑小程序前端的 `utils/request.js`（前端不在本仓库） 配置后端地址
5. 点击"编译"运行

## 📖 文档

### 设计文档

- [架构设计文档](docs/architecture.md) - 完整的系统架构设计

### 后端文档

- [后端 README](backend/README.md) - Go 后端开发指南
- API 接口：`http://localhost:18090/v1/*`（Docker 默认，见 backend/README.md）

### 前端文档

- [小程序前端仓库](https://github.com/costa92/picturebook-miniapp) - 独立仓库，文档见其 README

## 🎯 核心功能

### ✅ 已实现（以 backend/README.md 与代码为准）

**后端 (Go + PostgreSQL)**
- [x] 数据库设计与启动时自动迁移
- [x] 微信登录（jscode2session）、JWT access/refresh、头像与昵称资料
- [x] 小程序公开接口：首页、绘本、汉字；互动、学习、通知
- [x] 首页 / 底部菜单 / 学习 / 个人页布局配置
- [x] 运营后台接口：绘本、素材（OSS 或本地存储）、分类、推荐、用户、反馈
- [x] 运营命令行 pbcli（`cmd/cli`，经 `/v1/admin` 接口，含绘本导入）
- [x] Docker 容器化；Go 测试含对接真实后端的 CLI 集成测试

**运营后台 (React + TS)**
- [x] 绘本、素材、分类、推荐、用户、应用配置管理页

### 🔨 待实现
- [ ] TTS 音频生成（后端 README：当前未实现）
- [ ] 阅读事件埋点（统计接口暂返回 `dataAvailable:false`）
- [x] 微信小程序前端：独立仓库 picturebook-miniapp（不在本仓库）

## 🛠️ 技术栈

### 后端
- **语言**: Go 1.21+
- **框架**: Gin
- **ORM**: GORM
- **数据库**: PostgreSQL 14+
- **认证**: JWT（golang-jwt/v5）
- **对象存储**: 阿里云 OSS（可选，无凭证时写本地目录）
- **配置**: 环境变量（`.env`）
- 设计稿曾规划 Redis / Viper / Zap，当前 `go.mod` 均未引入

### 前端
- **平台**: 微信小程序
- **开发**: 原生 WXML + WXSS + JavaScript
- **工具**: 微信开发者工具

## 📊 数据库设计

10 张表（9 张核心表 + `story_characters` 绘本-汉字关联）：

1. **users** - 用户表
2. **stories** - 绘本主表
3. **pages** - 绘本页面表
4. **characters** - 汉字库表
5. **user_favorites** - 用户收藏表
6. **user_reading_history** - 阅读历史表
7. **user_learning_progress** - 学习进度表
8. **achievements** - 成就定义表
9. **user_achievements** - 用户成就表

详见：[database/schema.sql](database/schema.sql)

## 🔑 API 接口

### 认证接口
- `POST /api/v1/auth/login` - 微信登录
- `POST /api/v1/auth/refresh` - 刷新token
- `GET /api/v1/auth/userinfo` - 获取用户信息

### 绘本接口
- `GET /api/v1/stories` - 绘本列表
- `GET /api/v1/stories/:id` - 绘本详情
- `GET /api/v1/stories/:id/pages` - 绘本页面
- `POST /api/v1/stories/:id/view` - 记录浏览

### 用户接口
- `GET /api/v1/users/favorites` - 我的收藏
- `POST /api/v1/users/favorites/:storyId` - 添加收藏
- `DELETE /api/v1/users/favorites/:storyId` - 取消收藏
- `GET /api/v1/users/history` - 阅读历史

### 学习接口
- `GET /api/v1/learning/characters` - 已学汉字
- `POST /api/v1/learning/characters/:id` - 标记已学
- `GET /api/v1/learning/progress` - 学习进度

## 💰 成本估算

> 以下为 2026-02 设计阶段的预估，**未按实际投入核算**。Redis 当前未使用；TTS 未实现，对应费用目前为 0。

### 开发成本
- 前端开发: 20-25人天
- 后端开发: 15-20人天
- 数据库设计: 3-5人天
- UI设计: 8-10人天
- 测试: 5-8人天
- **总计**: 51-68人天

### 运营成本（月）
- 云服务器: 300-500元
- 数据库: 200-400元
- Redis: 100-200元
- 对象存储: 500-2000元
- CDN: 300-1000元
- TTS服务: 500-2000元
- **月成本**: 1900-6100元

## 📝 开发计划

> 设计阶段的原计划（7-10 周）。下方状态按 **本仓库后端** 的路由与测试核对（2026-12-27）；小程序页面实现位于 [前端仓库](https://github.com/costa92/picturebook-miniapp)，其完成度未在此核对。

### Phase 1: 基础框架
- [x] 项目初始化 / 数据库设计 / Go 后端框架

### Phase 2: 核心功能
- [x] 用户登录认证（微信登录 + JWT，`/auth/*`）
- [x] 绘本列表和详情（`/stories`、`/stories/:id`）
- [x] 分类筛选（`/taxonomies`）
- [x] 搜索（`/stories?q=`，`public.go:26`）

### Phase 3: 增强功能
- [x] 绘本分页内容（`/stories/:id/pages`）
- [x] 收藏和历史（`/user/favorites`、`/user/history`）
- [ ] 音频播放：后端存储音频字段；TTS 生成未实现
- [x] 个人中心（`/user/profile`、`/user/avatar`、`profile-layout`）

### Phase 4: 学习功能
- [x] 学习中心 / 汉字 / 进度（`/user/learning*`、`/characters`）
- [x] 成就系统（`/user/achievements`）

### Phase 5: 测试优化
- [x] 后端测试：`internal/api` 16 个用例通过（含需 `TEST_DATABASE_URL` 的 6 个集成测试，2026-12-27 临时库验证）
- [ ] 性能优化 / 阅读事件埋点未做

## 📚 相关资源

- [Picture-Skills 项目](../)
- [微信小程序文档](https://developers.weixin.qq.com/miniprogram/dev/framework/)
- [Gin 框架文档](https://gin-gonic.com/)
- [GORM 文档](https://gorm.io/)
- [PostgreSQL 文档](https://www.postgresql.org/docs/)

## 📄 许可证

MIT License

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📧 联系方式

如有问题，请创建 Issue 或联系项目维护者。
