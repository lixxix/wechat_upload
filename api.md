# AI WeChat API 文档

本文档描述了 AI WeChat 项目提供的所有 API 接口。

## 基础信息

- **Base URL**: `http://localhost:8080` (默认)
- **API 版本**: v1
- **Content-Type**: `application/json`

## 统一响应格式

所有 API 接口使用统一的响应格式：

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

- `code`: 响应状态码，0 表示成功，其他值表示错误
- `message`: 响应消息
- `data`: 响应数据，成功时返回具体数据，失败时为 `null`

---

## 健康检查

### GET /health

检查服务健康状态。

**请求示例**
```bash
curl -X GET http://localhost:8080/health
```

**响应示例**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "status": "ok",
    "timestamp": "2026-02-23T12:00:00Z"
  }
}
```

---

## 素材管理 API

### 1. 上传永久素材

### POST /api/v1/material/upload

上传永久素材到微信服务器。

**请求参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| type | string | 是 | 素材类型：image(图片)、voice(语音)、video(视频)、thumb(缩略图) |
| media | file | 是 | 素材文件 |
| title | string | 否 | 视频标题（video类型必填） |
| introduction | string | 否 | 视频描述（video类型必填） |

**文件大小限制**
- 图片(image): 10MB
- 语音(voice): 2MB
- 视频(video): 10MB
- 缩略图(thumb): 64KB

**请求示例**
```bash
# 上传图片
curl -X POST http://localhost:8080/api/v1/material/upload \
  -F "type=image" \
  -F "media=@/path/to/image.jpg"

# 上传视频（需要标题和描述）
curl -X POST http://localhost:8080/api/v1/material/upload \
  -F "type=video" \
  -F "media=@/path/to/video.mp4" \
  -F "title=视频标题" \
  -F "introduction=视频描述"
```

**响应示例**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "media_id": "MEDIA_ID",
    "url": "http://example.com/media/url"
  }
}
```

---

### 2. 获取永久素材

### POST /api/v1/material/get

根据 media_id 获取永久素材详情。

**请求参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| media_id | string | 是 | 素材ID |

**请求示例**
```bash
curl -X POST http://localhost:8080/api/v1/material/get \
  -H "Content-Type: application/json" \
  -d '{"media_id": "MEDIA_ID"}'
```

**响应示例（图文素材）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "news_item": [
      {
        "title": "文章标题",
        "author": "作者",
        "digest": "摘要",
        "content": "文章内容",
        "content_source_url": "原文链接",
        "thumb_media_id": "封面图ID",
        "show_cover_pic": 1,
        "url": "文章链接",
        "thumb_url": "封面图链接"
      }
    ]
  }
}
```

**响应示例（视频素材）**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "title": "视频标题",
    "description": "视频描述",
    "down_url": "下载链接"
  }
}
```

---

### 3. 删除永久素材

### POST /api/v1/material/delete

删除指定的永久素材。

**请求参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| media_id | string | 是 | 素材ID |

**请求示例**
```bash
curl -X POST http://localhost:8080/api/v1/material/delete \
  -H "Content-Type: application/json" \
  -d '{"media_id": "MEDIA_ID"}'
```

**响应示例**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "errcode": 0,
    "errmsg": "ok"
  }
}
```

---

### 4. 获取素材列表

### POST /api/v1/material/list

分页获取指定类型的永久素材列表。

**请求参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| type | string | 是 | 素材类型：image、voice、video、news |
| offset | int | 是 | 从全部素材的该偏移位置开始返回，0表示从第一个素材返回 |
| count | int | 是 | 返回素材的数量，取值在1到20之间 |

**请求示例**
```bash
curl -X POST http://localhost:8080/api/v1/material/list \
  -H "Content-Type: application/json" \
  -d '{
    "type": "image",
    "offset": 0,
    "count": 20
  }'
```

**响应示例**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total_count": 150,
    "item_count": 20,
    "item": [
      {
        "media_id": "MEDIA_ID",
        "name": "文件名.jpg",
        "update_time": 1234567890,
        "url": "素材URL"
      }
    ]
  }
}
```

---

## 草稿管理 API

### 1. 新增草稿

### POST /api/v1/draft/add

创建新的图文或图片消息草稿。

**文章字段说明**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| title | string | 是 | 标题 |
| content | string | 是 | 内容（HTML格式） |
| author | string | 否 | 作者 |
| digest | string | 否 | 摘要 |
| content_source_url | string | 否 | 原文链接 |
| thumb_media_id | string | 否 | 封面图片素材ID |
| need_open_comment | int | 否 | 是否打开评论，0不打开，1打开 |
| only_fans_can_comment | int | 否 | 是否粉丝才可评论 |
| article_type | string | 否 | news（图文消息）或 newspic（图片消息） |
| show_cover_pic | int | 否 | 是否显示封面图，0不显示，1显示 |

**请求示例**
```bash
curl -X POST http://localhost:8080/api/v1/draft/add \
  -H "Content-Type: application/json" \
  -d '{
    "title": "文章标题",
    "author": "作者名称",
    "digest": "文章摘要",
    "content": "<p>文章内容HTML</p>",
    "content_source_url": "https://example.com",
    "thumb_media_id": "封面图素材ID",
    "need_open_comment": 1,
    "only_fans_can_comment": 0,
    "show_cover_pic": 1
  }'
```

**响应示例**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "media_id": "MEDIA_ID"
  }
}
```

---

### 2. 更新草稿

### POST /api/v1/draft/update

更新指定草稿中的文章。

**请求参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| media_id | string | 是 | 草稿的media_id |
| index | int | 是 | 要更新的文章位置，第一篇为0 |
| articles | object | 是 | 文章数据（字段同新增草稿） |

**请求示例**
```bash
curl -X POST http://localhost:8080/api/v1/draft/update \
  -H "Content-Type: application/json" \
  -d '{
    "media_id": "MEDIA_ID",
    "index": 0,
    "articles": {
      "title": "更新后的标题",
      "content": "<p>更新后的内容</p>",
      "author": "作者"
    }
  }'
```

**响应示例**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "errcode": 0,
    "errmsg": "ok"
  }
}
```

---

### 3. 删除草稿

### POST /api/v1/draft/delete

删除指定的草稿（此操作不可撤销）。

**请求参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| media_id | string | 是 | 草稿的media_id |

**请求示例**
```bash
curl -X POST http://localhost:8080/api/v1/draft/delete \
  -H "Content-Type: application/json" \
  -d '{"media_id": "MEDIA_ID"}'
```

**响应示例**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "errcode": 0,
    "errmsg": "ok"
  }
}
```

---

### 4. 获取草稿列表

### POST /api/v1/draft/list

分页获取草稿箱中的草稿列表。

**请求参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| offset | int | 是 | 从全部草稿的该偏移位置开始返回，0表示从第一个草稿返回 |
| count | int | 是 | 返回草稿的数量，取值在1到20之间 |
| no_content | int | 否 | 1表示不返回content字段，0表示正常返回，默认为0 |

**请求示例**
```bash
# 获取草稿列表（包含内容）
curl -X POST http://localhost:8080/api/v1/draft/list \
  -H "Content-Type: application/json" \
  -d '{
    "offset": 0,
    "count": 20,
    "no_content": 0
  }'

# 获取草稿列表（不包含内容，更快）
curl -X POST http://localhost:8080/api/v1/draft/list \
  -H "Content-Type: application/json" \
  -d '{
    "offset": 0,
    "count": 20,
    "no_content": 1
  }'
```

**响应示例**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total_count": 100,
    "item_count": 20,
    "item": [
      {
        "media_id": "MEDIA_ID",
        "content": {
          "news_item": [
            {
              "title": "文章标题",
              "author": "作者",
              "digest": "摘要",
              "content": "内容",
              "thumb_media_id": "封面图ID"
            }
          ]
        },
        "update_time": 1234567890
      }
    ]
  }
}
```

---

### 5. 获取草稿详情

### POST /api/v1/draft/get

根据 media_id 获取草稿的详细内容。

**请求参数**

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| media_id | string | 是 | 草稿的media_id |

**请求示例**
```bash
curl -X POST http://localhost:8080/api/v1/draft/get \
  -H "Content-Type: application/json" \
  -d '{"media_id": "MEDIA_ID"}'
```

**响应示例**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "news_item": [
      {
        "article_type": "news",
        "title": "文章标题",
        "author": "作者",
        "digest": "摘要",
        "content": "文章内容",
        "content_source_url": "原文链接",
        "thumb_media_id": "封面图ID",
        "url": "文章预览链接"
      }
    ]
  }
}
```

---

## 错误码说明

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 10001 | 获取access_token失败 |
| 10002 | endpoint不存在 |
| 10003 | 内部服务器错误 |
| 10004 | 缺少type参数（素材上传） |
| 10005 | 素材获取失败 |
| 10006 | 缺少type参数或无效的素材类型 |
| 10007 | 无效的素材类型 |
| 10008 | 获取上传文件失败 |
| 10009 | 打开文件失败 |
| 10010 | 文件大小超过限制 |
| 10011 | 视频类型必须提供title和introduction参数 |
| 10012 | 素材上传失败 |
| 10013 | 素材删除参数验证失败 |
| 10014 | 素材删除失败 |
| 10015 | 无效的素材类型（列表查询） |
| 10016 | count必须在1到20之间 |
| 10017 | offset必须非负 |
| 10018 | 缺少必填参数 |
| 10019 | 获取素材列表失败 |
| 10020 | 缺少草稿必填字段（title或content） |
| 10021 | 新增草稿失败 |
| 10022 | 更新草稿参数验证失败 |
| 10023 | 更新草稿失败 |
| 10024 | 删除草稿参数验证失败 |
| 10025 | 删除草稿失败 |
| 10026 | 获取草稿列表参数验证失败 |
| 10027 | 获取草稿列表失败 |
| 10028 | 获取草稿详情参数验证失败 |
| 10029 | 获取草稿详情失败 |
| 40007 | 无效的media_id |
| 40006 | 无效的文件格式 |
| 40114 | 无效的index值 |

---

## 注意事项

1. **素材类型**：上传素材时请确保文件格式符合微信要求
2. **文件大小**：注意不同类型素材的大小限制
3. **草稿文章**：新增草稿时接受单篇文章对象，系统会自动将其包装成数组
4. **分页查询**：素材和草稿列表查询都支持分页，单次最多返回20条
5. **错误处理**：所有API请求失败时都会返回对应的错误码和错误信息
