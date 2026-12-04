# API 接口文档

> gulu-blog-pro 博客系统 RESTful API 接口定义
>
> 技术栈：Go + Vue3 + MongoDB

---

## 1. 通用约定

### 1.1 响应信封格式

所有接口统一使用 JSON 信封格式返回数据：

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

| 字段      | 类型     | 说明                                      |
| --------- | -------- | ----------------------------------------- |
| `code`    | `number` | 业务状态码，成功固定为 `0`                |
| `message` | `string` | 提示信息                          |
| `data`    | `any`    | 响应体，具体结构见各接口定义      |

### 1.2 认证方式

- 采用 **JWT（JSON Web Token）** 认证机制
- Token 通过 **HttpOnly Cookie** 传递，前端无需手动管理
- Access Token 有效期：15 分钟
- Refresh Token 有效期：7 天
- 需要认证的接口需在请求中携带 Cookie，无需手动添加 Header

### 1.3 分页约定

**请求参数：**

| 参数        | 类型     | 默认值 | 说明         |
| ----------- | -------- | ------ | ------------ |
| `page`      | `number` | `1`    | 当前页码     |
| `page_size` | `number` | `10`   | 每页条数     |

**响应体（分页数据嵌套在 `data` 中）：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [],
    "total": 100,
    "page": 1,
    "page_size": 10
  }
}
```

| 字段        | 类型     | 说明       |
| ----------- | -------- | ---------- |
| `list`      | `array`  | 数据列表   |
| `total`     | `number` | 总记录数   |
| `page`      | `number` | 当前页码   |
| `page_size` | `number` | 每页条数   |

### 1.4 错误码表

**HTTP 状态码：**

| 状态码 | 说明         |
| ------ | ------------ |
| `200`  | 请求成功     |
| `201`  | 创建成功     |
| `400`  | 请求参数错误 |
| `401`  | 未认证       |
| `403`  | 无权限       |
| `404`  | 资源不存在   |
| `500`  | 服务器错误   |

**业务子码（`code` 字段）：**

| 业务码 | 说明                   | 分类 |
| ------ | ---------------------- | ---- |
| `0`    | 成功（含创建成功）     | 成功 |
| `40001` | 参数校验失败          | 客户端参数错误 (400xx) |
| `40002` | 文件类型不支持         | 客户端参数错误 (400xx) |
| `40003` | 文件大小超限           | 客户端参数错误 (400xx) |
| `40101` | 未登录                 | 认证错误 (401xx) |
| `40102` | Token 已过期           | 认证错误 (401xx) |
| `40103` | Token 无效             | 认证错误 (401xx) |
| `40104` | Refresh Token 已吊销   | 认证错误 (401xx) |
| `40301` | 权限不足               | 权限错误 (403xx) |
| `40401` | 文章不存在             | 资源不存在 (404xx) |
| `40402` | 分类不存在             | 资源不存在 (404xx) |
| `40403` | 标签不存在             | 资源不存在 (404xx) |
| `40404` | 评论不存在             | 资源不存在 (404xx) |
| `40901` | slug 已存在            | 资源冲突 (409xx) |
| `40902` | 用户名已存在           | 资源冲突 (409xx) |
| `50001` | 数据库错误             | 服务端错误 (500xx) |
| `50002` | 文件存储错误           | 服务端错误 (500xx) |
| `50003` | 外部服务错误           | 服务端错误 (500xx) |

---

## 2. 认证模块

> 管理员身份认证，通过 JWT + HttpOnly Cookie 实现，负责登录、退出和令牌刷新。

| 方法   | 路径               | 说明         | 需要认证 |
| ------ | ------------------ | ------------ | -------- |
| POST   | `/api/auth/login`    | 管理员登录   | 否       |
| POST   | `/api/auth/logout`   | 退出登录     | 是       |
| POST   | `/api/auth/refresh`  | 刷新 Token   | 否       |
| GET    | `/api/auth/me`       | 当前登录账号 | 是       |
| PUT    | `/api/auth/username` | 修改登录用户名 | 是     |

### 2.1 管理员登录

**POST** `/api/auth/login`

**请求参数（Body - JSON）：**

| 字段       | 类型     | 必填 | 说明     |
| ---------- | -------- | ---- | -------- |
| `username` | `string` | 是   | 用户名   |
| `password` | `string` | 是   | 密码     |

**请求示例：**

```json
{
  "username": "admin",
  "password": "123456"
}
```

**响应示例：**

```json
{
  "code": 0,
  "message": "登录成功",
  "data": {
    "username": "admin",
    "nickname": "博主",
    "avatar": "https://example.com/avatar.webp"
  }
}
```

> 成功登录后，服务器会通过 `Set-Cookie` 响应头写入 `access_token` 和 `refresh_token`。

### 2.2 退出登录

**POST** `/api/auth/logout`

**请求参数：** 无

**响应示例：**

```json
{
  "code": 0,
  "message": "退出成功",
  "data": null
}
```

> 退出后撤销本次请求使用的 access_token 和 refresh_token，并清除 Cookie 与数据库中的刷新令牌。后台鉴权无法读取 Redis 撤销状态时返回 503，不降级放行。HTTPS（含 Nginx 的 X-Forwarded-Proto=https）下认证 Cookie 使用 Secure、HttpOnly 和 SameSite=Lax。

### 2.3 刷新 Token

**POST** `/api/auth/refresh`

**请求参数：** 无（通过 Cookie 携带 `refresh_token`）

**响应示例：**

```json
{
  "code": 0,
  "message": "Token 刷新成功",
  "data": null
}
```

> 成功刷新后服务器会重新写入 `access_token` Cookie。若 `refresh_token` 也已过期，返回 `401`，前端应跳转至登录页。

### 2.4 当前登录账号与修改用户名

**GET** `/api/auth/me` 返回当前 Cookie 对应用户的 `username`、`nickname`、`avatar`。这些字段描述登录账号；后台顶部和个人中心的博主头像、昵称统一读取站点配置的 `author_avatar`、`author_name`。

**PUT** `/api/auth/username` 接收 JSON：

```json
{
  "username": "new-admin",
  "current_password": "当前登录密码"
}
```

新用户名首尾去空白后须为 3–32 位 ASCII 字母、数字、下划线、点或短横线。只修改当前登录用户，不接受目标用户 ID。密码错误返回 400，用户名重复返回 409；修改接口每个来源 IP 每分钟最多 5 次。成功返回与 `/api/auth/me` 相同的账号字段，前端更新账号缓存，下次登录使用新用户名。用户 ID、密码与现有会话保持不变，博主昵称独立维护。

入口为后台右上角头像菜单中的「个人中心」（`/admin/profile`）。菜单内同时提供「退出登录」，顶部不再显示独立退出按钮。

---

## 3. 文章模块

> 博客文章的增删改查，分为前台（公开访问）和后台（管理员操作）两组路由。

### 3.1 前台路由

| 方法 | 路径                      | 说明                  | 需要认证 |
| ---- | ------------------------- | --------------------- | -------- |
| GET  | `/api/articles`             | 文章列表              | 否       |
| GET  | `/api/articles/:slug`       | 文章详情              | 否       |
| POST | `/api/articles/:slug/like`  | 点赞 / 取消点赞       | 否       |

#### 3.1.1 文章列表

**GET** `/api/articles`

**请求参数（Query）：**

| 参数         | 类型     | 必填 | 说明                                                    |
| ------------ | -------- | ---- | ------------------------------------------------------- |
| `page`       | `number` | 否   | 页码，默认 `1`                                          |
| `page_size`  | `number` | 否   | 每页条数，默认 `10`                                     |
| `category`   | `string` | 否   | 按分类 ID 筛选                                          |
| `tag`        | `string` | 否   | 按标签 ID 筛选                                          |
| `keyword`    | `string` | 否   | 普通文本关键词（公开标题、标签；未加密文章另匹配正文和摘要）                            |
| `sort`       | `string` | 否   | 排序方式：`newest`（默认）、`oldest`、`popular`         |

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "id": "663f8a1b2e4a5c0001000001",
        "title": "Go 语言入门指南",
        "slug": "go-getting-started",
        "summary": "本文介绍 Go 语言的基础知识...",
        "cover": "https://example.com/cover.webp",
        "category": {
          "id": "663f8a1b2e4a5c0001000020",
          "name": "编程语言"
        },
        "tags": [
          { "id": "663f8a1b2e4a5c0001000030", "name": "Go" },
          { "id": "663f8a1b2e4a5c0001000031", "name": "后端" }
        ],
        "like_count": 42,
        "comment_count": 8,
        "view_count": 1024,
        "is_top": true,
        "created_at": "2025-06-01T10:00:00Z",
        "updated_at": "2025-06-02T15:30:00Z"
      }
    ],
    "total": 50,
    "page": 1,
    "page_size": 10
  }
}
```

> 前台列表仅返回已发布状态的文章，草稿不会出现。

#### 3.1.2 文章详情

**GET** `/api/articles/:slug`

**路径参数：**

| 参数   | 类型     | 说明             |
| ------ | -------- | ---------------- |
| `slug` | `string` | 文章 URL 别名    |

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": "663f8a1b2e4a5c0001000001",
    "title": "Go 语言入门指南",
    "slug": "go-getting-started",
    "summary": "本文介绍 Go 语言的基础知识...",
    "content": "## 前言\n\n正文内容...",
    "cover": "https://example.com/cover.webp",
    "category": {
      "id": "663f8a1b2e4a5c0001000020",
      "name": "编程语言"
    },
    "tags": [
      { "id": "663f8a1b2e4a5c0001000030", "name": "Go" },
      { "id": "663f8a1b2e4a5c0001000031", "name": "后端" }
    ],
    "like_count": 42,
    "comment_count": 8,
    "view_count": 1025,
    "is_top": true,
    "is_liked": false,
    "prev_article": {
      "slug": "vue3-composition-api",
      "title": "Vue3 组合式 API 实践"
    },
    "next_article": {
      "slug": "mongodb-best-practices",
      "title": "MongoDB 最佳实践"
    },
    "created_at": "2025-06-01T10:00:00Z",
    "updated_at": "2025-06-02T15:30:00Z"
  }
}
```

> 访问详情时会自动增加文章阅读量。`is_liked` 字段通过客户端指纹或 IP 判断当前访客是否已点赞。

#### 3.1.3 点赞 / 取消点赞

**POST** `/api/articles/:slug/like`

**路径参数：**

| 参数   | 类型     | 说明          |
| ------ | -------- | ------------- |
| `slug` | `string` | 文章 URL 别名 |

**请求参数（Body - JSON）：**

| 字段           | 类型     | 必填 | 说明                                              |
| -------------- | -------- | ---- | ------------------------------------------------- |
| `fingerprint`  | `string` | 否   | 客户端指纹，用于追踪点赞状态、实现切换；不传则仅自增 |

**请求示例：**

```json
{
  "fingerprint": "a1b2c3d4e5f6"
}
```

**响应示例：**

```json
{
  "code": 0,
  "message": "点赞成功",
  "data": {
    "liked": true,
    "like_count": 43
  }
}
```

> 点赞行为为切换式：携带相同 `fingerprint` 再次请求同一文章会取消点赞，`liked` 返回 `false`，`like_count` 相应减少。`data` 返回 `{ liked: boolean, like_count: number }`。

### 3.2 后台路由

| 方法    | 路径                                | 说明                          | 需要认证 |
| ------- | ----------------------------------- | ----------------------------- | -------- |
| GET     | `/api/admin/articles`                 | 文章管理列表                  | 是       |
| POST    | `/api/admin/articles`                 | 创建文章                      | 是       |
| PUT     | `/api/admin/articles/:id`             | 更新文章                      | 是       |
| DELETE  | `/api/admin/articles/:id`             | 删除文章（软删除）            | 是       |
| PUT     | `/api/admin/articles/:id/status`      | 更新文章状态                  | 是       |

#### 3.2.1 文章管理列表

**GET** `/api/admin/articles`

**请求参数（Query）：**

| 参数         | 类型     | 必填 | 说明                                                         |
| ------------ | -------- | ---- | ------------------------------------------------------------ |
| `page`       | `number` | 否   | 页码，默认 `1`                                               |
| `page_size`  | `number` | 否   | 每页条数，默认 `10`                                          |
| `status`     | `string` | 否   | 按状态筛选：`published`、`draft`、`all`（默认 `all`）        |
| `keyword`    | `string` | 否   | 按标题或 Slug 文字子串搜索，不区分大小写 |
| `category`   | `string` | 否   | 按分类 ID 筛选，与状态、标签、关键词组合 |
| `tag`        | `string` | 否   | 按标签 ID 筛选，兼容文章中保存的标签名称与历史 ID |

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "id": "663f8a1b2e4a5c0001000001",
        "title": "Go 语言入门指南",
        "slug": "go-getting-started",
        "summary": "本文介绍 Go 语言的基础知识...",
        "cover": "https://example.com/cover.webp",
        "category": {
          "id": "663f8a1b2e4a5c0001000020",
          "name": "编程语言"
        },
        "tags": [
          { "id": "663f8a1b2e4a5c0001000030", "name": "Go" }
        ],
        "status": "published",
        "is_top": true,
        "is_encrypted": false,
        "hidden": false,
        "like_count": 42,
        "comment_count": 8,
        "view_count": 1024,
        "created_at": "2025-06-01T10:00:00Z",
        "updated_at": "2025-06-02T15:30:00Z"
      }
    ],
    "total": 50,
    "page": 1,
    "page_size": 10
  }
}
```

> 管理列表包含所有状态的文章，`status` 字段区分 `published`（已发布）和 `draft`（草稿）。默认排序与前台默认文章列表一致：置顶优先，置顶文章按最近置顶时间倒序；历史文章无置顶时间时保持创建时间倒序。

分类、标签、状态与关键词条件按 AND 组合，分页列表与 `total` 使用相同筛选条件。分类或标签 ID 格式无效返回 `400`；标签已删除或不存在时返回空列表。

#### 3.2.2 创建文章

**POST** `/api/admin/articles`

**请求参数（Body - JSON）：**

| 字段       | 类型       | 必填 | 说明                                     |
| ---------- | ---------- | ---- | ---------------------------------------- |
| `title`    | `string`   | 是   | 文章标题                                 |
| `slug`     | `string`   | 否   | URL 别名，唯一；留空或省略自动生成随机 UUID v4；手填仅允许 `A-Z`、`a-z`、`0-9`、`-`、`_` |
| `summary`  | `string`   | 否   | 手填摘要优先；空白时提取正文纯文本前 200 个字符，加密文章除外 |
| `content`  | `string`   | 是   | 文章正文（Markdown 格式）                |
| `cover`    | `string`   | 否   | 封面图 URL                               |
| `category` | `string`   | 否   | 分类 ID                                  |
| `tags`     | `string[]` | 否   | 标签名称数组；详情返回 `{id, name}` 引用 |
| `status`   | `string`   | 否   | 状态：`draft`（默认）、`published`       |
| `is_top`   | `boolean`  | 否   | 是否置顶，创建时省略默认为 false；为 true 时记录置顶时间 |

**请求示例：**

```json
{
  "title": "Go 语言入门指南",
  "slug": "go-getting-started",
  "summary": "本文介绍 Go 语言的基础知识",
  "content": "## 前言\n\n正文内容...",
  "cover": "https://example.com/cover.webp",
  "category": "663f8a1b2e4a5c0001000020",
  "tags": ["Go", "Vue3"],
  "status": "published"
}
```

**响应示例：**

```json
{
  "code": 0,
  "message": "文章创建成功",
  "data": {
    "id": "663f8a1b2e4a5c0001000001",
    "slug": "go-getting-started"
  }
}
```

#### 3.2.3 更新文章

**PUT** `/api/admin/articles/:id`

**路径参数：**

| 参数 | 类型     | 说明    |
| ---- | -------- | ------- |
| `id` | `string` | 文章 ID |

**请求参数（Body - JSON）：**

与创建文章参数一致，所有字段均为可选，仅传递需要更新的字段。

文章 `slug` 创建后不可修改，更新时即使传入也不会改变原链接。新建文章、分类和标签的 Slug 统一使用英文字母、数字、`-`、`_` 的白名单，保留手填大小写；非法字符返回 `400`。未提交字段保留原值，显式空字符串则按对应字段的清空规则处理（分类/标签 Slug 的空字符串生成新 UUID）。

`summary` 省略时保留已有摘要；显式传空字符串或空白时重新提取正文摘要，加密文章不自动生成公开摘要。

`tags` 省略时保留原标签；显式传 `[]` 清空标签；传数组时使用标签名称。读取文章列表与详情时兼容历史保存的标签 ID，并返回 `{id, name}` 引用。

`is_top` 省略时保留当前置顶状态；显式传 true 仅在从未置顶变为置顶时记录新时间，已置顶文章保持原顺序；传 false 取消置顶并移除置顶时间。普通编辑保存不会将已置顶文章重新排到最前。

**响应示例：**

```json
{
  "code": 0,
  "message": "文章更新成功",
  "data": null
}
```

#### 3.2.4 删除文章

**DELETE** `/api/admin/articles/:id`

**路径参数：**

| 参数 | 类型     | 说明    |
| ---- | -------- | ------- |
| `id` | `string` | 文章 ID |

**响应示例：**

```json
{
  "code": 0,
  "message": "文章已删除",
  "data": null
}
```

> 采用软删除机制，文章标记为已删除但不会从数据库中物理移除，可后续恢复。

#### 3.2.5 更新文章状态

**PUT** `/api/admin/articles/:id/status`

**路径参数：**

| 参数 | 类型     | 说明    |
| ---- | -------- | ------- |
| `id` | `string` | 文章 ID |

**请求参数（Body - JSON）：**

| 字段     | 类型     | 必填 | 说明                                                |
| -------- | -------- | ---- | --------------------------------------------------- |
| `status` | `string` | 是   | 目标状态：`published`（发布）、`draft`（草稿）      |
| `is_top` | `boolean` | 否  | 是否置顶；省略保留原状态；重复传 true 保留原优先级 |
| `move_to_top` | `boolean` | 否 | 默认 false；显式 true 将已置顶文章移到最前，必须同时传 `is_top: true` |

新置顶自动记录时间；取消置顶清除该时间。旧客户端不传 `move_to_top` 时保持原接口语义，发布/保存时携带既有 `is_top: true` 不会改变顺序。历史数据无需补写。

**请求示例：**

```json
{
  "status": "published",
  "is_top": true
}
```

**响应示例：**

```json
{
  "code": 0,
  "message": "状态更新成功",
  "data": null
}
```

---

## 4. 分类模块

> 文章分类管理，支持前台获取分类信息及后台对分类进行增删改操作。

### 4.1 前台路由

| 方法 | 路径              | 说明                 | 需要认证 |
| ---- | ----------------- | -------------------- | -------- |
| GET  | `/api/categories`   | 分类列表（含文章数） | 否       |

#### 4.1.1 分类列表

**GET** `/api/categories`

**请求参数（Query）：** 无

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "id": "663f8a1b2e4a5c0001000020",
      "name": "编程语言",
      "slug": "programming-languages",
      "description": "各类编程语言学习笔记",
      "article_count": 12,
      "created_at": "2025-01-01T00:00:00Z"
    },
    {
      "id": "663f8a1b2e4a5c0001000021",
      "name": "技术架构",
      "slug": "tech-architecture",
      "description": "系统架构设计相关文章",
      "article_count": 8,
      "created_at": "2025-01-02T00:00:00Z"
    }
  ]
}
```

> 前台分类列表仅返回包含已发布文章的分类，`article_count` 为该分类下已发布文章的数量。

### 4.2 后台路由

| 方法   | 路径                          | 说明         | 需要认证 |
| ------ | ----------------------------- | ------------ | -------- |
| GET    | `/api/admin/categories`         | 分类管理列表 | 是       |
| POST   | `/api/admin/categories`         | 创建分类     | 是       |
| PUT    | `/api/admin/categories/:id`     | 更新分类     | 是       |
| DELETE | `/api/admin/categories/:id`     | 删除分类     | 是       |

#### 4.2.1 分类管理列表

**GET** `/api/admin/categories`

**请求参数（Query）：**

| 参数        | 类型     | 必填 | 说明                           |
| ----------- | -------- | ---- | ------------------------------ |
| `page`      | `number` | 否   | 页码，默认 `1`                 |
| `page_size` | `number` | 否   | 每页条数，默认 `20`            |
| `keyword`   | `string` | 否   | 按名称搜索                     |

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "id": "663f8a1b2e4a5c0001000020",
        "name": "编程语言",
        "slug": "programming-languages",
        "description": "各类编程语言学习笔记",
        "article_count": 12,
        "created_at": "2025-01-01T00:00:00Z",
        "updated_at": "2025-06-01T10:00:00Z"
      }
    ],
    "total": 5,
    "page": 1,
    "page_size": 20
  }
}
```

#### 4.2.2 创建分类

**POST** `/api/admin/categories`

**请求参数（Body - JSON）：**

| 字段          | 类型     | 必填 | 说明               |
| ------------- | -------- | ---- | ------------------ |
| `name`        | `string` | 是   | 分类名称           |
| `slug`        | `string` | 否   | URL 别名，唯一；留空或省略自动生成随机 UUID v4；手填仅允许英文字母、数字、`-`、`_` |
| `description` | `string` | 否   | 分类描述           |

**请求示例：**

```json
{
  "name": "编程语言",
  "slug": "programming-languages",
  "description": "各类编程语言学习笔记"
}
```

**响应示例：**

```json
{
  "code": 0,
  "message": "分类创建成功",
  "data": {
    "id": "663f8a1b2e4a5c0001000020"
  }
}
```

#### 4.2.3 更新分类

**PUT** `/api/admin/categories/:id`

**路径参数：**

| 参数 | 类型     | 说明    |
| ---- | -------- | ------- |
| `id` | `string` | 分类 ID |

**请求参数（Body - JSON）：**

| 字段          | 类型     | 必填 | 说明               |
| ------------- | -------- | ---- | ------------------ |
| `name`        | `string` | 否   | 分类名称           |
| `slug`        | `string` | 否   | 省略保留现有值；显式空值生成 UUID；手填仅允许英文字母、数字、`-`、`_` |
| `description` | `string` | 否   | 分类描述           |

**响应示例：**

```json
{
  "code": 0,
  "message": "分类更新成功",
  "data": null
}
```

#### 4.2.4 删除分类

**DELETE** `/api/admin/categories/:id`

**路径参数：**

| 参数 | 类型     | 说明    |
| ---- | -------- | ------- |
| `id` | `string` | 分类 ID |

**响应示例：**

```json
{
  "code": 0,
  "message": "分类已删除",
  "data": null
}
```

> 若分类下仍有关联文章，将返回错误提示，需先移除或更改文章分类后才能删除。

---

## 5. 标签模块

> 文章标签管理，支持前台获取标签信息及后台对标签进行增删改操作。

### 5.1 前台路由

| 方法 | 路径       | 说明                 | 需要认证 |
| ---- | ---------- | -------------------- | -------- |
| GET  | `/api/tags`  | 标签列表（含文章数） | 否       |

#### 5.1.1 标签列表

**GET** `/api/tags`

**请求参数（Query）：** 无

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "id": "663f8a1b2e4a5c0001000030",
      "name": "Go",
      "slug": "go",
      "article_count": 6,
      "created_at": "2025-01-01T00:00:00Z"
    },
    {
      "id": "663f8a1b2e4a5c0001000031",
      "name": "后端",
      "slug": "backend",
      "article_count": 10,
      "created_at": "2025-01-02T00:00:00Z"
    }
  ]
}
```

> 前台标签列表仅返回包含已发布文章的标签，`article_count` 为该标签下已发布文章的数量。

### 5.2 后台路由

| 方法   | 路径                      | 说明         | 需要认证 |
| ------ | ------------------------- | ------------ | -------- |
| GET    | `/api/admin/tags`           | 标签管理列表 | 是       |
| POST   | `/api/admin/tags`           | 创建标签     | 是       |
| PUT    | `/api/admin/tags/:id`       | 更新标签     | 是       |
| DELETE | `/api/admin/tags/:id`       | 删除标签     | 是       |

#### 5.2.1 标签管理列表

**GET** `/api/admin/tags`

**请求参数（Query）：**

| 参数        | 类型     | 必填 | 说明                          |
| ----------- | -------- | ---- | ----------------------------- |
| `page`      | `number` | 否   | 页码，默认 `1`                |
| `page_size` | `number` | 否   | 每页条数，默认 `20`           |
| `keyword`   | `string` | 否   | 按名称搜索                    |

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "id": "663f8a1b2e4a5c0001000030",
        "name": "Go",
        "slug": "go",
        "article_count": 6,
        "created_at": "2025-01-01T00:00:00Z",
        "updated_at": "2025-06-01T10:00:00Z"
      }
    ],
    "total": 15,
    "page": 1,
    "page_size": 20
  }
}
```

#### 5.2.2 创建标签

**POST** `/api/admin/tags`

**请求参数（Body - JSON）：**

| 字段   | 类型     | 必填 | 说明           |
| ------ | -------- | ---- | -------------- |
| `name` | `string` | 是   | 标签名称       |
| `slug` | `string` | 否   | URL 别名，唯一；留空或省略自动生成随机 UUID v4；手填仅允许英文字母、数字、`-`、`_` |

**请求示例：**

```json
{
  "name": "Go",
  "slug": "go"
}
```

**响应示例：**

```json
{
  "code": 0,
  "message": "标签创建成功",
  "data": {
    "id": "663f8a1b2e4a5c0001000030"
  }
}
```

#### 5.2.3 更新标签

**PUT** `/api/admin/tags/:id`

**路径参数：**

| 参数 | 类型     | 说明    |
| ---- | -------- | ------- |
| `id` | `string` | 标签 ID |

**请求参数（Body - JSON）：**

| 字段   | 类型     | 必填 | 说明       |
| ------ | -------- | ---- | ---------- |
| `name` | `string` | 否   | 标签名称   |
| `slug` | `string` | 否   | 省略保留现有值；显式空值生成 UUID；手填仅允许英文字母、数字、`-`、`_` |

**响应示例：**

```json
{
  "code": 0,
  "message": "标签更新成功",
  "data": null
}
```

#### 5.2.4 删除标签

**DELETE** `/api/admin/tags/:id`

**路径参数：**

| 参数 | 类型     | 说明    |
| ---- | -------- | ------- |
| `id` | `string` | 标签 ID |

**响应示例：**

```json
{
  "code": 0,
  "message": "标签已删除",
  "data": null
}
```

> 删除标签会自动解除其与所有文章的关联关系，不会删除文章本身。

---

## 6. 评论模块

> 文章评论系统，支持访客提交评论（昵称 + 邮箱 + 内容）及管理员后台审核和回复。

### 6.1 前台路由

| 方法 | 路径                             | 说明                         | 需要认证 |
| ---- | -------------------------------- | ---------------------------- | -------- |
| GET  | `/api/comments?article_id=<id>`   | 获取文章评论列表             | 否       |
| POST | `/api/comments`                   | 提交评论                     | 否       |

#### 6.1.1 获取文章评论列表

**GET** `/api/comments`

**请求参数（Query）：**

| 参数         | 类型     | 必填 | 说明      |
| ------------ | -------- | ---- | --------- |
| `article_id` | `string` | 是   | 文章 ID   |

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "id": "663f8a1b2e4a5c0001000040",
        "article_id": "663f8a1b2e4a5c0001000001",
        "nickname": "访客小明",
        "avatar": "https://gravatar.com/avatar/xxx",
        "content": "写得很棒，学到了很多！",
        "reply_to": null,
        "replies": [
          {
            "id": "663f8a1b2e4a5c0001000042",
            "nickname": "博主",
            "avatar": "https://example.com/avatar.webp",
            "content": "感谢支持！",
            "reply_to": "663f8a1b2e4a5c0001000040",
            "is_admin": true,
            "created_at": "2025-06-02T08:00:00Z"
          }
        ],
        "created_at": "2025-06-01T12:00:00Z"
      }
    ],
    "total": 8,
    "page": 1,
    "page_size": 20
  }
}
```

> 前台仅返回所属文章可公开访问、且已审核通过的评论。草稿、隐藏、已删除文章统一拒绝读取和提交评论。密码文章需要携带 `Authorization: ArticlePassword <encodeURIComponent(password)>`，仅通过 HTTPS 发送；凭据不得放在 URL、持久化存储或日志中。评论采用树形结构，顶级评论包含 `replies` 数组，公开 DTO 不包含邮箱。

#### 6.1.2 提交评论

**POST** `/api/comments`

**请求参数（Body - JSON）：**

| 字段         | 类型     | 必填 | 说明                         |
| ------------ | -------- | ---- | ---------------------------- |
| `article_id` | `string` | 是   | 文章 ID                      |
| `nickname`   | `string` | 是   | 昵称                         |
| `email`      | `string` | 是   | 邮箱（用于 Gravatar 头像）   |
| `content`    | `string` | 是   | 评论内容                     |
| `reply_to`   | `string` | 否   | 回复的评论 ID（楼层内回复）  |

**请求示例：**

```json
{
  "article_id": "663f8a1b2e4a5c0001000001",
  "nickname": "访客小明",
  "email": "xiaoming@example.com",
  "content": "写得很棒，学到了很多！",
  "reply_to": null
}
```

**响应示例：**

```json
{
  "code": 0,
  "message": "评论提交成功，等待审核",
  "data": {
    "id": "663f8a1b2e4a5c0001000040"
  }
}
```

> 评论提交后默认进入待审核状态，管理员审核通过后才会显示在前台。响应仅返回新评论的 id，不回显完整数据库文档。回复对象必须属于同一文章且已通过审核；密码文章提交评论需使用与读取评论相同的访问凭据。

### 6.2 后台路由

| 方法   | 路径                                    | 说明                   | 需要认证 |
| ------ | --------------------------------------- | ---------------------- | -------- |
| GET    | `/api/admin/comments`                     | 评论管理列表           | 是       |
| PUT    | `/api/admin/comments/:id/status`          | 审核评论               | 是       |
| DELETE | `/api/admin/comments/:id`                 | 删除评论               | 是       |
| POST   | `/api/admin/comments/:id/reply`           | 管理员回复评论         | 是       |

#### 6.2.1 评论管理列表

**GET** `/api/admin/comments`

**请求参数（Query）：**

| 参数        | 类型     | 必填 | 说明                                                          |
| ----------- | -------- | ---- | ------------------------------------------------------------- |
| `page`      | `number` | 否   | 页码，默认 `1`                                                |
| `page_size` | `number` | 否   | 每页条数，默认 `20`                                           |
| `status`    | `string` | 否   | 按状态筛选：`pending`（待审核）、`approved`（已通过）、`rejected`（已拒绝）、`all`（默认 `all`） |
| `article`   | `string` | 否   | 按文章 ID 筛选                                                |
| `keyword`   | `string` | 否   | 按内容或昵称搜索                                              |

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "list": [
      {
        "id": "663f8a1b2e4a5c0001000040",
        "article_id": "663f8a1b2e4a5c0001000001",
        "article_title": "Go 语言入门指南",
        "nickname": "访客小明",
        "email": "xiaoming@example.com",
        "content": "写得很棒，学到了很多！",
        "status": "pending",
        "reply_to": null,
        "created_at": "2025-06-01T12:00:00Z"
      }
    ],
    "total": 30,
    "page": 1,
    "page_size": 20
  }
}
```

#### 6.2.2 审核评论

**PUT** `/api/admin/comments/:id/status`

**路径参数：**

| 参数 | 类型     | 说明    |
| ---- | -------- | ------- |
| `id` | `string` | 评论 ID |

**请求参数（Body - JSON）：**

| 字段     | 类型     | 必填 | 说明                                      |
| -------- | -------- | ---- | ----------------------------------------- |
| `status` | `string` | 是   | 审核结果：`approved`（通过）、`rejected`（拒绝） |

**请求示例：**

```json
{
  "status": "approved"
}
```

**响应示例：**

```json
{
  "code": 0,
  "message": "评论审核通过",
  "data": null
}
```

#### 6.2.3 删除评论

**DELETE** `/api/admin/comments/:id`

**路径参数：**

| 参数 | 类型     | 说明    |
| ---- | -------- | ------- |
| `id` | `string` | 评论 ID |

**响应示例：**

```json
{
  "code": 0,
  "message": "评论已删除",
  "data": null
}
```

#### 6.2.4 管理员回复评论

**POST** `/api/admin/comments/:id/reply`

**路径参数：**

| 参数 | 类型     | 说明              |
| ---- | -------- | ----------------- |
| `id` | `string` | 被回复的评论 ID   |

**请求参数（Body - JSON）：**

| 字段      | 类型     | 必填 | 说明     |
| --------- | -------- | ---- | -------- |
| `content` | `string` | 是   | 回复内容 |

**请求示例：**

```json
{
  "content": "感谢支持！"
}
```

**响应示例：**

```json
{
  "code": 0,
  "message": "回复成功",
  "data": {
    "id": "663f8a1b2e4a5c0001000042"
  }
}
```

---

## 7. 统计模块

> 站点数据统计与分析，前台提供行为埋点上报，后台提供 PV/UV 趋势、热门文章排行及访问来源等数据看板。

### 7.1 前台路由

| 方法 | 路径              | 说明                          | 需要认证 |
| ---- | ----------------- | ----------------------------- | -------- |
| POST | `/api/stats/action` | 埋点上报（阅读时长、行为事件） | 否       |

#### 7.1.1 埋点上报

**POST** `/api/stats/action`

**请求参数（Body - JSON）：**

| 字段          | 类型     | 必填 | 说明                                                        |
| ------------- | -------- | ---- | ----------------------------------------------------------- |
| `event`       | `string` | 是   | 事件类型：`page_view`、`page_stay`、`click`、`scroll` 等    |
| `article_id`  | `string` | 否   | 关联文章 ID                                                 |
| `duration`    | `number` | 否   | 停留时长（秒），`page_stay` 事件必填                        |
| `url`         | `string` | 否   | 当前页面 URL                                                |
| `referrer`    | `string` | 否   | 来源页面 URL                                                |
| `metadata`    | `object` | 否   | 附加元数据                                                  |

**请求示例：**

```json
{
  "event": "page_stay",
  "article_id": "663f8a1b2e4a5c0001000001",
  "duration": 120,
  "url": "/articles/go-getting-started",
  "referrer": "https://google.com",
  "metadata": {
    "scroll_percent": 85
  }
}
```

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": null
}
```

### 7.2 后台路由

| 方法 | 路径                               | 说明               | 需要认证 |
| ---- | ---------------------------------- | ------------------ | -------- |
| GET  | `/api/admin/stats/trend`             | PV/UV 趋势数据     | 是       |
| GET  | `/api/admin/stats/hot-articles`      | 热门文章排行       | 是       |
| GET  | `/api/admin/stats/source`            | 访问来源统计       | 是       |

#### 7.2.1 PV/UV 趋势数据

**GET** `/api/admin/stats/trend`

**请求参数（Query）：**

| 参数   | 类型     | 必填 | 说明                                  |
| ------ | -------- | ---- | ------------------------------------- |
| `days` | `number` | 否   | 查询天数，默认 `7`，最大 `90`         |

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "summary": {
      "total_pv": 12580,
      "total_uv": 3640,
      "avg_pv": 1797,
      "avg_uv": 520
    },
    "trend": [
      {
        "date": "2025-06-01",
        "pv": 1820,
        "uv": 530
      },
      {
        "date": "2025-06-02",
        "pv": 1750,
        "uv": 510
      }
    ]
  }
}
```

#### 7.2.2 热门文章排行

**GET** `/api/admin/stats/hot-articles`

**请求参数（Query）：**

| 参数   | 类型     | 必填 | 说明                                  |
| ------ | -------- | ---- | ------------------------------------- |
| `days` | `number` | 否   | 统计天数范围，默认 `7`，最大 `90`     |
| `limit` | `number` | 否   | 返回条数，默认 `10`，最大 `50`        |

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "article_id": "663f8a1b2e4a5c0001000001",
      "title": "Go 语言入门指南",
      "slug": "go-getting-started",
      "view_count": 1024,
      "like_count": 42,
      "comment_count": 8
    },
    {
      "article_id": "663f8a1b2e4a5c0001000002",
      "title": "Vue3 组合式 API 实践",
      "slug": "vue3-composition-api",
      "view_count": 856,
      "like_count": 35,
      "comment_count": 12
    }
  ]
}
```

#### 7.2.3 访问来源统计

**GET** `/api/admin/stats/source`

**请求参数（Query）：**

| 参数   | 类型     | 必填 | 说明                                  |
| ------ | -------- | ---- | ------------------------------------- |
| `days` | `number` | 否   | 统计天数范围，默认 `7`，最大 `90`     |

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "source": "直接访问",
      "count": 450,
      "percentage": 35.2
    },
    {
      "source": "Google",
      "count": 380,
      "percentage": 29.7
    },
    {
      "source": "Bing",
      "count": 200,
      "percentage": 15.6
    },
    {
      "source": "GitHub",
      "count": 150,
      "percentage": 11.7
    },
    {
      "source": "其他",
      "count": 100,
      "percentage": 7.8
    }
  ]
}
```

---

### 7.3 访客画像

`GET /api/admin/stats/visitor-profile?days=30`（需登录），`days` 取 1–90，默认 30。响应包含 `days`、浏览次数 `total`、`browsers` / `oses` / `devices` 的 `{name,count}` 数组，以及 `visitors: {new, returning}`。

新访客：统计窗口内活跃、且首次访问也在窗口内的 visitor_id；回访客：窗口内活跃、首次访问早于窗口。新老访客进度条分别使用 `new / (new + returning)`、`returning / (new + returning)`，保留人数并显示四舍五入百分比；合计为 0 时不显示该组。`total` 是浏览次数，不能用作新老访客比例的分母。当前浏览器/操作系统/设备分布按保留的全部 pageview 记录聚合，新老访客按窗口内活跃 visitor_id 聚合，两者统计对象不同。

## 8. 站点配置模块

> 博客站点的全局配置管理，前台获取公开信息（站点名称、简介等），后台管理完整配置项。

### 8.1 前台路由

| 方法 | 路径              | 说明               | 需要认证 |
| ---- | ----------------- | ------------------ | -------- |
| GET  | `/api/site-config`  | 获取站点公开配置   | 否       |

#### 8.1.1 获取站点公开配置

**GET** `/api/site-config`

**公开边界：** 服务端仅查询 `SiteConfigService` 显式白名单中的配置，并在生成响应时再次过滤。新增配置默认私有，不能直接返回完整配置映射。公开内容包括站点／作者展示、外链、评论启用、捐赠展示、备案信息、浏览器统计标识及经过处理的定制化配置。

`baidu_push_token`、全部 S3 配置、上传限制、图片处理参数、后台邮箱、评论审核策略及未知字段均不返回，空值字段也不能例外。`baidu_tongji_token` 是浏览器统计脚本的站点标识，允许公开，与服务端百度推送凭据不同。完整配置与图床配置只通过受管理员鉴权保护的接口获取。

公开配置与后台配置读取响应均带 `Cache-Control: no-store`。已产生的 CDN／代理缓存需要运维单独清理，更新响应头不会主动删除历史缓存。

**请求参数：** 无

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "site_name": "Gulu Blog",
    "site_description": "一个关于编程与技术的个人博客",
    "site_keywords": "Go, Vue3, MongoDB, 博客",
    "site_url": "https://blog.example.com",
    "logo": "https://blog.example.com/logo.webp",
    "favicon": "https://blog.example.com/favicon.ico",
    "author_name": "博主",
    "author_avatar": "https://blog.example.com/avatar.webp",
    "author_bio": "全栈开发者，热爱开源",
    "social_links": "{\"github\":\"https://github.com/example\",\"email\":\"admin@example.com\",\"twitter\":\"https://twitter.com/example\"}",
    "external_links": "[{\"id\":\"home\",\"title\":\"个人主页\",\"url\":\"https://example.com\",\"icon\":\"link\"}]",
    "footer_text": "Copyright 2025 Gulu Blog"
  }
}
```

### 8.2 后台路由

| 方法 | 路径                       | 说明               | 需要认证 |
| ---- | -------------------------- | ------------------ | -------- |
| GET  | `/api/admin/site-config`     | 获取完整站点配置   | 是       |
| PUT  | `/api/admin/site-config`     | 更新站点配置       | 是       |

#### 8.2.1 获取完整站点配置

**GET** `/api/admin/site-config`

**请求参数：** 无

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "site_name": "Gulu Blog",
    "site_description": "一个关于编程与技术的个人博客",
    "site_keywords": "Go, Vue3, MongoDB, 博客",
    "site_url": "https://blog.example.com",
    "logo": "https://blog.example.com/logo.webp",
    "favicon": "https://blog.example.com/favicon.ico",
    "author_name": "博主",
    "author_avatar": "https://blog.example.com/avatar.webp",
    "author_bio": "全栈开发者，热爱开源",
    "social_links": "{\"github\":\"https://github.com/example\",\"email\":\"admin@example.com\",\"twitter\":\"https://twitter.com/example\"}",
    "external_links": "[{\"id\":\"home\",\"title\":\"个人主页\",\"url\":\"https://example.com\",\"icon\":\"link\"}]",
    "footer_text": "Copyright 2025 Gulu Blog",
    "admin_email": "admin@example.com",
    "comment_review": "true",
    "upload_max_size": "5242880",
    "upload_allowed_types": "[\"jpg\",\"jpeg\",\"png\",\"gif\",\"webp\"]",
    "updated_at": "2025-06-01T10:00:00Z"
  }
}
```

#### 8.2.2 更新站点配置

**PUT** `/api/admin/site-config`

**请求参数（Body - JSON）：**

| 字段               | 类型      | 必填 | 说明                         |
| ------------------ | --------- | ---- | ---------------------------- |
| `site_name`        | `string`  | 否   | 站点名称                     |
| `site_description` | `string`  | 否   | 站点描述                     |
| `site_keywords`    | `string`  | 否   | SEO 关键词                   |
| `site_url`         | `string`  | 否   | 站点 URL                     |
| `logo`             | `string`  | 否   | Logo 图片 URL                |
| `favicon`          | `string`  | 否   | Favicon 图片 URL             |
| `author_name`      | `string`  | 否   | 博主名称                     |
| `author_avatar`    | `string`  | 否   | 博主头像 URL                 |
| `author_bio`       | `string`  | 否   | 博主简介                     |
| `social_links`     | `string`  | 否   | 历史社交链接对象的 JSON 字符串，保留兼容 |
| `external_links`   | `string`  | 否   | 外链列表的 JSON 字符串，按列表顺序展示 |
| `footer_text`      | `string`  | 否   | 页脚版权文本                 |
| `comment_review`   | `string` | 否   | 是否开启评论审核，`"true"` / `"false"` |
| `upload_max_size`  | `string`  | 否   | 图片上传大小上限（正整数字节字符串，默认 5242880） |
| `upload_video_max_size` | `string` | 否 | 视频上传大小上限（正整数字节字符串，默认 104857600） |
| `upload_allowed_types` | `string` | 否 | 允许上传的文件类型列表的 JSON 字符串 |

**响应示例：**

```json
{
  "code": 0,
  "message": "站点配置更新成功",
  "data": null
}
```

---

### 8.3 外链配置

外链管理复用站点配置接口，更新时只提交 `external_links` 键，值为 JSON 序列化后的列表。例如：

```json
{
  "external_links": "[{\"id\":\"github\",\"title\":\"GitHub\",\"url\":\"https://github.com/example\",\"icon\":\"github\"}]"
}
```

每项包含唯一非空 `id`、非空 `title`、有效 `url` 和可选 `icon`。URL 仅允许 http、https、mailto；图标支持内置名称、本地图片路径或 http(s) 图片 URL。服务端在任何配置写入前校验完整列表，非法列表（含重复 ID）返回 400，整次更新不写入其他键。

读取时优先使用新列表；未配置时前台兼容旧 `social_links`，不要求数据库迁移。`[]` 表示明确清空，禁止回退到旧链接；修改外链不覆盖旧键，修改博主资料也不覆盖任何外链键。配置接口按现有键值存储返回字符串，前端统一负责解析这两个 JSON 配置值。

## 9. 文件上传模块

> 后台媒体上传功能，支持图片与 MP4／WebM 视频。图片按图床配置处理，视频原样存储；共用现有本地或 S3 存储配置。

| 方法 | 路径               | 说明                                  | 需要认证 |
| ---- | ------------------ | ------------------------------------- | -------- |
| POST | `/api/admin/upload`  | 上传图片                              | 是       |

### 9.1 上传图片或视频

**POST** `/api/admin/upload`

**请求格式：** `multipart/form-data`

**请求参数（Form Data）：**

| 字段   | 类型   | 必填 | 说明                               |
| ------ | ------ | ---- | ---------------------------------- |
| `file` | `File` | 是   | 图片或视频文件                     |

**文件约束：**

- 图片：系统支持 `jpg`、`jpeg`、`png`、`gif`、`webp`，实际允许格式由 `upload_allowed_types` 配置控制，大小由 `upload_max_size` 控制（默认 5MB）；按配置压缩、加水印。
- 视频：`mp4`、`webm`，大小由 `upload_video_max_size` 控制（默认 100MB，可调整）；检查内容类型与扩展名一致，不压缩、不加图片水印、不转码。
- 请求体上限为当前图片／视频较大上限再加 1MB multipart 开销；实际读取按各自文件上限控制，空文件与超限文件返回错误。
- `width`、`height` 对视频返回 0；`format` 返回 `mp4` 或 `webm`，`url` 形如 `/uploads/<uuid>.mp4` 或配置的 S3 URL。
- 前端上传超时 120 秒。前端每次提交先读取最新上传规则，后端始终独立校验。

**响应字段（`data`）：**

| 字段            | 类型     | 说明                                                              |
| --------------- | -------- | ----------------------------------------------------------------- |
| `url`           | `string` | 媒体访问 URL（形如 `/uploads/<uuid>.<ext>`）                      |
| `original_name` | `string` | 上传时的原始文件名                                                |
| `size`          | `number` | 文件大小（字节）                                                  |
| `format`        | `string` | 文件格式（即扩展名，如 `png`）                                    |
| `width`         | `number` | 实际输出图片宽度（像素），支持 JPEG/PNG/GIF/WebP；解码失败时为 0 |
| `height`        | `number` | 图片高度（像素）；解析规则同 `width`                              |

**响应示例：**

```json
{
  "code": 0,
  "message": "上传成功",
  "data": {
    "url": "/uploads/abc123-uuid.png",
    "original_name": "screenshot.png",
    "size": 102400,
    "format": "png",
    "width": 1200,
    "height": 630
  }
}
```

> 压缩关闭且不加水印时按原文件存储。开启压缩后按 `image_compress_format` 选择原格式、JPEG、PNG、WebP，并执行最大尺寸限制；水印在编码前应用。输出扩展名和 `format` 对应真实编码。WebP/JPEG 采用质量参数，WebP 支持透明度。无法解码或编码时保持原文件并记录日志。

### 9.2 图床处理配置

`GET /api/admin/image-config` 获取配置（缺失项使用默认值），`PUT /api/admin/image-config` 更新已知键；均需要管理员登录，请求和响应的配置值均为字符串。

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `image_compress_enabled` | `"false"` | 是否启用压缩和格式转换 |
| `image_compress_format` | `"original"` | `original`（兼容空字符串）、`jpeg`、`png`、`webp` |
| `image_compress_quality` | `"80"` | 1–100，适用于 JPEG/WebP |
| `image_compress_max_width` | `"1920"` | 最大宽度，按比例缩小，不放大小图 |
| `image_compress_max_height` | `"1080"` | 最大高度，按比例缩小 |

例如 `{"image_compress_enabled":"true","image_compress_format":"webp","image_compress_quality":"80"}`。存储类型和水印配置沿用同一接口。修改配置仅作用于后续上传，不批量转换历史文件。

---

## 10. 备份与恢复模块

> 提供基于 Web 的一键备份下载和文件上传恢复功能，用于服务器迁移和灾难恢复。无需 `mongodump`，直接通过 Go MongoDB 驱动导出/导入数据。

### 10.1 路由

| 方法 | 路径                           | 说明               | 需要认证 |
| ---- | ------------------------------ | ------------------ | -------- |
| GET  | `/api/admin/backup/status`     | 获取备份状态信息   | 是       |
| POST | `/api/admin/backup/create`     | 创建备份（下载）   | 是       |
| POST | `/api/admin/backup/restore`    | 恢复备份（上传）   | 是       |

### 10.2 获取备份状态

**GET** `/api/admin/backup/status`

**请求参数：** 无

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "storage_type": "local",
    "upload_dir": "/app/uploads",
    "collections": [
      "users", "articles", "categories", "tags", "comments",
      "site_config", "nav_menus", "media",
      "pipelines", "pipeline_logs",
      "statistics_daily", "access_logs", "login_logs"
    ]
  }
}
```

### 10.3 创建备份

**POST** `/api/admin/backup/create`

**请求参数（Body - JSON）：**

| 字段                | 类型      | 必填 | 说明                                                   |
| ------------------- | --------- | ---- | ------------------------------------------------------ |
| `include_uploads`   | `boolean` | 否   | 是否包含上传文件，默认 `true`                          |
| `include_analytics` | `boolean` | 否   | 是否包含分析数据（访客统计、访问日志、登录日志），默认 `true` |

**请求示例：**

```json
{
  "include_uploads": true,
  "include_analytics": true
}
```

**响应：** 二进制流（`application/gzip`），直接触发浏览器下载。

**响应头：**

| 头部                  | 值                                              | 说明             |
| --------------------- | ----------------------------------------------- | ---------------- |
| `Content-Type`        | `application/gzip`                              | gzip 归档文件    |
| `Content-Disposition` | `attachment; filename=gulu-blog-backup-*.tar.gz` | 下载文件名       |

**备份文件结构（`.tar.gz`）：**

```
gulu-blog-backup-20260607_143000.tar.gz
├── backup.json          # 清单文件（版本、时间戳、集合列表）
├── data/                # 数据库集合导出
│   ├── users.json
│   ├── articles.json
│   ├── categories.json
│   ├── tags.json
│   ├── comments.json
│   ├── site_config.json
│   ├── nav_menus.json
│   ├── media.json
│   ├── pipelines.json
│   ├── pipeline_logs.json
│   ├── statistics_daily.json  （可选）
│   ├── access_logs.json       （可选）
│   └── login_logs.json        （可选）
└── files/               # 上传文件（可选，仅本地存储）
    └── <uploaded files>
```

**`backup.json` 清单格式：**

```json
{
  "version": "1.0",
  "timestamp": "2026-06-07T14:30:00Z",
  "collections": ["users", "articles", "categories", "..."],
  "include_files": true,
  "storage_type": "local",
  "file_count": 42
}
```

> 使用 S3 存储时，上传文件不会包含在备份中（已安全存储在对象存储中），备份仅包含数据库数据。

### 10.4 恢复备份

**POST** `/api/admin/backup/restore`

**请求格式：** `multipart/form-data`

**请求参数：**

| 参数   | 类型   | 必填 | 说明                                                              |
| ------ | ------ | ---- | ----------------------------------------------------------------- |
| `file` | `File` | 是   | `.tar.gz` 备份文件                                                |

**查询参数：**

| 参数   | 类型     | 必填 | 说明                                                  |
| ------ | -------- | ---- | ----------------------------------------------------- |
| `mode` | `string` | 否   | 恢复模式：`merge`（默认，合并）、`replace`（替换）    |

**恢复模式说明：**

| 模式      | 行为                                                         |
| --------- | ------------------------------------------------------------ |
| `merge`   | 保留现有数据，跳过重复记录（基于 `_id` 唯一索引），安全     |
| `replace` | 先清空集合再导入，会覆盖现有数据，**不可撤销**              |

**响应示例：**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "collections_restored": 13,
    "documents_restored": 1250,
    "files_restored": 42,
    "errors": []
  }
}
```

| 字段                   | 类型       | 说明                         |
| ---------------------- | ---------- | ---------------------------- |
| `collections_restored` | `number`   | 恢复的集合数量               |
| `documents_restored`   | `number`   | 恢复的文档总数               |
| `files_restored`       | `number`   | 恢复的文件数量               |
| `errors`               | `string[]` | 恢复过程中的错误信息（如有） |

---

## 附录：路由汇总

| 模块         | 方法   | 路径                                     | 说明                          | 认证 |
| ------------ | ------ | ---------------------------------------- | ----------------------------- | ---- |
| 认证         | POST   | `/api/auth/login`                          | 管理员登录                    | 否   |
| 认证         | POST   | `/api/auth/logout`                         | 退出登录                      | 是   |
| 认证         | POST   | `/api/auth/refresh`                        | 刷新 Token                    | 否   |
| 文章（前台） | GET    | `/api/articles`                            | 文章列表                      | 否   |
| 文章（前台） | GET    | `/api/articles/:slug`                      | 文章详情                      | 否   |
| 文章（前台） | POST   | `/api/articles/:slug/like`                 | 点赞 / 取消点赞               | 否   |
| 文章（后台） | GET    | `/api/admin/articles`                      | 文章管理列表                  | 是   |
| 文章（后台） | POST   | `/api/admin/articles`                      | 创建文章                      | 是   |
| 文章（后台） | PUT    | `/api/admin/articles/:id`                  | 更新文章                      | 是   |
| 文章（后台） | DELETE | `/api/admin/articles/:id`                  | 删除文章（软删除）            | 是   |
| 文章（后台） | PUT    | `/api/admin/articles/:id/status`           | 更新文章状态                  | 是   |
| 分类（前台） | GET    | `/api/categories`                          | 分类列表                      | 否   |
| 分类（后台） | GET    | `/api/admin/categories`                    | 分类管理列表                  | 是   |
| 分类（后台） | POST   | `/api/admin/categories`                    | 创建分类                      | 是   |
| 分类（后台） | PUT    | `/api/admin/categories/:id`                | 更新分类                      | 是   |
| 分类（后台） | DELETE | `/api/admin/categories/:id`                | 删除分类                      | 是   |
| 标签（前台） | GET    | `/api/tags`                                | 标签列表                      | 否   |
| 标签（后台） | GET    | `/api/admin/tags`                          | 标签管理列表                  | 是   |
| 标签（后台） | POST   | `/api/admin/tags`                          | 创建标签                      | 是   |
| 标签（后台） | PUT    | `/api/admin/tags/:id`                      | 更新标签                      | 是   |
| 标签（后台） | DELETE | `/api/admin/tags/:id`                      | 删除标签                      | 是   |
| 评论（前台） | GET    | `/api/comments?article_id=<id>`            | 获取文章评论列表              | 否   |
| 评论（前台） | POST   | `/api/comments`                            | 提交评论                      | 否   |
| 评论（后台） | GET    | `/api/admin/comments`                      | 评论管理列表                  | 是   |
| 评论（后台） | PUT    | `/api/admin/comments/:id/status`           | 审核评论                      | 是   |
| 评论（后台） | DELETE | `/api/admin/comments/:id`                  | 删除评论                      | 是   |
| 评论（后台） | POST   | `/api/admin/comments/:id/reply`            | 管理员回复评论                | 是   |
| 统计（前台） | POST   | `/api/stats/action`                        | 埋点上报                      | 否   |
| 统计（后台） | GET    | `/api/admin/stats/trend`                   | PV/UV 趋势数据                | 是   |
| 统计（后台） | GET    | `/api/admin/stats/hot-articles`            | 热门文章排行                  | 是   |
| 统计（后台） | GET    | `/api/admin/stats/source`                  | 访问来源统计                  | 是   |
| 站点配置（前台） | GET  | `/api/site-config`                         | 获取站点公开配置              | 否   |
| 站点配置（后台） | GET  | `/api/admin/site-config`                   | 获取完整站点配置              | 是   |
| 站点配置（后台） | PUT  | `/api/admin/site-config`                   | 更新站点配置                  | 是   |
| 文件上传     | POST   | `/api/admin/upload`                        | 上传图片                      | 是   |
| 备份与恢复   | GET    | `/api/admin/backup/status`                 | 获取备份状态                  | 是   |
| 备份与恢复   | POST   | `/api/admin/backup/create`                 | 创建备份（下载 tar.gz）       | 是   |
| 备份与恢复   | POST   | `/api/admin/backup/restore`                | 恢复备份（上传 tar.gz）       | 是   |


## 专栏与系列文章

新增接口沿用 `{code,message,data}`。分页数据为 `{list,total,page,page_size}`，空列表为 `[]`。管理员接口使用现有 Cookie 鉴权和限流。非法输入 400、不可见对象 404、重复 Slug 或过期目录版本 409。

| 方法与路径 | 用途 |
| --- | --- |
| `GET /api/columns` | 公开专栏分页，支持 `page,page_size,keyword,kind` |
| `GET /api/columns/:slug` | 公开专栏信息及有效文章数 |
| `GET /api/columns/:slug/articles` | 公开目录，前台每页 30 条 |
| `GET /api/columns/:slug/articles/:articleID/navigation` | 当前公开位置、总数、所在目录页及前后篇 |
| `GET /api/articles/:slug/columns` | 文章所属公开专栏，兼容旧 ObjectID 标识 |
| `GET/POST /api/admin/columns` | 管理分页／创建；列表另支持 `kind,status` |
| `GET/PUT/DELETE /api/admin/columns/:id` | 详情／保存元数据／删除专栏 |
| `GET /api/admin/columns/:id/articles` | 后台目录及完整 `article_ids`、`revision` |
| `PUT /api/admin/columns/:id/articles` | 条件替换完整目录 |
| `PUT/DELETE /api/admin/columns/:id/articles/:articleID` | 幂等追加／移除成员 |
| `GET /api/admin/articles/:id/columns` | 全部归属，包含草稿专栏 |

创建输入示例：

```json
{"name":"Go 博客实践","slug":"go-blog","cover":"","summary":"从开发到部署，循序搭建 Go 博客","description":"从开发到部署的系列记录","kind":"tutorial","status":"draft","progress":"ongoing","is_top":false,"sort_order":0}
```

Slug 留空生成 UUID，允许英文字母、数字、`-` 和 `_`，创建后禁止修改；不带目录字段的元数据更新保留原目录。名称 1–120 个字符，独立纯文本摘要 `summary` 最多 200 个字符，介绍最多 4000 个字符，Slug 最多 128 个字符，封面地址最多 2048 字节。

目录更新示例：

```json
{"article_ids":["507f1f77bcf86cd799439011","507f1f77bcf86cd799439012"],"revision":3}
```

显式 `[]` 清空目录，省略或 `null` 拒绝；重复 ID 拒绝。原有失效 ID 可保留或移除，不允许新加入已删除／不存在的文章。版本只随目录变化，元数据响应不能用来覆盖本地目录版本。

公共目录条目为 `id,title,slug,cover,is_encrypted,position`，不返回正文、摘要、密码或原始收录数组。导航返回 `column,position,total,directory_page,prev_article,next_article`，边界相邻篇为 `null`。

旧文章创建／更新 payload 不增加专栏字段。未调用关系接口就不改变归属，自动保存同样如此；新建文章返回真实非零 ID。后台编辑接口的 `content` 仍为 Markdown 原文。

创建请求另支持 `article_ids: string[]` 和 `description_format: "markdown" | "text"`。省略目录为 `[]`，省略格式默认 `markdown`；全部初始文章通过存在性和去重检查后，元数据与顺序一次插入，初始 `revision=1`。不存在／删除／重复／非法 ID 会拒绝整个创建。创建响应使用本次插入快照，不在成功写入后另做详情查询。

元数据更新可显式提交 `description_format`；旧请求省略则保留原格式。公开／后台响应返回该字段，旧记录缺字段按 `text` 返回。`description` 为相应格式的原文，最多 4000 字符；前台 Markdown 使用既有禁用原始 HTML 的渲染器。卡片、SEO 和结构化描述只使用独立纯文本字段 `summary`，不再截取 `description`。创建省略 `summary` 时为空；更新省略时保留原值，显式传空字符串或纯空白清空；保存时去掉首尾空白并校验最多 200 个 Unicode 字符。公开与后台响应均返回 `summary`，历史记录缺字段时返回空字符串；摘要不参与目录版本变更。

创建与元数据更新支持 `is_top: boolean`；创建省略时为 `false`，更新省略保留原值。公开／后台响应返回该字段，历史记录缺字段按未置顶处理。列表按 `is_top` 降序、`pinned_at` 降序、`sort_order` 升序、`created_at` 降序、`_id` 升序排序，分页前归一化缺失的置顶标记，保证旧记录与显式未置顶记录按相同规则排序。后台「存草稿」提交 `status=draft`，「发布」提交 `status=published`；置顶不改变公开权限或目录版本。`move_to_top: true` 刷新置顶时间并置顶；若同时传 `is_top: false` 则拒绝。重复提交 `is_top: true` 或普通编辑保留原置顶时间，取消置顶清除该时间。

编辑器统一保存使用 `PUT /api/admin/columns/:id`：在元数据和 `status` 之外同时提交完整 `article_ids: string[]` 与 `revision: number`。先校验全部字段、目录成员及版本，再对单个文档原子写入，任何校验失败或版本冲突都不保存元数据／发布状态／目录。目录有变更才递增版本，响应返回该次保存快照中的 revision；仅改元数据不递增目录版本。明确的空数组可清空目录，缺失目录时不得提交 revision。旧目录接口仍保留给独立收录操作，专栏编辑页不再分开调用它。


## 接口公开边界审查

本轮按路由、服务查询条件及响应 DTO 做静态审查，未启动服务、运行测试或探测线上接口。已补充回归用例，但不将未运行用例视为验收通过。

| 接口范围 | 边界与本轮处理 |
| --- | --- |
| `/api/site-config` | 已改为公开白名单查询和响应投影，未知配置默认私有。 |
| `/api/articles`、文章详情／密码验证 | 草稿、隐藏、删除过滤继续生效；密码文章的正文、摘要不参与匿名搜索，公开列表摘要清空。仅有密码哈希但缺少加密标志的历史记录也按密码文章保护；后台仍可读取完整摘要。 |
| `/api/comments` | 读取与提交都校验所属文章的公开状态和密码；公开响应排除邮箱，提交仅返回 id；前端解锁后加载评论，切换文章时清除凭据并忽略旧响应。 |
| `/api/columns` 及公开目录／阅读导航 | 只返回已发布专栏及公开文章，目录投影不含正文、密码哈希或访客指纹；历史加密标志按密码存在性兼容。 |
| 分类、标签、导航、捐赠 | 现有响应为面向公开展示的字段；文章计数使用公开过滤，捐赠列表受展示开关约束。未发现与配置接口相同的匿名全量密钥出口。 |
| `/api/stats/pageview`、`/api/health` | 埋点只返回接收结果，不提供日志读取；健康检查只返回状态，不回显数据库连接凭据或原始连接错误。 |
| `/api/admin/*` | 配置、图床、备份、统计、日志和管理接口均挂在 Auth 路由组下；撤销状态读取失败不放行。 |
| `/api/auth/*` | HTTPS Cookie 设置 Secure；退出撤销当前访问令牌和刷新令牌。 |
| `/sitemap.xml`、`/robots.txt` | 只使用公开站点地址及已发布、未隐藏、未删除内容的链接，不导出正文或私密配置。 |
| `/uploads/*` | Gin 原有 Static 已禁止目录列表，不属于本次新增发现的目录枚举漏洞。已知文件 URL 仍是公开资源，不能把静态图片托管等同于加密附件访问控制。 |

所有 `/api/` 响应增加 `Cache-Control: no-store`，包括解锁后的正文和管理员下载；历史 CDN／代理缓存不会因此自动清除，部署时需另行处理。文章密码评论访问协议涉及前后端配套更新，本轮应同时部署前后端。源码修复不会自动撤销此前已泄露的第三方凭据。


## 流水线事件与执行边界（2026-10-19 更新）

已有事件名保持不变。创建／更新流水线时校验触发事件，未知事件返回参数错误。

| 事件 | 触发条件与数据 |
| --- | --- |
| `column.create.before/after` | 创建专栏；包含名称、独立摘要、介绍、状态、置顶及目录 ID。创建前可修改元信息，目录 ID 不可由脚本修改。 |
| `column.update.before/after` | 编辑专栏、存草稿、发布、置顶／取消置顶、移到最前。包含 `id`、`previous` 快照；完成后包含实际元信息与 `move_to_top`。完整目录保存时包含 `article_ids`。 |
| `column.status.before/after` | 专栏发布状态发生变化，或直接创建已发布专栏。直接创建时 `previous.status` 为空字符串；更新时为操作前状态。只检查／通知，不回写脚本修改。 |
| `column.directory.before/after` | 完整目录替换、单篇加入／移出；`action` 为 `replace`、`add` 或 `remove`。替换包含 `article_ids`，加入／移出包含 `article_id`。已读取快照与请求相同的重复操作不触发。统一编辑保存和独立目录接口均接入。 |
| `column.delete.before/after` | 删除专栏，携带删除前快照。 |
| `article.status.before/after` | 保留原事件，新增 `is_top`、`move_to_top`、`previous.status`、`previous.is_top`。对应文章列表状态／置顶接口；编辑器保存仍使用 `article.update`。 |
| `login.failed` | 登录认证／登录服务失败；包含 `username`、`ip`、`user_agent`、`success: false`、`reason: authentication_failed`。请求参数格式错误和前置流水线拦截不触发此事件。 |
| `login.before/after` | 保留原事件并补充 IP、User-Agent；`login.after` 表示成功，新增 `success: true`。不提供密码或会话令牌。 |
| `nav_menu.create/update/delete.before/after` | 原有菜单事件补入前端选项；保留原有事件名。 |

事件规则：

- `before` 同步执行，`abort("原因")` 立即停止当前脚本并拦截操作。异常／超时延续旧策略：记日志、跳过该脚本，继续后续流水线及原操作；业务校验仍然执行。需要拒绝操作时应显式调用 `abort`。
- 文章、分类、标签、菜单的创建／更新前置事件会应用修改后的业务字段并重新校验；专栏创建／更新只应用元信息，路由 ID、目录 ID 与 `revision` 不可由脚本覆盖。目录保存继续执行原有版本校验和原子更新。
- 评论创建只允许修改 `content`、`nickname`；审批允许修改 `status`，回复允许修改 `reply`。文章访问校验、评论关联和回复目标保持原有服务校验。
- 登录、媒体、删除、文章状态、专栏状态及目录前置事件只用于检查／拦截，修改数据不会回写请求。前置事件直接修改 `event.data` 即可；也兼容脚本最后返回 `{data: ...}` 的对象形式，`data` 必须为对象。脚本使用独立数据副本，执行失败不会留下半完成修改。
- `after` 仅在对应服务操作成功后异步执行；不同事件间没有全局顺序保证。一次专栏保存可能同时触发 update、status、directory，可按通知用途选择订阅，避免重复通知。
- `previous` 为操作前读取的快照，并非跨多个请求的事务快照。专栏目录初始创建由 create 事件表示；纯元信息更新的 after 事件不附带推测的当前目录。后台定时发布任务仍未接入文章流水线事件。

数据与运行边界：

- `blog.getColumn(id)` 返回后台专栏元信息及 `article_ids`。原有 `getArticle/getCategory/getTag/getComment` 继续用于管理员脚本，不能视为公开接口；文章草稿和正文仍属于管理员可读取的数据。
- `blog.getSiteConfig()` 改为与公开站点配置相同的白名单，不再返回 S3 密钥、百度推送令牌及后台配置。依赖这些私有字段的旧脚本需要调整。
- 系统事件与结构化日志递归剔除密码、密钥、鉴权令牌、Cookie、邮箱等敏感字段；公开百度统计标识保留。原始请求的文章访问密码仍按原业务保存，不交给脚本。
- 此改动不会清理历史数据库日志，也不会识别脚本硬编码或自由文本中的所有敏感内容。历史日志及已有脚本需按其实际内容检查；不要把密钥硬编码到脚本或输出到 console。
- HTTP 请求绑定执行上下文，流水线超时／取消后请求取消。单次 HTTP 仍有 10 秒上限，响应体最多 1 MiB；JSON `null`、数组及非 JSON 响应以 `body` 字符串返回，对象响应保留原字段和 `status_code`。
- 脚本输出最多 1 MiB；输入／输出日志及 console 各最多约 50 KB（含截断标记），错误信息最多约 5 KB。console 在执行期间限制累计大小，截断保留 UTF-8 字符边界。请求取消后的日志写入使用独立的 3 秒超时。

`POST /api/admin/pipelines/test` 新增 `mock_data` 与 `timeout`（秒，1–60，默认 10），请求体最多 2 MiB。试运行提供与正式运行相同的 `blog` 方法，但只读取模拟数据，不访问数据库、不发送 HTTP 请求、不保存执行日志。缺失记录返回 `null`；缺失 HTTP 模拟返回包含 `error` 和 `mock: true` 的对象。

```json
{
  "trigger": "column.update.before",
  "timeout": 10,
  "code": "event.data.summary = '新的独立摘要'; console.log(blog.getColumn(event.data.id).name);",
  "test_data": {"id": "000000000000000000000001", "name": "示例专栏", "summary": "旧摘要"},
  "mock_data": {
    "columns": {"000000000000000000000001": {"name": "示例专栏", "article_ids": []}},
    "articles": {},
    "categories": {},
    "tags": {},
    "comments": {},
    "site_config": {"site_name": "示例站点"},
    "http": {"POST https://example.com/notify": {"status_code": 200, "body": "ok"}}
  }
}
```

前后端需同时更新。新增回归测试源码 `server/internal/service/pipeline_boundary_test.go` 覆盖凭据隔离、数据副本、模拟接口、中止、取消及 HTTP 响应边界；遵循本次要求，未运行构建、测试或浏览器验证。

## AI 创作接口

均位于 `/api/admin/ai`，沿用 HttpOnly Cookie 管理员认证及管理员 Origin 检查。

| 方法与路径 | 作用 |
| --- | --- |
| `GET /config` | 脱敏配置，返回 revision、enabled、default_model_id、models |
| `PUT /config` | 原子保存配置；携带当前 revision，过期返回 409 |
| `GET /models` | 创作可选模型 id、name、model 和默认项，不含凭据／API 地址 |
| `POST /test` | 测试保存或待保存的模型配置，不自动保存；每分钟最多 5 次 |
| `POST /outline` | 大纲协商流 |
| `POST /generate` | 已确认大纲的正文生成流 |

配置模型字段：`id`、`name`、`protocol`（`openai-compatible`）、`base_url`、`model`、`enabled`；读取另有 `has_api_key` 与 `api_key_mask`。写入可选 `api_key`，省略保留，`clear_api_key:true` 清除，两者不能同时提交。读取字段不能原样回写；前端需剔除两个脱敏字段。测试提交一份相同的模型写入对象，可用 ID 复用原有密钥。

两个流接口的请求：`request_id`、`model_id`、`mode`（`append`／`rewrite`）、`source`、`outline`、`instruction`、`messages`。messages 只接受 `{role:'user'|'assistant',content:string}`；generate 要求非空 outline，outline 接口允许初次为空。正文 50,000、补充意见 10,000、大纲 10,000 字符；历史最多 20 条、合计 30,000 字符，按 Unicode code point 计数，不静默截断。

成功流使用 `text/event-stream`，事件为 start、delta、done、error；data 为 JSON，均含 type 和 request_id，delta 含 text，done 含 finish_reason，error 含 code 和 message。心跳为注释；无 done 的断开表示中断。开始流之前返回统一 JSON HTTP 错误，开始之后返回 error 事件。浏览器取消连接会取消上游模型请求，不进行自动重试；只在流建立前的 HTTP 401 允许单次共享登录刷新。

后端对同一管理员最多执行一个创作请求；配置测试不占创作租约。大纲和正文输出上限为 4,096／8,192 tokens，目标字数仅作为提示。DeepSeek 预设依据 [官方接入说明](https://api-docs.deepseek.com/)，不保证所有兼容服务支持完全相同的模型参数。

### AI 文档编辑对话

`POST /api/admin/ai/chat`：管理员鉴权与 Origin 检查，响应 `text/event-stream`，头 `x-vercel-ai-ui-message-stream: v1`。无额外 Node 服务。

请求字段：`action` 为 `message|approve|reject`，`sessionID`、`articleKey`、`requestID`、`modelID`，`document: {title,summary,content}`，`instruction`（message 必填），`approvalID`（approve/reject 必填），`selection` 可为 `null` 或 `{from,to,text}`（用户选区，UTF-16 坐标，服务端核对原文）。客户端不提交可信 assistant/tool 历史。

标准流事件包括 start、text-start/delta/end、tool-input-available、tool-output-available、error、finish，最终 `data: [DONE]`。自定义 transient 事件：`data-ai-proposal` 返回 requestID、approvalID、toolCallID、documentHash、proposal（summary、edits）；`data-ai-edit` 返回 requestID、toolCallID、editID、field、stage（start/delta/end/error）、text、edit（start）和 documentHash（start）；`data-ai-status` 返回执行进度；`data-ai-complete` 以 requestID 标记当前请求已完整结束，缺失时客户端不能将连接 EOF 当成成功。聊天 text 只承载简短说明；正文片段仅走编辑数据事件。

编辑项：`{id,field,action,oldText,instruction}`；field 为 title/summary/content，action 为 replace/insert_before/insert_after/append/replace_field。局部目标要求唯一精确匹配，不接受模型字符偏移。整字段改写在审批卡明确展示。待确认操作绑定当前文档指纹和模型配置版本，15 分钟后过期，原子消费且不可重放。

保留 `/api/admin/ai/outline` 与 `/generate` 作为旧兼容入口；新文章 UI 只使用 `/chat`。配置、模型列表和测试连接接口保持原有契约。编辑流不写服务器文章，不自动发布；真实模型及协议运行验证尚未执行。

### 模型输出额度与截断续写补充

模型配置输入与输出增加 `max_output_tokens`；未配置时有效值 8192，显式设置必须为 256–262144 的整数。PUT 配置省略此字段时保留既有值；连接测试仍使用小额度。正文请求传 `max_tokens=配置值`，对话不超过 4096 与配置值中的较小者。

`POST /api/admin/ai/chat` action 增加 `continue`，携带 `continuationID`，仍需同一 sessionID、articleKey、modelID 与当前 document。只有服务商 finish_reason=length 且有有效文本时产生 `data-ai-edit.stage=pause` 与 transient `data-ai-continuation`：`{requestID,id,toolCallID,edits:[{edit,from,to}],expectedFields}`。from/to 为应用依据已批准范围计算的 UTF-16 坐标，不是模型提供的偏移；第一项是断点追加范围，后续项仍为原批准操作。

续写凭据 15 分钟有效，配置版本及相关字段内容一致才可原子消费；重放、过期、换模型、相关字段变化则拒绝。消费后仅流式追加缺失部分，下一次截断发新 ID；完成后关闭原工具回合。其他字段变化不扩大续写范围。此协议不执行服务器文章保存／发布。

### 管理端上传规则

`GET /api/admin/upload-policy`，需要管理员认证。只返回上传限制，不返回存储配置或凭据。

```json
{
  "code": 0,
  "data": {
    "image_max_size": 5242880,
    "video_max_size": 104857600,
    "image_formats": ["jpg", "jpeg", "png", "gif", "webp"]
  }
}
```

大小均为字节，反映当前保存的配置；响应禁止缓存。
