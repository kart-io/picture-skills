# costa · 项目纪要

- 项目目标：picture-book-wizard（绘本魔法师）Claude Code skill——生成中英双语儿童绘本 + 'banana nano' 图像提示词；并在 miniprogram-prototype/ 下做配套"儿童双语绘本小程序"（Go 后端 + React 运营后台 + 微信小程序）。
- 约束：简体中文；文档驱动；日常 git 同步自动执行，force-push / reset --hard / 删除需许可。

## 当前状态
- ✅ 已完成：Skill 文档（SKILL*.md、references/）、engine/（config.py 609 行 + rules.py 490 行）、后端 Go ≈5000 行（含 9 个测试文件）、运营后台 React/TS ≈4400 行、database/schema.sql（10 张表）。
- ▶️ 进行中：补 .gitignore → 分阶段提交 → 更新 README。
- ⏸️ 待办：见"待解决问题"。
- ❓ 待确认：miniapp/ 小程序前端是否另仓开发？是否继续推进小程序？

## 决策记录（实时维护）
- [12-26-2026 18:31:24] 提交整理｜背景：原型未入库、缺 .gitignore、pyc 曾被提交｜结论：先补根 .gitignore（忽略 .DS_Store/pyc/.gstack/node_modules/dist/.env），再分阶段提交 miniprogram-prototype，随后更新两份 README 失效内容｜来源：用户

## 待解决问题
1. miniprogram-prototype/ 整体未纳入 git（?? 状态），含 admin/node_modules 132M（已被 admin/.gitignore 忽略）。
2. miniprogram-prototype/README.md 的目录树与"待实现"清单已过期：声称有 miniapp/，实际目录不存在；后端 API 实际已大量实现。
3. 根 README 安装路径 `.claude/skills/picture-book-wizard` 在仓库中不存在（仓库根即 skill）。
4. engine/__pycache__/*.pyc 曾被提交，现为删除状态；根目录无 .gitignore。
5. design-mockups/ 为空目录。

## 工作文件集
- doc/项目纪要-costa.md
