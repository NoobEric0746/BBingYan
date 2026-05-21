# Auth & RBAC Plan

## JWT Strategy

采用双令牌策略：

- `access_token`：短期有效，建议 2 小时
- `refresh_token`：长期有效，建议 7 天

## JWT Claims

### access_token claims
- `sub`：用户 ID
- `username`：用户名
- `role`：用户角色
- `token_type`：`access`
- `exp`：过期时间
- `iat`：签发时间
- `jti`：令牌唯一 ID

### refresh_token claims
- `sub`
- `token_type`：`refresh`
- `exp`
- `iat`
- `jti`

## Refresh Token Storage

Redis 用途：
- 存储 refresh token 白名单或会话版本
- 登录退出时做 refresh token 失效
- 可扩展为黑名单、验证码、限流计数

键建议：
- `auth:refresh:{userId}:{jti}`
- `auth:blacklist:{jti}`

## Roles

### user
- 注册/登录
- 修改个人资料
- 上传头像
- 发帖
- 编辑自己未审核通过前的内容（可选）
- 回复帖子
- 查看公开帖子

### admin
继承 `user` 权限，并额外拥有：
- 管理分类
- 审核帖子
- 审核回复（如纳入）
- 隐藏/下架帖子
- 封禁/解封用户
- 查看审核日志

## User Status

- `active`：正常
- `pending`：待激活/待审核（可选）
- `banned`：封禁

## Post Status

- `draft`：草稿
- `pending_review`：待审核
- `published`：已发布
- `rejected`：已拒绝
- `hidden`：已隐藏/下架

## Authorization Middleware Layers

1. 解析 JWT
2. 校验 token 类型与过期时间
3. 加载当前用户上下文
4. 校验用户状态
5. 校验角色权限

## Suggested Protected Routes

### Authenticated
- `POST /api/v1/posts`
- `POST /api/v1/posts/:id/replies`
- `POST /api/v1/uploads/avatar`
- `GET /api/v1/me`
- `PATCH /api/v1/me`

### Admin Only
- `POST /api/v1/admin/categories`
- `PATCH /api/v1/admin/categories/:id`
- `GET /api/v1/admin/posts/review`
- `POST /api/v1/admin/posts/:id/approve`
- `POST /api/v1/admin/posts/:id/reject`
- `POST /api/v1/admin/posts/:id/hide`
- `POST /api/v1/admin/users/:id/ban`
- `POST /api/v1/admin/users/:id/unban`
- `GET /api/v1/admin/audit-logs`
