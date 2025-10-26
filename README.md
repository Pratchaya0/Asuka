# Video Streaming Platform

A microservices-based video streaming platform built with Golang, Rust, and React.

## 🏗️ Architecture

```
┌─────────────────────────────────────────────┐
│         API Gateway (Golang/Fiber)          │
└─────────────────────────────────────────────┘
                      │
        ┌─────────────┴─────────────┐
        │                           │
┌───────▼────────┐         ┌────────▼───────┐
│  Auth Service  │         │ Video Service  │
│  (Golang)      │         │  (Rust)        │
└───────┬────────┘         └───────┬────────┘
        │                           │
        └──────────┬────────────────┘
                   │
          ┌────────▼─────────┐
          │   PostgreSQL     │
          │   Redis          │
          │   MinIO          │
          │   NATS           │
          └──────────────────┘
```

## 📦 Services

| Service | Language | Port | Description |
|---------|----------|------|-------------|
| API Gateway | Golang (Fiber) | 8080 | Main entry point, routing |
| Auth Service | Golang (Fiber) | 8081 | Authentication & JWT |
| Video Service | Rust (Actix-web) | 8082 | Video metadata CRUD |
| Upload Service | Golang (Fiber) | 8083 | File upload handling |
| Transcoding Worker | Rust | - | Video processing |
| Analytics Service | Golang (Fiber) | 8084 | Analytics tracking |
| Frontend | React (Vite) | 5173 | Web UI |

## 🚀 Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.21+
- Rust 1.75+
- Node.js 18+
- FFmpeg (for transcoding)

### 1. Start Infrastructure

```bash
cd infrastructure/docker-compose
docker-compose up -d
```

This will start:
- PostgreSQL on port 5432
- Redis on port 6379
- MinIO on ports 9000 (API) and 9001 (Console)
- NATS on ports 4222 and 8222

**MinIO Console:** http://localhost:9001  
**Credentials:** `minioadmin` / `minioadmin`

### 2. Start Backend Services

#### API Gateway
```bash
cd services/api-gateway
go run main.go
```

#### Auth Service
```bash
cd services/auth-service
go run main.go
```

#### Video Service
```bash
cd services/video-service
cargo run
```

### 3. Start Frontend

```bash
cd frontend
npm run dev
```

## 🔧 Environment Variables

Create `.env` files in each service directory:

### Auth Service (.env)
```env
DATABASE_URL=postgres://admin:password@localhost:5432/videostreaming?sslmode=disable
JWT_SECRET=your-super-secret-jwt-key
PORT=8081
REDIS_URL=redis://localhost:6379
```

### Video Service (.env)
```env
DATABASE_URL=postgres://admin:password@localhost:5432/videostreaming?sslmode=disable
PORT=8082
```

### API Gateway (.env)
```env
PORT=8080
AUTH_SERVICE_URL=http://localhost:8081
VIDEO_SERVICE_URL=http://localhost:8082
UPLOAD_SERVICE_URL=http://localhost:8083
```

## 📡 API Endpoints

### Auth Service
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - Login user
- `GET /api/v1/me` - Get current user (protected)

### Video Service
- `GET /api/v1/videos` - List all videos
- `GET /api/v1/videos/:id` - Get video by ID
- `POST /api/v1/videos` - Create video
- `PUT /api/v1/videos/:id` - Update video
- `DELETE /api/v1/videos/:id` - Delete video

### API Gateway
All routes are prefixed with `/api/v1`

## 🧪 Testing

### Test Auth Service
```bash
# Register user
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"password123"}'

# Login
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```

### Test Video Service
```bash
# List videos
curl http://localhost:8082/api/v1/videos

# Create video
curl -X POST http://localhost:8082/api/v1/videos \
  -H "Content-Type: application/json" \
  -d '{"title":"My Video","description":"Video description"}'
```

## 📚 Technology Stack

### Backend
- **Languages:** Golang, Rust
- **Frameworks:** Fiber (Go), Actix-web (Rust)
- **Database:** PostgreSQL 15
- **Cache:** Redis 7
- **Storage:** MinIO (S3-compatible)
- **Queue:** NATS
- **Video Processing:** FFmpeg

### Frontend
- **Framework:** React 18
- **Build Tool:** Vite
- **HTTP Client:** Axios
- **Video Player:** HLS.js / Video.js
- **Routing:** React Router

## 🏃 Development

### Hot Reload

**Go Services:**
```bash
air # Install with: go install github.com/cosmtrek/air@latest
```

**Rust Services:**
```bash
cargo watch -x run
```

**Frontend:**
```bash
npm run dev
```

## 📝 Project Structure

```
video-streaming/
├── services/
│   ├── api-gateway/          # API Gateway (Golang)
│   ├── auth-service/          # Auth Service (Golang)
│   ├── video-service/         # Video Service (Rust)
│   ├── upload-service/        # Upload Service (Golang)
│   ├── transcoding-worker/    # Transcoding Worker (Rust)
│   └── analytics-service/     # Analytics Service (Golang)
├── frontend/                  # React Frontend
├── infrastructure/
│   ├── docker-compose/        # Docker Compose configs
│   └── kubernetes/            # K8s manifests
├── scripts/                   # Helper scripts
└── docs/                      # Documentation
```

## 🐳 Docker

### Build all services
```bash
docker-compose -f infrastructure/docker-compose/docker-compose.yml build
```

### Run all services
```bash
docker-compose -f infrastructure/docker-compose/docker-compose.yml up
```

## 📖 Documentation

- [API Documentation](docs/api.md)
- [Deployment Guide](docs/deployment.md)
- [Development Guide](docs/development.md)

## 🔐 Security

- JWT authentication
- Password hashing with bcrypt
- HTTPS only (production)
- CORS configuration
- Rate limiting
- Input validation

## 📊 Monitoring

- Health check endpoints: `/health`
- Structured logging
- Prometheus metrics (TODO)
- Grafana dashboards (TODO)

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

MIT License

## 👥 Authors

- Your Name - Initial work

## 🙏 Acknowledgments

- Fiber Framework
- Actix-web
- React
- All open-source contributors
