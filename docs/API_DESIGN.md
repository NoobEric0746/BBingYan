# API Design

## Current Implementation Note

本文档描述的是目标接口方案。

当前代码中已落地的是“最小联调版”接口子集：

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `GET /api/v1/me`
- `POST /api/v1/posts`
- `GET /api/v1/posts`

当前实现与目标方案的差异：

- 认证 token 目前为简化版随机 token，尚未切换为正式 JWT
- 尚未实现 refresh token
- 尚未接入 Redis 会话管理
- 尚未接入数据库持久化
- 帖子接口目前为最小字段集，用于前后端联调

## Base Convention

- Base path：`/api/v1`
- Response format：JSON
- Time format：RFC3339
- Auth mode：`Authorization: Bearer <access_token>`

## Unified Response Structure

### Success

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

### Pagination Success

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "items": [],
    "page": 1,
    "page_size": 20,
    "total": 100
  }
}
```

### Error

```json
{
  "code": 40001,
  "message": "invalid params",
  "error": {
    "field": "title",
    "reason": "required"
  }
}
```

## Status Code Convention

- `200 OK`：查询、更新成功
- `201 Created`：创建成功
- `400 Bad Request`：参数错误
- `401 Unauthorized`：未登录或 token 无效
- `403 Forbidden`：无权限
- `404 Not Found`：资源不存在
- `409 Conflict`：资源冲突，如用户名重复
- `422 Unprocessable Entity`：业务校验失败
- `500 Internal Server Error`：服务内部错误

## Auth Module

### 1. Register

- `POST /auth/register`
- Auth：No

请求体：

```json
{
  "username": "alice",
  "email": "alice@example.com",
  "password": "12345678"
}
```

成功响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 1,
    "username": "alice",
    "email": "alice@example.com",
    "role": "user",
    "status": "active"
  }
}
```

校验规则：
- `username`：3-32 字符，字母数字下划线
- `email`：合法邮箱格式
- `password`：最少 8 位

### 2. Login

- `POST /auth/login`
- Auth：No

请求体：

```json
{
  "account": "alice",
  "password": "12345678"
}
```

成功响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "access_token": "<token>",
    "token_type": "Bearer",
    "user": {
      "id": 1,
      "username": "alice",
      "role": "user",
      "status": "active",
      "avatar_url": null
    }
  }
}
```

说明：
- `account` 支持用户名或邮箱登录
- 当前实现返回 access token 与用户信息
- 目标方案仍建议后续升级为 access/refresh 双令牌

### 3. Refresh Token

- `POST /auth/refresh`
- Auth：No

请求体：

```json
{
  "refresh_token": "<jwt>"
}
```

成功响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "access_token": "<new-jwt>",
    "refresh_token": "<new-jwt>",
    "expires_in": 7200
  }
}
```

### 4. Logout

- `POST /auth/logout`
- Auth：Yes

请求体：

```json
{
  "refresh_token": "<jwt>"
}
```

说明：
- 服务端将 refresh token 从 Redis 白名单移除或加入黑名单

## Current User Module

### 1. Get Current User

- `GET /me`
- Auth：Yes

成功响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 1,
    "username": "alice",
    "email": "alice@example.com",
    "role": "user",
    "status": "active",
    "bio": "hello",
    "avatar_url": "/uploads/avatar/a1.png",
    "created_at": "2026-05-31T10:00:00Z"
  }
}
```

### 2. Update Current User

- `PATCH /me`
- Auth：Yes

请求体：

```json
{
  "bio": "新的个人简介"
}
```

可更新字段：
- `bio`
- 后续可扩展 `email`、`password`

## Category Module

### 1. List Categories

- `GET /categories`
- Auth：No

查询参数：
- `enabled`：可选，前台默认只取启用分类

成功响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": [
    {
      "id": 1,
      "name": "公告",
      "slug": "notice",
      "description": "站务公告",
      "sort_order": 0,
      "is_enabled": true
    }
  ]
}
```

## Post Module

### 1. List Posts

- `GET /posts`
- Auth：No

查询参数：
- `page`
- `page_size`
- `keyword`
- `category_id`
- `tag`
- `status`：仅管理端允许指定任意状态，前台默认 `published`
- `sort`：`latest` / `hot` / `recent_reply`

成功响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "items": [
      {
        "id": 1,
        "title": "欢迎来到 BBingYan",
        "excerpt": "这是摘要",
        "status": "published",
        "view_count": 12,
        "reply_count": 3,
        "published_at": "2026-05-31T10:00:00Z",
        "category": {
          "id": 1,
          "name": "公告",
          "slug": "notice"
        },
        "author": {
          "id": 1,
          "username": "alice",
          "avatar_url": null
        },
        "tags": [
          {
            "id": 1,
            "name": "新人",
            "slug": "newbie"
          }
        ]
      }
    ],
    "page": 1,
    "page_size": 20,
    "total": 1
  }
}
```

### 2. Get Post Detail

- `GET /posts/:id`
- Auth：No

成功响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 1,
    "title": "欢迎来到 BBingYan",
    "content": "帖子正文",
    "excerpt": "这是摘要",
    "status": "published",
    "review_comment": null,
    "view_count": 12,
    "reply_count": 3,
    "published_at": "2026-05-31T10:00:00Z",
    "created_at": "2026-05-31T09:00:00Z",
    "updated_at": "2026-05-31T10:00:00Z",
    "category": {
      "id": 1,
      "name": "公告",
      "slug": "notice"
    },
    "author": {
      "id": 1,
      "username": "alice",
      "avatar_url": null,
      "bio": "hello"
    },
    "tags": [],
    "attachments": []
  }
}
```

### 3. Create Post

- `POST /posts`
- Auth：Yes

请求体：

```json
{
  "category_id": 1,
  "title": "我的第一篇帖子",
  "content": "正文内容",
  "tag_ids": [1, 2],
  "attachment_ids": [10],
  "submit_for_review": true
}
```

规则：
- 默认可先保存为 `draft`
- `submit_for_review=true` 时进入 `pending_review`
- 普通用户不可直接发布为 `published`

### 4. Update Post

- `PATCH /posts/:id`
- Auth：Yes

说明：
- 作者仅可编辑自己的草稿或未审核通过的可编辑帖子
- 管理员可用于后台维护，但推荐走审核接口处理状态变更

### 5. Delete Post

- `DELETE /posts/:id`
- Auth：Yes

说明：
- 首版采用软删除

## Reply Module

### 1. List Replies

- `GET /posts/:id/replies`
- Auth：No

查询参数：
- `page`
- `page_size`

### 2. Create Reply

- `POST /posts/:id/replies`
- Auth：Yes

请求体：

```json
{
  "parent_id": null,
  "content": "回复内容"
}
```

规则：
- 可支持楼中楼，通过 `parent_id` 标识父回复
- 若后续启用审核，普通回复可先进入 `pending_review`

## Upload Module

### 1. Upload Avatar

- `POST /uploads/avatar`
- Auth：Yes
- Content-Type：`multipart/form-data`

表单字段：
- `file`

成功响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": 100,
    "url": "/uploads/avatar/20260531_xxx.png",
    "mime_type": "image/png",
    "size_bytes": 102400
  }
}
```

### 2. Upload Post Attachment

- `POST /uploads/post-attachments`
- Auth：Yes
- Content-Type：`multipart/form-data`

用途：
- 先上传，后在 `POST /posts` 或 `PATCH /posts/:id` 中引用 `attachment_ids`

## Admin Module

所有 `/admin/*` 接口均要求：
- Auth：Yes
- Role：`admin`

### 1. Create Category

- `POST /admin/categories`

请求体：

```json
{
  "name": "问答",
  "slug": "qna",
  "description": "提问交流",
  "sort_order": 10,
  "is_enabled": true
}
```

### 2. Update Category

- `PATCH /admin/categories/:id`

### 3. Review Post List

- `GET /admin/posts/review`

查询参数：
- `page`
- `page_size`
- `status`：默认 `pending_review`
- `category_id`
- `keyword`

### 4. Approve Post

- `POST /admin/posts/:id/approve`

请求体：

```json
{
  "reason": "内容合规"
}
```

效果：
- 帖子状态切换为 `published`
- 写入 `audit_logs`
- 设置 `published_at`

### 5. Reject Post

- `POST /admin/posts/:id/reject`

请求体：

```json
{
  "reason": "内容不完整"
}
```

效果：
- 帖子状态切换为 `rejected`
- 写入 `audit_logs`

### 6. Hide Post

- `POST /admin/posts/:id/hide`

请求体：

```json
{
  "reason": "违规下架"
}
```

### 7. Ban User

- `POST /admin/users/:id/ban`

请求体：

```json
{
  "reason": "恶意刷屏"
}
```

### 8. Unban User

- `POST /admin/users/:id/unban`

### 9. Audit Logs

- `GET /admin/audit-logs`

查询参数：
- `page`
- `page_size`
- `target_type`
- `action`
- `operator_id`

## Error Code Suggestion

- `40001`：参数错误
- `40101`：未登录
- `40102`：token 已过期
- `40103`：token 类型错误
- `40301`：权限不足
- `40401`：用户不存在
- `40402`：帖子不存在
- `40403`：分类不存在
- `40901`：用户名已存在
- `40902`：邮箱已存在
- `42201`：帖子状态不允许当前操作
- `42202`：用户已被封禁

## Recommended Implementation Order

1. `GET /health`
2. `POST /auth/register`
3. `POST /auth/login`
4. `GET /categories`
5. `GET /posts`
6. `GET /posts/:id`
7. `POST /posts`
8. `POST /posts/:id/replies`
9. `GET /me`
10. `/admin/posts/review` 审核流