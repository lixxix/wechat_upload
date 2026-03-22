# 文章管理 API 文档

## 概述

本文档描述本地文章表的 CRUD API，与微信公众号的素材/草稿 API 无关。

## 认证

除列表接口外，所有接口需要在请求头中携带 JWT Token：

```
Authorization: Bearer <token>
```

## 基础响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": { ... }
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| code | int | 状态码，0 表示成功 |
| message | string | 状态信息 |
| data | object | 响应数据，失败时为 null |

## 错误码

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 20001 | 参数验证失败 |
| 20002 | 未授权访问 |
| 20003 | 创建文章失败 |
| 20004 | 无效的文章ID |
| 20005 | 获取文章失败 |
| 20006 | 文章不存在 |
| 20007 | 获取文章列表失败 |
| 20008 | 参数验证失败 |
| 20009 | 未授权访问 |
| 20010 | 获取文章失败 |
| 20011 | 文章不存在 |
| 20012 | 无权限修改此文章 |
| 20013 | 更新文章失败 |
| 20014 | 无效的文章ID |
| 20015 | 未授权访问 |
| 20016 | 获取文章失败 |
| 20017 | 文章不存在 |
| 20018 | 无权限删除此文章 |
| 20019 | 删除文章失败 |

---

## 接口列表

### 1. 创建文章

创建新的本地文章。

**请求**

```
POST /api/v1/articles
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**

```json
{
  "title": "文章标题",
  "author": "作者",
  "digest": "摘要",
  "content": "文章内容（Markdown）",
  "content_source_url": "原文链接",
  "thumb_media_id": "封面图ID",
  "show_cover_pic": 1,
  "url": "文章链接",
  "thumb_url": "封面图链接",
  "public": false
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| title | string | 是 | 文章标题 |
| author | string | 是 | 作者 |
| content | string | 是 | 文章内容（Markdown） |
| thumb_media_id | string | 是 | 封面图 ID |
| digest | string | 否 | 摘要 |
| content_source_url | string | 否 | 原文链接 |
| show_cover_pic | int | 否 | 是否显示封面图，默认 1 |
| url | string | 否 | 文章链接 |
| thumb_url | string | 否 | 封面图链接 |
| public | bool | 否 | 是否发布，默认 false |

**响应**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "created_at": "2026-03-19T16:00:00Z",
    "updated_at": "2026-03-19T16:00:00Z",
    "title": "文章标题",
    "author": "作者",
    "digest": "摘要",
    "content": "文章内容（Markdown）",
    "content_source_url": "原文链接",
    "thumb_media_id": "封面图ID",
    "show_cover_pic": 1,
    "url": "文章链接",
    "thumb_url": "封面图链接",
    "public": false,
    "user_id": 1
  }
}
```

---

### 2. 获取文章列表

分页获取文章列表。

**请求**

```
GET /api/v1/articles?offset=0&limit=10
Authorization: Bearer <token>
```

**Query 参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| offset | int | 否 | 偏移量，默认 0 |
| limit | int | 否 | 每页数量，默认 10，最大 100 |

**响应**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "articles": [
      {
        "id": 1,
        "created_at": "2026-03-19T16:00:00Z",
        "updated_at": "2026-03-19T16:00:00Z",
        "title": "文章标题",
        "author": "作者",
        "digest": "摘要",
        "content": "文章内容",
        "content_source_url": "原文链接",
        "thumb_media_id": "封面图ID",
        "show_cover_pic": 1,
        "url": "文章链接",
        "thumb_url": "封面图链接",
        "public": false,
        "user_id": 1
      }
    ],
    "total": 100,
    "offset": 0,
    "limit": 10
  }
}
```

---

### 3. 获取文章详情

根据 ID 获取单篇文章详情。

**请求**

```
GET /api/v1/articles/:id
Authorization: Bearer <token>
```

**路径参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | int | 是 | 文章 ID |

**响应**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "created_at": "2026-03-19T16:00:00Z",
    "updated_at": "2026-03-19T16:00:00Z",
    "title": "文章标题",
    "author": "作者",
    "digest": "摘要",
    "content": "文章内容（Markdown）",
    "content_source_url": "原文链接",
    "thumb_media_id": "封面图ID",
    "show_cover_pic": 1,
    "url": "文章链接",
    "thumb_url": "封面图链接",
    "public": false,
    "user_id": 1
  }
}
```

---

### 4. 更新文章

更新文章内容。

**请求**

```
PUT /api/v1/articles
Authorization: Bearer <token>
Content-Type: application/json
```

**请求体**

```json
{
  "id": 1,
  "title": "更新后的标题",
  "author": "更新后的作者",
  "digest": "更新后的摘要",
  "content": "更新后的内容",
  "content_source_url": "更新后的原文链接",
  "thumb_media_id": "更新后的封面图ID",
  "show_cover_pic": 1,
  "url": "更新后的文章链接",
  "thumb_url": "更新后的封面图链接",
  "public": true
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | int | 是 | 文章 ID |
| title | string | 否 | 文章标题 |
| author | string | 否 | 作者 |
| digest | string | 否 | 摘要 |
| content | string | 否 | 文章内容 |
| content_source_url | string | 否 | 原文链接 |
| thumb_media_id | string | 否 | 封面图 ID |
| show_cover_pic | int | 否 | 是否显示封面图 |
| url | string | 否 | 文章链接 |
| thumb_url | string | 否 | 封面图链接 |
| public | bool | 否 | 是否发布 |

**响应**

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "created_at": "2026-03-19T16:00:00Z",
    "updated_at": "2026-03-19T16:30:00Z",
    "title": "更新后的标题",
    "author": "更新后的作者",
    "digest": "更新后的摘要",
    "content": "更新后的内容",
    "content_source_url": "更新后的原文链接",
    "thumb_media_id": "更新后的封面图ID",
    "show_cover_pic": 1,
    "url": "更新后的文章链接",
    "thumb_url": "更新后的封面图链接",
    "public": true,
    "user_id": 1
  }
}
```

**注意**: 只有文章所有者可以更新文章。

---

### 5. 删除文章

删除文章（软删除）。

**请求**

```
DELETE /api/v1/articles/:id
Authorization: Bearer <token>
```

**路径参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | int | 是 | 文章 ID |

**响应**

```json
{
  "code": 0,
  "message": "success",
  "data": null
}
```

**注意**: 只有文章所有者可以删除文章。删除后文章不会真正从数据库移除，而是标记为已删除（GORM 软删除）。

---

## 数据库表结构

### articles 表

| 字段 | 类型 | 说明 |
|------|------|------|
| id | uint | 主键 |
| created_at | timestamp | 创建时间 |
| updated_at | timestamp | 更新时间 |
| deleted_at | timestamp | 删除时间（软删除） |
| title | varchar(255) | 文章标题 |
| author | varchar(128) | 作者 |
| digest | varchar(500) | 摘要 |
| content | text | 文章内容（Markdown） |
| content_source_url | varchar(255) | 原文链接 |
| thumb_media_id | varchar(64) | 封面图 ID |
| show_cover_pic | int | 是否显示封面图，默认 1 |
| url | varchar(255) | 文章链接 |
| thumb_url | varchar(255) | 封面图链接 |
| public | bool | 是否发布，默认 false |
| user_id | uint | 所属用户 ID |