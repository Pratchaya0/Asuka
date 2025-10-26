# Requirements สำหรับระบบ Video Streaming

## 1. Core Requirements

### 1.1 Functional Requirements
- **Video Upload & Processing**
  - รองรับไฟล์วิดีโอหลายรูปแบบ (MP4, MOV, AVI, MKV)
  - Transcode เป็นหลาย resolution (1080p, 720p, 480p, 360p)
  - Generate thumbnails อัตโนมัติ
  - Adaptive Bitrate Streaming (HLS/DASH)

- **Video Playback**
  - Streaming แบบ adaptive quality
  - Resume playback (จำตำแหน่งที่หยุดดู)
  - Speed control (0.5x - 2x)
  - Subtitle support

- **User Management**
  - Authentication & Authorization
  - User profiles
  - Watch history
  - Favorites/Playlists

- **Analytics**
  - View counts
  - Watch time tracking
  - Popular content metrics

### 1.2 Non-Functional Requirements
- **Performance**
  - Video start time < 2 วินาที
  - Support 100 concurrent users (เริ่มต้น)
  - Scale ได้ถึง 10,000+ users

- **Availability**
  - Uptime 99.9%
  - Graceful degradation

- **Security**
  - HTTPS only
  - Video URL signing (prevent hotlinking)
  - Rate limiting

## 2. Architecture Design

### 2.1 Core Components

```
┌─────────────────────────────────────────────┐
│           CDN (CloudFlare/BunnyCDN)         │
└─────────────────────────────────────────────┘
                      │
┌─────────────────────────────────────────────┐
│         Load Balancer (K8s Ingress)         │
└─────────────────────────────────────────────┘
                      │
        ┌─────────────┴─────────────┐
        │                           │
┌───────▼────────┐         ┌────────▼───────┐
│  API Gateway   │         │  Web Frontend  │
│  (Golang)      │         │  (React/Vue)   │
└───────┬────────┘         └────────────────┘
        │
        ├─────────┬─────────┬─────────┬──────────┐
        │         │         │         │          │
┌───────▼──┐ ┌───▼───┐ ┌───▼────┐ ┌──▼─────┐ ┌─▼────┐
│  Auth    │ │ Video │ │ Upload │ │ User   │ │Stats │
│ Service  │ │Service│ │Service │ │Service │ │Svc   │
│(Golang)  │ │(Rust) │ │(Golang)│ │(Golang)│ │(Go)  │
└─────┬────┘ └───┬───┘ └────┬───┘ └───┬────┘ └──┬───┘
      │          │          │         │         │
      └──────────┴──────────┴─────────┴─────────┘
                      │
              ┌───────┴────────┐
              │                │
      ┌───────▼─────┐   ┌─────▼──────┐
      │  PostgreSQL │   │   Redis    │
      │  (Users,    │   │  (Cache,   │
      │   Metadata) │   │   Session) │
      └─────────────┘   └────────────┘

┌──────────────────┐   ┌──────────────────┐
│  Object Storage  │   │  Message Queue   │
│  (MinIO/S3)      │   │  (RabbitMQ/NATS) │
│  (Video Files)   │   │  (Jobs)          │
└──────────────────┘   └──────────────────┘
```

### 2.2 Microservices Breakdown

1. **API Gateway** (Golang + Gin/Fiber)
   - Request routing
   - Authentication middleware
   - Rate limiting
   - Response caching

2. **Auth Service** (Golang)
   - JWT token generation
   - User authentication
   - Permission management

3. **Video Service** (Rust + Actix-web)
   - Video metadata CRUD
   - Search & filtering
   - Recommendation logic
   - HLS manifest generation

4. **Upload Service** (Golang)
   - Multipart upload handling
   - Queue transcoding jobs
   - Progress tracking

5. **Transcoding Worker** (Rust + FFmpeg)
   - Video processing
   - Multiple resolution generation
   - HLS segment creation
   - Thumbnail generation

6. **User Service** (Golang)
   - Profile management
   - Watch history
   - Playlists

7. **Analytics Service** (Golang)
   - Event collection
   - View counting
   - Statistics aggregation

## 3. Technology Stack

### 3.1 Backend
- **Languages**: Golang (services), Rust (video processing)
- **Frameworks**: 
  - Golang: Gin/Fiber + gRPC
  - Rust: Actix-web/Axum + Tonic (gRPC)
- **Video Processing**: FFmpeg
- **Streaming Protocol**: HLS (HTTP Live Streaming)

### 3.2 Storage
- **Object Storage**: 
  - Production: AWS S3 / Cloudflare R2 / Backblaze B2
  - Local: MinIO
- **Database**: PostgreSQL 15+
- **Cache**: Redis 7+
- **Message Queue**: NATS / RabbitMQ

### 3.3 Infrastructure
- **Container**: Docker
- **Orchestration**: Kubernetes (k3s สำหรับ local)
- **CI/CD**: GitHub Actions
- **Monitoring**: Prometheus + Grafana
- **Logging**: Loki + Promtail

## 4. AWS Deployment (K8s)

### 4.1 AWS Services
```yaml
Infrastructure:
  - EKS (Kubernetes): 2 nodes t3.medium ($0.0416/hr × 2 = $60/month)
  - RDS PostgreSQL: db.t4g.micro ($13/month)
  - ElastiCache Redis: cache.t4g.micro ($11/month)
  - S3: Standard storage ($0.023/GB)
  - CloudFront CDN: $0.085/GB transfer
  - ALB: $16/month
  - NAT Gateway: $32/month
```

### 4.2 K8s Resource Allocation (100 users)
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: video-service
spec:
  replicas: 2
  template:
    spec:
      containers:
      - name: video-service
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"

---
# API Gateway: 2 replicas, 256Mi, 250m CPU
# Auth Service: 2 replicas, 128Mi, 100m CPU  
# Upload Service: 2 replicas, 512Mi, 500m CPU
# Transcoding Worker: 1 replica, 2Gi, 1000m CPU
# User Service: 2 replicas, 256Mi, 250m CPU
# Analytics: 1 replica, 256Mi, 250m CPU
```

## 5. ทางเลือกที่ถูกกว่า AWS

### 5.1 Hetzner Cloud (แนะนำ!)
```yaml
Cost Breakdown (100 users):
  - CPX31 (4 vCPU, 8GB RAM): €11.90/month (~฿450)
  - CPX21 (3 vCPU, 4GB RAM): €7.90/month (~฿300)
  - Storage Box 1TB: €3.81/month (~฿145)
  - Total: ~฿895/month (~$25)

Setup:
  - K3s cluster (lightweight K8s)
  - MinIO for object storage
  - BunnyCDN for video delivery ($0.01/GB)
```

### 5.2 DigitalOcean
```yaml
Cost (100 users):
  - 2x Droplet 4GB: $24/month × 2 = $48
  - Managed PostgreSQL: $15/month
  - Spaces (1TB): $5/month + $0.01/GB transfer
  - Total: ~$70/month
```

### 5.3 Comparison Table

| Provider | Monthly Cost | Pros | Cons |
|----------|-------------|------|------|
| AWS EKS | $150-200 | Auto-scaling, Full ecosystem | ค่าใช้จ่ายสูง, ซับซ้อน |
| Hetzner | $25-40 | ถูกมาก, Performance ดี | ไม่มี auto-scaling, EU location |
| DigitalOcean | $70-100 | ง่าย, Documentation ดี | น้อยกว่า AWS features |
| Vultr | $50-80 | หลาย location | Support ปานกลาง |

**คำแนะนำ**: เริ่มด้วย **Hetzner + BunnyCDN** = ประหยัดสุด + Performance ดี

## 6. Cost Estimation (100 Active Users)

### 6.1 Hetzner Setup (Recommended)
```
Infrastructure:
  - 2x CPX31 (K8s nodes): ฿900/month
  - Storage Box 1TB: ฿145/month
  - BunnyCDN (500GB/month): ฿150/month
  - Backblaze B2 (500GB storage): ฿120/month
  
Total: ~฿1,315/month (~$37/month)

Assumptions:
  - 100 users watching 5 hours/month
  - Average bitrate: 2 Mbps
  - 500GB bandwidth/month
```

### 6.2 Scaling Costs

| Users | Monthly Cost | Infrastructure |
|-------|--------------|----------------|
| 100 | $37 | 2x CPX31, 1TB storage |
| 500 | $75 | 3x CPX31, 3TB storage, More CDN |
| 1,000 | $150 | 4x CPX31, 5TB storage |
| 5,000 | $500 | 6x CPX41, 10TB, Multi-region CDN |

## 7. Development Roadmap

### Phase 1: MVP (4-6 weeks)
- [ ] Setup K8s cluster (k3s local)
- [ ] PostgreSQL + Redis setup
- [ ] MinIO for object storage
- [ ] Auth service (JWT)
- [ ] Video upload API
- [ ] Basic transcoding worker
- [ ] HLS streaming endpoint
- [ ] Simple web player

### Phase 2: Core Features (4-6 weeks)
- [ ] Multiple resolution support
- [ ] Thumbnail generation
- [ ] User profiles
- [ ] Watch history
- [ ] Video search
- [ ] Basic analytics

### Phase 3: Optimization (3-4 weeks)
- [ ] CDN integration
- [ ] Caching strategy
- [ ] Database optimization
- [ ] Monitoring & logging
- [ ] Load testing

### Phase 4: Production Ready (2-3 weeks)
- [ ] CI/CD pipeline
- [ ] Backup strategy
- [ ] Security hardening
- [ ] Documentation
- [ ] Deploy to production

## 8. Local Development Setup

### 8.1 Prerequisites
```bash
# Install required tools
- Docker & Docker Compose
- kubectl
- k3d (local K8s)
- golang 1.21+
- rust 1.75+
- ffmpeg
- make
```

### 8.2 Quick Start
```bash
# 1. Clone repository
git clone <your-repo>
cd video-streaming

# 2. Start local k3d cluster
make cluster-create

# 3. Deploy infrastructure
make deploy-infra
# This deploys: PostgreSQL, Redis, MinIO, NATS

# 4. Deploy services
make deploy-services

# 5. Port forwarding
make port-forward
```

### 8.3 Docker Compose (Alternative)
```yaml
# docker-compose.yml
version: '3.8'

services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: videostreaming
      POSTGRES_USER: admin
      POSTGRES_PASSWORD: password
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  minio:
    image: minio/minio
    command: server /data --console-address ":9001"
    ports:
      - "9000:9000"
      - "9001:9001"
    environment:
      MINIO_ROOT_USER: minioadmin
      MINIO_ROOT_PASSWORD: minioadmin
    volumes:
      - minio_data:/data

  nats:
    image: nats:latest
    ports:
      - "4222:4222"
      - "8222:8222"

  # API Gateway
  api-gateway:
    build: ./services/api-gateway
    ports:
      - "8080:8080"
    depends_on:
      - postgres
      - redis
      - nats

  # Video Service (Rust)
  video-service:
    build: ./services/video-service
    ports:
      - "8081:8081"
    environment:
      DATABASE_URL: postgres://admin:password@postgres:5432/videostreaming
      REDIS_URL: redis://redis:6379
    depends_on:
      - postgres
      - redis

  # Transcoding Worker (Rust)
  transcoding-worker:
    build: ./services/transcoding-worker
    environment:
      MINIO_ENDPOINT: minio:9000
      NATS_URL: nats://nats:4222
    depends_on:
      - minio
      - nats

volumes:
  postgres_data:
  minio_data:
```

### 8.4 Running Services Individually
```bash
# Terminal 1: API Gateway
cd services/api-gateway
go run main.go

# Terminal 2: Video Service
cd services/video-service
cargo run

# Terminal 3: Transcoding Worker
cd services/transcoding-worker
cargo run

# Terminal 4: Frontend
cd frontend
npm run dev
```

## 9. Testing Strategy

### 9.1 Load Testing (100 concurrent users)
```bash
# Using k6
k6 run --vus 100 --duration 5m tests/load/streaming.js

# Expected results:
# - Avg response time: < 200ms
# - P95: < 500ms
# - Error rate: < 0.1%
```

### 9.2 Video Processing Test
```bash
# Upload 1GB video
curl -X POST http://localhost:8080/api/v1/videos \
  -F "file=@test_video.mp4" \
  -H "Authorization: Bearer $TOKEN"

# Monitor transcoding
watch -n 1 'kubectl logs -l app=transcoding-worker'
```

## 10. Monitoring & Observability

```yaml
Metrics (Prometheus):
  - Video upload rate
  - Transcoding queue length
  - Concurrent streams
  - CDN hit rate
  - API response times
  - Database connection pool

Dashboards (Grafana):
  - System overview
  - Video processing pipeline
  - User activity
  - Cost tracking
  - Error rates

Alerts:
  - High error rate (>1%)
  - Transcoding queue backup (>50 jobs)
  - Low disk space (<10%)
  - High CPU usage (>80%)
```

## 11. Security Checklist

- [ ] HTTPS everywhere (Let's Encrypt)
- [ ] JWT with refresh tokens
- [ ] Signed video URLs (expire in 1 hour)
- [ ] Rate limiting (100 req/min per user)
- [ ] Input validation
- [ ] SQL injection prevention (use parameterized queries)
- [ ] CORS configuration
- [ ] Helmet.js security headers
- [ ] Regular dependency updates
- [ ] Backup encryption
- [ ] DDoS protection (Cloudflare)

## 12. Next Steps

1. **ตัดสินใจ infrastructure**: Hetzner (แนะนำ) หรือ AWS
2. **Setup development environment**: Docker Compose ก่อน
3. **เริ่มพัฒนา MVP**: Auth + Upload + Simple streaming
4. **Test locally**: ทดสอบ 10-20 concurrent users
5. **Deploy staging**: ทดสอบบน cloud
6. **Production deployment**: เริ่มด้วย 100 users
7. **Monitor & optimize**: ปรับแต่งตาม metrics

---

**สรุป**: เริ่มด้วย Hetzner (~$37/month) + Docker Compose local development + K3s production = ประหยัดที่สุด และ scale ได้ง่าย! 🚀