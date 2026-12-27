# costa · 项目纪要

- 项目目标：picture-book-wizard（绘本魔法师）Claude Code skill——生成中英双语儿童绘本 + 'banana nano' 图像提示词；并在 miniprogram-prototype/ 下做配套"儿童双语绘本小程序"（Go 后端 + React 运营后台 + 微信小程序）。
- 约束：简体中文；文档驱动；日常 git 同步自动执行，force-push / reset --hard / 删除需许可。

## 当前状态
- ✅ 已完成：12-26-2026 补根 .gitignore、移除 pyc、分阶段提交并推送 miniprogram-prototype（94 文件）、修正根 README / scripts/README / 小程序 README 失效路径与完成度清单；Skill 文档（SKILL*.md、references/）、engine/（config.py 609 行 + rules.py 490 行）、后端 Go ≈5000 行（含 9 个测试文件）、运营后台 React/TS ≈4400 行、database/schema.sql（10 张表）。
- ▶️ 进行中：无。12-27-2026 12:36:15 已实现 Go 运营 CLI：backend/cmd/cli + internal/cli（client/run/assets/importer，仅标准库），设计见 docs/cli-design.md；单测 + 对接真实路由的集成测试（临时 PG）全部通过。12-27-2026 engine 接入完成：新增 engine/__main__.py（python3 -m engine validate）、tests/test_engine_cli.py（5 用例通过），SKILL-zh/en 步骤1 与场景说明、README 目录树已同步。12-27-2026 已按代码核对并改写小程序 README 的技术栈、开发计划、成本估算。12-27-2026 已验证：go test 全绿（含临时库跑 6 个集成测试）、admin 测试 7/7、tsc 通过、lint 0 警告（修了 AppConfig.tsx 的 set-state-in-effect）。
- ⏸️ 待办：见"待解决问题"。
- ❓ 待确认：无。

## 决策记录（实时维护）
- [12-26-2026 18:31:24] 提交整理｜背景：原型未入库、缺 .gitignore、pyc 曾被提交｜结论：先补根 .gitignore（忽略 .DS_Store/pyc/.gstack/node_modules/dist/.env），再分阶段提交 miniprogram-prototype，随后更新两份 README 失效内容｜来源：用户
- [12-27-2026 00:46:39] 小程序前端位置｜背景：本仓库无 miniapp/，README 引用失效｜结论：前端在独立仓库 https://github.com/costa92/picturebook-miniapp（本机 ~/code/picturebook-workflow/repos/picturebook-miniapp），本仓库只放后端/后台/DB，README 链接指向该仓库｜来源：用户选“前端在别处”，路径由 AI 本机查到
- [12-27-2026 01:04:31] engine 与 Go 后端关系｜背景：需确认 Python engine 是否被后端使用｜结论：无调用关系——Go 无 exec/python 引用，engine 无外部依赖且仅被两份 README 目录树提及，SKILL*.md 未引用；后端的 .py 仅是 seed 脚本（PIL）。engine 可独立导入（import engine 正常）｜来源：AI 核查
- [12-27-2026 01:06:07] architecture.md 回写范围｜背景：设计稿技术栈/成本与代码不符｜结论：回写技术栈（Redis/Viper/Zap/validator 标为未实施、认证与存储按实际）与成本（Redis、TTS 当前为 0，标注为设计预估），其余章节仅加横幅说明｜来源：用户
- [12-27-2026 11:19:00] architecture.md 接口与第八章回写｜背景：设计稿 /api 路径、搜索/分类/浏览计数等与 router.go 不符，第八章全 ✅｜结论：2.2 按 router.go 重写为 /v1 真实接口；第八章按后端代码与测试重新勾选（音频/TTS、性能优化、前端框架、上线准备标 ⬜）｜来源：用户
- [12-27-2026 12:28:27] engine 去留｜背景：engine（Python 规则引擎）无调用方，与 Go 小程序后端无关，属 skill 侧｜结论：保留 engine 并接入 skill（SKILL 步骤1 参数验证调用）；场景 14 个与 references/config/core/scenes.md 一致（12 核心 + soccer-field、playground 扩展），engine 正确，文档表述需澄清｜来源：用户
- [12-27-2026 12:32:29] Go admin CLI｜背景：用户提议用 Go 新增 backend/cmd/cli 做 admin 数据管理，取代 Python 脚本式操作｜结论：①通过 /v1/admin HTTP 接口访问（保留权限、审计、发布校验）；②范围=绘本(story/页面/发布)、素材上传、分类/推荐位/汉字、用户/反馈/统计只读，并且“当前账号有权限的都要能操作”（以服务端权限为准，不在 CLI 里重复鉴权）；③Python engine 的 `python3 -m engine validate` 保持不变（skill 侧，与后端无关）｜来源：用户

## 待解决问题
- CLI 未在真实运行的服务（docker compose）上人工跑过；scripts/seed_demo.py 仍保留，未被 pbcli 替换（待你决定是否删除）；internal/models/user.go 有既有 gofmt 差异，未动。
0. admin `vite build` 失败（改动前同样失败）：src/configCoverage.ts 等 import 了 ../../miniapp/（前端在独立仓库 picturebook-miniapp，本仓库没有），需决定：软链/子模块/拷贝契约文件。tsc 与 npm test 不受影响。
1. design-mockups/ 为空目录（git 不跟踪）。
2. 无（architecture.md 已全面回写）。
3. engine 已接入 SKILL 步骤1，但未在真实 Claude Code 会话里端到端验证（只跑了 CLI 单测）；校验器不识别"扩展场景"，靠 SKILL 文档约定降级为智能匹配，未改 engine 逻辑。

## 工作文件集
- doc/项目纪要-costa.md
