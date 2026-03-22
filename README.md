# 微信公众号助手 (wechat_upload)

一个基于 Go + React 的微信公众号管理平台，支持文章发布、素材管理和多用户隔离。

## 功能特性

- **用户认证**: JWT-based 认证，支持注册/登录
- **文章管理**: Markdown 编辑、实时预览、一键发布到微信草稿箱
- **主题模板**: 多种文章主题可选，支持自定义样式
- **素材管理**: 图片上传到微信永久素材库，支持本地上传
- **多用户支持**: 每个用户使用自己的微信 AppID/Secret
- **缓存优化**: SDK 客户端缓存，减少重复认证

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端 | Go 1.24+ / Gin / GORM |
| 前端 | React 18+ / TypeScript / Vite |
| 数据库 | PostgreSQL |
| 微信SDK | 沉默客服/wechat v2 |
| Markdown | goldmark + premailer |

## 快速开始

### 1. 配置数据库

编辑 `config/config.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 7888
  mode: "debug"

database:
  host: "localhost"
  port: 5432
  username: "your_user"
  password: "your_password"
  name: "wechat"

jwt:
  secret: "your-secret-key-change-in-production"
  expiry_hours: 24
```

### 2. 启动服务

```bash
# 安装依赖
go mod download

# 启动服务
go run main.go
```

服务启动后会:
- 自动创建数据库表
- 从 `theme.json` 导入默认主题

### 3. 访问前端

打开浏览器访问: http://localhost:7888

## 项目结构

```
wechat_upload/
├── main.go                    # 应用入口
├── config/
│   └── config.yaml           # 配置文件
├── theme.json                 # 默认主题
├── internal/
│   ├── api/                   # HTTP 处理器
│   │   ├── auth.go           # 认证 (登录/注册)
│   │   ├── handler.go        # 微信 API 处理器
│   │   ├── article_handler.go # 文章 CRUD
│   │   ├── publish_handler.go # 发布到微信
│   │   ├── image_handler.go   # 图片上传
│   │   └── theme_handler.go   # 主题管理
│   ├── middleware/
│   │   ├── auth.go           # JWT 中间件
│   │   └── rate_limit.go      # 限流
│   ├── model/                 # 数据模型
│   ├── repository/           # 数据访问层
│   ├── wechat/               # 微信 SDK 封装
│   │   ├── sdk_manager.go    # SDK 客户端管理器
│   │   └── sdk_wrapper.go   # SDK 包装器
│   └── config/              # 配置加载
├── pkg/
│   └── md2html/              # Markdown 转 HTML
└── client/                   # React 前端
    └── src/
        ├── pages/
        ├── components/
        └── utils/
```

## API 文档

### 认证接口

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/v1/auth/register | 用户注册 |
| POST | /api/v1/auth/login | 用户登录 |
| GET | /api/v1/auth/me | 获取当前用户 |
| PUT | /api/v1/auth/wechat-config | 更新微信配置 |

### 文章接口

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /api/v1/articles | 创建文章 |
| GET | /api/v1/articles | 列表 |
| GET | /api/v1/articles/:id | 详情 |
| PUT | /api/v1/articles | 更新 |
| DELETE | /api/v1/articles/:id | 删除 |
| POST | /api/v1/articles/preview | 预览 HTML |
| POST | /api/v1/articles/publish | 发布到微信 |

### 其他接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /api/v1/themes | 获取主题列表 |
| POST | /api/v1/images/upload | 上传图片到微信 |
| POST | /api/v1/images/upload-local | 本地上传 |
| GET | /api/v1/images | 图片列表 |
| GET | /api/v1/token | 获取 Access Token |
| POST | /api/v1/material/* | 素材管理 |
| POST | /api/v1/draft/* | 草稿箱管理 |

## 多用户架构

每个用户配置自己的微信 AppID 和 Secret:

```
用户 A (AppID A) ──┐
                   ├──> SDK Manager ──> 微信 API
用户 B (AppID B) ──┘
```

- SDK Manager 缓存用户的 SDK 客户端
- 用户更新微信配置后自动刷新缓存
- 无需全局配置，服务也能启动

## 常见问题

**Q: 启动失败，提示 JWT secret 无效?**
A: 请在 config.yaml 中设置有效的 JWT secret，不能使用默认值。

**Q: 发布文章失败?**
A: 确保已在「设置」中配置了自己的微信 AppID 和 Secret。

**Q: 图片上传失败?**
A: 检查配置的微信 AppID 是否有素材管理权限，以及接口调用额度。

## 前端构建

前端位于 `client/` 目录，使用 Vite + React + TypeScript 构建。

### 开发模式

```bash
cd client
npm install
npm run dev
```

### 生产构建

```bash
cd client
npm install
npm run build
```

构建产物输出到 `client/dist/`，可部署到任意静态文件服务器。

## 部署指南

### 服务器要求

- Linux (Ubuntu 20.04+ 推荐)
- Nginx
- PostgreSQL 13+
- Go 1.24+

### 1. 构建前端

```bash
# 在本地构建
cd client
npm install
npm run build

# 将构建产物上传到服务器
scp -r client/dist/* user@your-server:/var/www/wechat_upload/
```

### 2. 配置 Nginx

编辑 `/etc/nginx/sites-available/wechat_upload`:

```nginx
server {
    listen 80;
    server_name yourdomain.com;
    return 301 https://$host$request_uri;
}

server {
    listen 443 ssl;
    server_name yourdomain.com;

    # SSL 证书
    ssl_certificate /etc/letsencrypt/live/yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/yourdomain.com/privkey.pem;

    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;

    # 前端静态文件
    root /var/www/wechat_upload;
    index index.html;

    # 前端路由 - React Router 需要 fallback 到 index.html
    location / {
        try_files $uri $uri/ /index.html;
    }

    # API 反向代理
    location /api {
        proxy_pass http://127.0.0.1:7888;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### 目录结构 (生产环境)

```
/opt/wechat_upload/
├── wechat_upload          # 编译后的后端程序
├── config/
│   └── config.yaml    # 配置文件
├── theme.json         # 主题文件

/var/www/wechat_upload/   # 前端静态文件
├── index.html
├── assets/
└── ...

/var/log/wechat_upload/   # 日志目录
```