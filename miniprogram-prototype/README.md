# 儿童双语绘本小程序 - 完整原型

这是一个基于 picture-skills 绘本生成器的儿童双语绘本展示小程序的完整原型代码。

## 📁 项目结构

```
miniprogram-prototype/
├── docs/                    # 设计文档
│   └── architecture.md      # 架构设计文档
├── database/                # 数据库设计
│   ├── schema.sql           # 数据库表结构
│   └── seed_data.sql        # 测试数据
├── backend/                 # Go 后端
│   ├── cmd/                 # 入口文件
│   ├── internal/            # 内部代码
│   ├── pkg/                 # 公共包
│   ├── api/                 # API 路由
│   ├── configs/             # 配置文件
│   ├── go.mod               # Go 依赖
│   ├── Dockerfile           # Docker 镜像
│   ├── docker-compose.yml   # Docker 编排
│   └── README.md            # 后端文档
└── miniapp/                 # 微信小程序
    ├── pages/               # 页面
    ├── components/          # 组件
    ├── utils/               # 工具函数
    ├── services/            # 服务层
    ├── app.js               # 小程序入口
    ├── app.json             # 全局配置
    └── README.md            # 小程序文档
```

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

### 3. 小程序导入

1. 打开微信开发者工具
2. 导入 `miniapp` 目录
3. 填写你的 AppID
4. 编辑 `miniapp/utils/request.js` 配置后端地址
5. 点击"编译"运行

## 📖 文档

### 设计文档

- [架构设计文档](docs/architecture.md) - 完整的系统架构设计

### 后端文档

- [后端 README](backend/README.md) - Go 后端开发指南
- API 接口：`http://localhost:8080/api/v1/*`

### 前端文档

- [小程序 README](miniapp/README.md) - 微信小程序开发指南

## 🎯 核心功能

### ✅ 已实现（原型代码）

**后端 (Go + PostgreSQL)**
- [x] 数据库设计（9张表）
- [x] 项目框架搭建
- [x] 配置管理
- [x] Docker 容器化
- [x] 数据模型定义

**前端 (微信小程序)**
- [x] 项目结构设计
- [x] 全局配置
- [x] 网络请求封装
- [x] 用户认证封装
- [x] 本地存储封装
- [x] 页面路由配置

### 🔨 待实现（需继续开发）

**后端**
- [ ] API 接口实现
  - [ ] 认证模块 (auth)
  - [ ] 绘本管理 (stories)
  - [ ] 用户管理 (users)
  - [ ] 学习模块 (learning)
  - [ ] 搜索引擎 (search)
- [ ] 中间件实现
  - [ ] JWT 认证
  - [ ] 日志记录
  - [ ] 限流保护
  - [ ] CORS 处理
- [ ] 业务逻辑层
- [ ] 数据访问层
- [ ] 微信登录集成
- [ ] Redis 缓存集成
- [ ] TTS 音频生成

**前端**
- [ ] 页面实现
  - [ ] 首页
  - [ ] 分类页
  - [ ] 绘本详情页
  - [ ] 搜索页
  - [ ] 学习中心
  - [ ] 个人中心
- [ ] 组件实现
  - [ ] 绘本卡片
  - [ ] 翻页组件
  - [ ] 音频播放器
  - [ ] 汉字卡片
- [ ] 业务逻辑
  - [ ] 绘本浏览
  - [ ] 收藏功能
  - [ ] 阅读历史
  - [ ] 学习进度
  - [ ] 成就系统

## 🛠️ 技术栈

### 后端
- **语言**: Go 1.21+
- **框架**: Gin
- **ORM**: GORM
- **数据库**: PostgreSQL 14+
- **缓存**: Redis 6+
- **认证**: JWT
- **配置**: Viper
- **日志**: Zap

### 前端
- **平台**: 微信小程序
- **开发**: 原生 WXML + WXSS + JavaScript
- **工具**: 微信开发者工具

## 📊 数据库设计

9张核心表：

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

### Phase 1: 基础框架（1周）
- [x] 项目初始化
- [x] 数据库设计
- [x] Go 后端框架
- [x] 小程序框架

### Phase 2: 核心功能（2-3周）
- [ ] 用户登录认证
- [ ] 绘本列表和详情
- [ ] 分类筛选
- [ ] 搜索功能

### Phase 3: 增强功能（2-3周）
- [ ] 多页绘本翻页
- [ ] 收藏和历史
- [ ] 音频播放
- [ ] 个人中心

### Phase 4: 学习功能（1-2周）
- [ ] 学习中心
- [ ] 汉字卡片
- [ ] 进度追踪
- [ ] 成就系统

### Phase 5: 测试优化（1周）
- [ ] 功能测试
- [ ] 性能优化
- [ ] Bug修复

**总开发周期**: 7-10周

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
