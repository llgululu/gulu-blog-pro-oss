<div align="center">

# 咕噜博客 · Gulu Blog Pro

**一个现代化、高性能、视觉炫酷的全栈个人博客系统**

聚焦 **数据统计分析** 与 **搜索引擎优化（SEO）**，在完整博客能力之上提供精致的可视化后台与流畅的访客体验。

🌐 **在线演示**：[llgulugulu.top](https://llgulugulu.top)

<br/>

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![Vue](https://img.shields.io/badge/Vue-3.5-4FC08D?logo=vuedotjs&logoColor=white)
![TypeScript](https://img.shields.io/badge/TypeScript-5.6-3178C6?logo=typescript&logoColor=white)
![Vite](https://img.shields.io/badge/Vite-6.4-646CFF?logo=vite&logoColor=white)
![MongoDB](https://img.shields.io/badge/MongoDB-6.0+-47A248?logo=mongodb&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?logo=redis&logoColor=white)
![TailwindCSS](https://img.shields.io/badge/TailwindCSS-3.4-06B6D4?logo=tailwindcss&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green)

</div>

## 预览

<table>
  <tr>
    <td align="center"><a href="imgs/homepage.png"><img src="imgs/homepage.png" width="600" alt="首页预览" /></a><br/>首页</td>
    <td align="center"><a href="imgs/admin-dashboard.png"><img src="imgs/admin-dashboard.png" width="600" alt="后台仪表盘预览" /></a><br/>后台仪表盘</td>
  </tr>
</table>

---

## ✨ 项目简介

咕噜博客是一套前后端分离的个人博客系统：后端使用 **Go + Gin** 提供高并发 RESTful API，前端使用 **Vue 3 组合式 API + Vite** 构建单页应用，数据层采用 **MongoDB** 文档存储 + **Redis** 缓存。

系统在常规博客功能之外，重点强化了两件事：

- 📊 **数据统计分析** —— 后端中间件 + 前端埋点采集访问数据，每日聚合，后台以 ECharts 可视化 PV/UV/DAU、热门文章、来源占比、访客画像等核心指标。
- 🔍 **SEO 优化** —— 通过 Go 动态渲染（爬虫 UA 识别）+ Sitemap + robots.txt + 百度主动推送，低成本解决 SPA 的搜索引擎收录难题，无需引入额外 Node 渲染层。

## 🎯 功能特性

### 🏠 前台（面向访客）

- **首页**：粒子背景与光晕氛围层、推荐文章轮播、最新文章（无限滚动加载）、热门文章排行、作者信息卡与社交外链。
- **文章浏览**：按分类 / 标签筛选、时间归档、分页与无限滚动加载、列表 / 网格视图切换。
- **文章详情**：Markdown 渲染（代码高亮、KaTeX 数学公式、Mermaid 图表且配色跟随明暗主题）、自动生成目录（TOC）、阅读进度条、点赞、图片灯箱预览。
- **评论系统**：昵称 + 邮箱 + 内容，支持审核与嵌套回复，反垃圾流水线自动拦截。
- **专栏页**：专栏列表与详情、分页目录、上一篇 / 下一篇连续阅读。
- **全局搜索**：基于标题、摘要、标签的全文搜索（MongoDB 文本索引）。
- **主题切换**：暗色 / 亮色 / 跟随系统，动画过渡；代码高亮与图表配色同步跟随。

### 🛠️ 后台（面向管理员）

- **数据仪表盘**：ECharts 展示 PV/UV 趋势、热门文章 Top10、访问来源分布、评论 / 点赞统计卡片。
- **文章管理**：Markdown 编辑器实时预览、发布 / 草稿、置顶排序、封面图上传，空摘要自动提取正文前 200 个字符。
- **专栏管理**：文章穿梭框双向选取、拖动或上移 / 下移排序，介绍支持 Markdown 编辑与预览。
- **分类 / 标签 / 评论 / 导航管理**：增删改查并统计数量；导航菜单支持拖拽排序、多级菜单与内置图标选择器（线条 + 品牌图标）。
- **媒体库**：图片与 MP4 / WebM 视频上传，对话框式多文件批量上传；图片支持压缩、水印、WebP 等格式输出，存储可选本地或 S3 兼容对象存储。
- **自动化流水线**：内置 goja JS 引擎，支持文章发布 / 评论提交 / 登录事件等触发器，内置评论反垃圾、自动摘要流水线，可编写自定义脚本，执行日志完整记录。
- **站点设置**：站点信息、博主信息、备案信息、SEO（Sitemap 规则 / robots.txt / 百度推送）、存储上传、AI 服务、自动化集中配置；支持自定义 HTML / CSS / JS 注入。
- **外链管理**：独立页面维护标题、地址、图标和顺序，首页作者卡片、关于页、页脚同步展示。
- **捐赠鸣谢**：记录捐赠者名单（同名自动合并），关于页展示鸣谢榜。
- **备份与迁移**：一键生成 `.tar.gz` 备份（数据库集合 + 上传文件，自动排除 AI 密钥），支持合并 / 替换模式恢复。
- **系统日志**：终端风格日志页，系统 / 流水线执行 / 登录日志分组实时刷新。

### 📈 数据统计分析

- **采集**：后端中间件记录每次请求（URL、IP、UA、Referer、响应时间），前端埋点记录阅读、点赞、评论行为。
- **存储与聚合**：原始日志写入 `access_logs`，每日定时任务聚合为统计集合。
- **指标**：实时阅读量（Redis 计数器定时刷库）、DAU / 周活 / UV / PV、热门文章排行、来源分析（搜索引擎 / 外链 / 直接访问 / 站内）。
- **访客画像**：新老访客占比、设备 / 浏览器 / 操作系统分布、实时访客追踪、文章访问量与互动榜。
- **百度统计**：原生接入百度统计，与自建统计互补。

### 🗂️ 专栏与系列文章

支持有顺序的系列教程与主题合集。一篇文章可加入多个专栏，并在各专栏独立排序；后台在创建前即可通过文章穿梭框双向选取、拖动调整顺序，并与专栏一次保存；介绍支持 Markdown 编辑和预览，前台提供渲染后的介绍、分页目录和专栏内连续阅读。

前台入口为 `/columns`，后台入口为 `/admin/columns`。旧文章无需迁移，原网址、分类与标签继续使用；草稿、隐藏及删除文章不进入公开目录和计数，加密文章继续要求密码。

### 🤖 AI 创作助手

后台「AI 设置」可保存多个兼容 Chat Completions 的模型服务（内置 DeepSeek 预设），API Key 只保存在服务端，不回传明文，不包含在站点备份中。

文章编辑页内置 AI 助手浮窗：先写主题或素材生成带章节建议的大纲，通过对话或直接编辑调整，确认后选择续写或全文重写，正文在原编辑器中逐步生成；期间可随时停止、撤销，刷新后可恢复。

### 🔐 认证与安全

- 单管理员模式，基于 **JWT**（Access + Refresh 双 Token，HttpOnly Cookie）。
- 密码 bcrypt 加密；退出登录通过 Redis 黑名单使 Token 失效。
- 内置 CORS、限流、可信代理识别、安全响应头等中间件。

## 🧰 技术栈

| 层 | 技术 |
| --- | --- |
| 后端 | Go 1.25、Gin、MongoDB Driver、go-redis、JWT、Zerolog、Goldmark、AWS SDK v2、goja |
| 前端 | Vue 3、Vite、TypeScript、Pinia、Vue Router、TailwindCSS |
| 渲染 | markdown-it、highlight.js、KaTeX、Mermaid、ECharts |
| 数据 | MongoDB 6.0+、Redis 7 |
| 部署 | Docker / Docker Compose、Nginx |

## 🚀 快速开始

### 环境要求

- Go 1.25+、Node.js 22+、MongoDB 6.0+、Redis 7（本地开发）
- 或仅需 Docker / Docker Compose（容器化部署）

### 本地开发

```bash
# 1. 配置环境变量
cp .env.example .env   # 按需修改数据库地址、JWT 密钥、管理员账号等

# 2. 启动后端（端口 8000，热重载）
cd server
make install-air       # 首次运行安装 Air
make dev

# 3. 启动前端（端口 5173，自动代理 /api 与 /uploads 到后端）
cd web
npm install
npm run dev
```

访问前台 `http://localhost:5173`，后台登录入口为 `/admin/login`（账号来自 `.env` 中的 `ADMIN_USERNAME` / `ADMIN_PASSWORD`，首次启动自动初始化）。

### 生产部署（宿主机 Nginx + Docker 后端栈）

```bash
cp .env.example .env   # .env 需放在仓库根目录，按需修改凭据
docker compose up -d --build   # 启动后端栈：app（127.0.0.1:8000）、MongoDB、Redis
```

前端构建产物（`web/dist`）由**宿主机 nginx** 统一托管并做 HTTPS 终端，反向代理 `/api`、`/uploads` 到 `127.0.0.1:8000`（站点配置模板见根目录 `nginx.conf`）。完整流程见 [部署运维文档（Docker 部署）](./docs/部署运维文档.md)；不想用 Docker、想直接在宿主机以原生服务部署，见 [直接部署文档（裸机原生）](./docs/直接部署文档.md)。

## 📁 项目结构

```
gulu-blog-pro/
├── server/        # Go 后端（Gin 清洁架构：handler → service → repository）
├── web/           # Vue 3 前端（Vite + TypeScript + Tailwind）
├── docs/          # 文档（API 接口 / 部署运维 / 直接部署）
├── scripts/       # 备份与恢复脚本
├── imgs/          # README 截图
├── nginx.conf     # 宿主机 nginx 站点配置模板
├── docker-compose.yml
└── Dockerfile
```

## 📖 文档

更详细的使用与部署说明见 [`docs/`](./docs/) 目录：

- [API 接口文档](./docs/API接口文档.md)
- [部署运维文档（Docker 部署）](./docs/部署运维文档.md)
- [直接部署文档（裸机原生）](./docs/直接部署文档.md)

## 📄 License

本项目基于 [MIT License](./LICENSE) 开源。
