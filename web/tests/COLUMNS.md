# 专栏验证

Node 状态测试不需要浏览器或数据库：在 `web/` 执行 `npm run test:columns`。既有外链测试为 `npm run test:links`。

后端集成测试只读取 `GULU_TEST_MONGO_URI`，在该实例创建随机 `gulu_columns_test_` 数据库并在测试结束删除，不读取应用 `.env`。在 `server/` 使用 Go 1.25+ 执行：

```bash
GULU_TEST_MONGO_URI=mongodb://127.0.0.1:27184 go test ./... -count=1
```

未配置测试 URI 的集成测试会明确跳过。跳过不代表数据库兼容验证通过。

## 浏览器验收

浏览器测试使用真实的隔离 API 与数据库，只在故障场景拦截对应请求。预览进程需要独立的 MongoDB 测试实例；它创建随机 `gulu_columns_preview_` 数据库、构造文章／专栏／测试 JWT，退出时删除该数据库，不读取生产配置。

在 `server/` 启动：

```bash
GULU_TEST_MONGO_URI=mongodb://127.0.0.1:27184 go run ./internal/pkg/testutil/columnpreview
```

在 `web/` 启动前端，使用固定测试端口 `5186`，代理到测试 API `28184`：

```bash
node node_modules/vite/bin/vite.js --config tests/columns-preview.config.ts
```

浏览器脚本需要测试环境已安装 `playwright-core` 和 Chromium。可以在仓库之外准备工具，不增加应用依赖：

```bash
npm install --prefix /tmp/gulu-columns-browser --ignore-scripts playwright-core@1.61.1
```

在 `web/` 执行，`GULU_CHROMIUM_EXECUTABLE` 填入测试机上实际可执行的 Chromium 路径；若省略，使用 Playwright 默认查找位置：

```bash
GULU_PLAYWRIGHT_MODULE=file:///tmp/gulu-columns-browser/node_modules/playwright-core/index.mjs npm run test:columns:e2e
```

可通过 `GULU_COLUMNS_FIXTURE_FILE` 同时配置预览进程和测试脚本的临时信息文件，默认 `/tmp/gulu-columns-fixture.json`。测试开始前使用新的预览进程，避免重复测试积累的构造专栏影响分页位置。

测试覆盖公开目录与 Canonical、连续阅读、真实后台创建／收录、新建布局与属性侧栏、创建失败保留输入、390px 布局、解锁后切换专栏、迟到密码响应、关系部分失败不重复创建、读取失败不清空关系，以及编辑加密文章时保留保护。另包含明暗主题、对话框 Tab／Esc／返回焦点、跨页键盘排序、未保存离开取消、实际并发 409 保留、发布／下架／删除。截图只写入本地 `/tmp`。

## 受限开发环境

工作区依赖目录若不能执行二进制，可把对应 esbuild 二进制复制到可执行临时目录，通过 `ESBUILD_BINARY_PATH` 指向它。`vue-tsc` 可直接用 `node node_modules/vue-tsc/bin/vue-tsc.js --noEmit` 调用；这些是环境适配，不改变应用构建配置。

后台窄屏验收沿用现有的“收起侧栏”操作；本轮未改造整个后台导航壳。导航启动测试另外验证已有站点补齐、已有自定义入口保留、顶级菜单末尾排序及并发启动只生成一项。

Markdown 与穿梭框验收另覆盖：创建前跨搜索勾选、移入移出和排序，一次创建后回到管理列表并重新打开保持目录；Markdown 预览与公开渲染、原始脚本不执行、H2 最后一行和多行不重复、历史实体／公式符号／容器标记／缩进在只改名称时保持原样，以及管理员明确切换 Markdown。


## 共享 Markdown 编辑器与空状态

`npm run test:markdown:e2e` 使用相同前端预览地址和 Playwright 环境变量，不需要 MongoDB 或后端进程。它仅拦截 `/api/` 请求，覆盖文章／专栏完整工具栏一致、H2 多行编辑、快捷键、撤销重做、图片选择／粘贴、输入框外粘贴隔离、上传失败重试、上传期间保存／Ctrl+S 受阻及完成后恢复、文章保存、旧文本保留与明确切换，以及 390px 布局和明暗主题下空状态文字水平居中。该组仅验证 UI 与请求内容，不代替前述真实数据库集成验收。可用 `GULU_UI_TEST_URL` 改变前端地址、`GULU_UI_SCREENSHOT_DIR` 指定临时截图目录；结束后清理本次测试进程和临时产物。


## 后台统一页面框架

`npm run test:admin-layout:e2e` 与共享编辑器组使用相同的本机前端和 Playwright 环境变量，不需要后端或 MongoDB。它拦截所有 API，检查 22 条后台路由在面包屑拥有唯一 h1、正文 main 的标题关联，以及新增分类、文章搜索与跳转、配置加载／保存失败保留和重试、分区锚点加载状态、日志控制、空状态、键盘／暗色与 390px 可达性。截图写入 `GULU_UI_SCREENSHOT_DIR`（可选）；本组不替代真实 API 的专栏整合测试。
