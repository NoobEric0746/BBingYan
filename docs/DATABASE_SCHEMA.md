# Core Database Schema

## 1. users
用户表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | bigserial | PK | 用户主键 |
| username | varchar(32) | unique, not null | 用户名 |
| email | varchar(128) | unique, not null | 邮箱 |
| password_hash | varchar(255) | not null | 密码哈希 |
| avatar_url | varchar(255) | null | 头像路径 |
| role | varchar(20) | not null, default 'user' | 角色：user/admin |
| status | varchar(20) | not null, default 'active' | 状态：active/banned/pending |
| bio | varchar(255) | null | 简介 |
| created_at | timestamptz | not null | 创建时间 |
| updated_at | timestamptz | not null | 更新时间 |
| deleted_at | timestamptz | null | 软删除 |

索引：
- unique(username)
- unique(email)
- index(role)
- index(status)

## 2. categories
论坛分类。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | bigserial | PK | 分类主键 |
| name | varchar(64) | unique, not null | 分类名 |
| slug | varchar(64) | unique, not null | URL 标识 |
| description | varchar(255) | null | 分类描述 |
| sort_order | int | not null, default 0 | 排序 |
| is_enabled | boolean | not null, default true | 是否启用 |
| created_at | timestamptz | not null | 创建时间 |
| updated_at | timestamptz | not null | 更新时间 |

## 3. posts
帖子表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | bigserial | PK | 帖子主键 |
| author_id | bigint | FK users(id), not null | 作者 |
| category_id | bigint | FK categories(id), not null | 分类 |
| title | varchar(160) | not null | 标题 |
| content | text | not null | 正文 |
| excerpt | varchar(255) | null | 摘要 |
| status | varchar(20) | not null, default 'draft' | draft/pending_review/published/rejected/hidden |
| review_comment | varchar(255) | null | 审核备注 |
| view_count | int | not null, default 0 | 浏览数 |
| reply_count | int | not null, default 0 | 回复数 |
| last_reply_at | timestamptz | null | 最后回复时间 |
| published_at | timestamptz | null | 发布时间 |
| created_at | timestamptz | not null | 创建时间 |
| updated_at | timestamptz | not null | 更新时间 |
| deleted_at | timestamptz | null | 软删除 |

索引：
- index(author_id)
- index(category_id)
- index(status)
- index(created_at desc)
- index(published_at desc)
- index(last_reply_at desc)

## 4. replies
回复表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | bigserial | PK | 回复主键 |
| post_id | bigint | FK posts(id), not null | 所属帖子 |
| author_id | bigint | FK users(id), not null | 作者 |
| parent_id | bigint | FK replies(id), null | 父回复，支持楼中楼 |
| content | text | not null | 回复内容 |
| status | varchar(20) | not null, default 'published' | published/hidden/pending_review |
| created_at | timestamptz | not null | 创建时间 |
| updated_at | timestamptz | not null | 更新时间 |
| deleted_at | timestamptz | null | 软删除 |

索引：
- index(post_id, created_at)
- index(author_id)
- index(parent_id)
- index(status)

## 5. tags
标签表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | bigserial | PK | 标签主键 |
| name | varchar(32) | unique, not null | 标签名 |
| slug | varchar(32) | unique, not null | URL 标识 |
| created_at | timestamptz | not null | 创建时间 |
| updated_at | timestamptz | not null | 更新时间 |

## 6. post_tags
帖子标签关联表。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| post_id | bigint | FK posts(id), PK | 帖子 |
| tag_id | bigint | FK tags(id), PK | 标签 |
| created_at | timestamptz | not null | 创建时间 |

## 7. attachments
附件表，用于头像或帖子附件。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | bigserial | PK | 附件主键 |
| owner_id | bigint | FK users(id), not null | 上传者 |
| post_id | bigint | FK posts(id), null | 关联帖子 |
| kind | varchar(20) | not null | avatar/post_image/post_file |
| storage_path | varchar(255) | not null | 本地存储路径 |
| original_name | varchar(255) | not null | 原始文件名 |
| mime_type | varchar(100) | not null | MIME |
| size_bytes | bigint | not null | 文件大小 |
| created_at | timestamptz | not null | 创建时间 |

## 8. audit_logs
审核日志。

| 字段 | 类型 | 约束 | 说明 |
|---|---|---|---|
| id | bigserial | PK | 日志主键 |
| target_type | varchar(20) | not null | post/reply/user |
| target_id | bigint | not null | 目标 ID |
| action | varchar(20) | not null | approve/reject/hide/ban/unban |
| operator_id | bigint | FK users(id), not null | 操作管理员 |
| reason | varchar(255) | null | 原因 |
| created_at | timestamptz | not null | 创建时间 |

## Pagination Convention

统一采用：
- `page`
- `page_size`
- `total`

首版建议 `page_size` 默认 20，最大 100。

## Search Fields

首版搜索范围：
- `posts.title`
- `posts.content`
- `tags.name`
- 分类筛选 `category_id`
- 状态筛选 `status`
