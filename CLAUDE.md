# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A WeChat Official Account (微信公众号) HTTP API service written in Go with React frontend, providing article publishing, material management, and user authentication for the WeChat platform.

## Common Commands

```bash
# Run the service
go run main.go

# Build (Windows)
build.bat

# Build (Linux/macOS)
go build -o wechat_upload

# Run tests
go test ./...
```

## Architecture

**Layered Architecture:**
```
main.go → internal/api (Handler) → internal/wechat (SDK) → 微信API
                ↓                           ↓
         internal/middleware              internal/repository → PostgreSQL
                ↓
         React Frontend (client/)
```

**Key Components:**
- `main.go` - Application entry point, dependency wiring, route registration
- `internal/api/handler.go` - HTTP handlers for token/material/draft APIs (supports both legacy and SDK modes via `useSDK` flag)
- `internal/api/auth.go` - Authentication handlers (login/register/JWT)
- `internal/api/article_handler.go` - Article CRUD with Markdown-to-HTML conversion
- `internal/api/publish_handler.go` - WeChat article publishing workflow (ensureThumbMediaID, uploadImageToWeChat)
- `internal/api/image_handler.go` - Image upload to WeChat and local storage
- `internal/api/theme_handler.go` - Theme listing
- `internal/wechat/sdk_wrapper.go` - Wrapper around `沉默客服/wechat` SDK (primary WeChat API client)
- `internal/middleware/auth.go` - JWT authentication middleware
- `internal/middleware/rate_limit.go` - Rate limiting for auth endpoints (10 req/min)
- `internal/repository/` - Data access layer (user, article, theme, image, wechat_config)
- `internal/database/` - PostgreSQL connection and GORM migrations
- `internal/model/` - Domain models (user, article, theme, uploaded_image, wechat_config)
- `pkg/md2html/` - Markdown to WeChat-compatible HTML converter (goldmark + CSS inlining)
- `client/` - React frontend (Vite, TypeScript)

**WeChat SDK Integration:**
Uses `沉默客服/wechat v2` SDK via `NewSDKHandler`. The SDK handles token caching automatically. Legacy custom implementations exist in `internal/wechat/` but are not used.

**Authentication:**
- JWT-based authentication with configurable expiry
- Rate limiting: 10 requests/minute for login/register
- User credentials stored in PostgreSQL

**Article Publishing Flow:**
1. User creates/edits article in React frontend (Markdown)
2. `pkg/md2html/` converts Markdown to WeChat-compatible HTML with theme styling
3. Images uploaded to WeChat via `imageHandler`
4. `publishHandler` creates draft in WeChat and optionally publishes

## Configuration

Edit `config/config.yaml`:
- `wechat.appid` / `wechat.secret` - WeChat credentials
- `server.host/port/mode` - Listen address and Gin mode (debug/release)
- `database.*` - PostgreSQL connection settings
- `jwt.secret` / `jwt.expiry_hours` - JWT configuration

## API Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | /health | No | Health check |
| POST | /api/v1/auth/login | No | User login |
| POST | /api/v1/auth/register | No | User registration |
| GET | /api/v1/auth/me | Yes | Get current user |
| PUT | /api/v1/auth/wechat-config | Yes | Update WeChat config |
| GET | /api/v1/token | No | Get WeChat access token |
| POST | /api/v1/material/upload | No | Upload permanent material |
| POST | /api/v1/material/get | No | Get permanent material |
| POST | /api/v1/material/delete | No | Delete permanent material |
| POST | /api/v1/material/list | No | List materials |
| POST | /api/v1/draft/add | No | Add draft article |
| POST | /api/v1/draft/update | No | Update draft |
| POST | /api/v1/draft/delete | No | Delete draft |
| POST | /api/v1/draft/list | No | List drafts |
| POST | /api/v1/draft/get | No | Get draft |
| POST | /api/v1/articles | Yes | Create article |
| GET | /api/v1/articles | Yes | List articles |
| GET | /api/v1/articles/:id | Yes | Get article |
| PUT | /api/v1/articles | Yes | Update article |
| DELETE | /api/v1/articles/:id | Yes | Delete article |
| POST | /api/v1/articles/preview | Yes | Preview article HTML |
| POST | /api/v1/articles/publish | Yes | Publish to WeChat |
| GET | /api/v1/themes | Yes | List themes |
| POST | /api/v1/images/upload | Yes | Upload image to WeChat |
| POST | /api/v1/images/upload-local | Yes | Upload image locally |
| GET | /api/v1/images | Yes | List uploaded images |

**Standard Response Format:** `{"code": 0, "message": "success", "data": {...}}`

## OpenSpec Workflow

This project uses OpenSpec for change management. Before making significant changes:
1. Read `openspec/AGENTS.md` for workflow
2. Read `openspec/project.md` for project conventions
3. Check `openspec/list` for active changes
4. Use `openspec validate` to verify changes

## Tech Stack

- Go 1.24.3 with Gin web framework
- `沉默客服/wechat` SDK v2 for WeChat API
- PostgreSQL for persistent storage (GORM)
- React + TypeScript frontend (Vite)
- JWT for authentication (golang-jwt/jwt/v5)
- Markdown-to-HTML conversion with theme support (goldmark + premailer)
