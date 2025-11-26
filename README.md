# Maintainly - Maintenance Tracking System API

RESTful API server untuk aplikasi Maintainly yang melakukan tracking terhadap semua aktivitas maintenance pada aset-aset milik pengguna.

## 📋 Fitur Utama

- **User Management**: Registrasi dan manajemen pengguna
- **Asset Management**: Tracking aset-aset yang perlu maintenance
- **Maintenance Tasks**: Jadwal dan frekuensi maintenance untuk setiap aset
- **Maintenance Logs**: Pencatatan history maintenance yang telah dilakukan
- **Service Providers**: Database penyedia jasa maintenance
- **Upcoming Maintenance**: Monitoring maintenance yang akan datang atau overdue

## 🛠 Tech Stack

- **Language**: Go 1.24+
- **Framework**: Gin (Web Framework)
- **Database**: MySQL 8.0
- **Authentication**: bcrypt (Password Hashing)
- **Containerization**: Docker & Docker Compose

## 📁 Project Structure

```
go-server/
├── main.go                      # Entry point aplikasi
├── config/
│   └── config.go               # Database configuration
├── internal/
│   ├── models/                 # Data models
│   │   ├── user.go
│   │   ├── assets.go
│   │   ├── maintenance_tasks.go
│   │   ├── maintenance_logs.go
│   │   └── service_provider.go
│   ├── repository/            # Data access layer
│   │   ├── user_repository.go
│   │   ├── asset_repository.go
│   │   ├── maintenance_task_repository.go
│   │   ├── maintenance_log_repository.go
│   │   └── service_provider_repository.go
│   ├── handler/               # HTTP handlers (controllers)
│   │   ├── user_handler.go
│   │   ├── asset_handler.go
│   │   ├── maintenance_task_handler.go
│   │   ├── maintenance_log_handler.go
│   │   └── service_provider_handler.go
│   ├── routes/                # Route definitions
│   │   └── routes.go
│   └── utils/                 # Utility functions
│       └── response.go
├── Dockerfile
└── go.mod
```

## 🚀 Quick Start

### Prasyarat

- Docker dan Docker Compose terinstall
- Git

### Setup dan Menjalankan

1. **Clone repository**

```bash
git clone <repository-url>
cd maintainly
```

2. **Pastikan file .env sudah ada**
   File `.env` sudah tersedia di root project dengan konfigurasi database yang sesuai dengan `docker-compose.yml`.

3. **Build dan jalankan dengan Docker Compose**

```bash
docker-compose up --build
```

Server akan berjalan di:

- **API Server**: http://localhost:8080
- **phpMyAdmin**: http://localhost:8081 (untuk manage database)

4. **Test koneksi**

```bash
curl http://localhost:8080/api/v1/health
```

Response:

```json
{
  "service": "Maintainly API",
  "status": "healthy",
  "version": "1.0.0"
}
```

## 📚 API Documentation

Base URL: `http://localhost:8080/api/v1`

### Health Check

#### GET /api/v1/health

Check server status

```bash
curl http://localhost:8080/api/v1/health
```

### Users Endpoints

#### POST /api/v1/users

Create new user

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "John Doe",
    "email": "john@example.com",
    "password": "password123",
    "reminder_preference_days": 7
  }'
```

#### GET /api/v1/users

Get all users

#### GET /api/v1/users/:id

Get user by ID

#### PUT /api/v1/users/:id

Update user

#### DELETE /api/v1/users/:id

Delete user

#### GET /api/v1/users/:userId/assets

Get all assets owned by a user

#### GET /api/v1/users/:userId/providers

Get all service providers for a user

### Assets Endpoints

#### POST /api/v1/assets

Create new asset

```bash
curl -X POST http://localhost:8080/api/v1/assets \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "asset_name": "Toyota Avanza",
    "category": "Vehicle",
    "description": "Mobil keluarga",
    "purchase_date": "2020-01-15"
  }'
```

#### GET /api/v1/assets

Get all assets

#### GET /api/v1/assets/:id

Get asset by ID

#### PUT /api/v1/assets/:id

Update asset

#### DELETE /api/v1/assets/:id

Delete asset

#### GET /api/v1/assets/:assetId/tasks

Get all maintenance tasks for an asset

### Maintenance Tasks Endpoints

#### POST /api/v1/tasks

Create new maintenance task

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "asset_id": 1,
    "task_name": "Ganti oli mesin",
    "frequency_days": 90,
    "notes": "Gunakan oli SAE 10W-40"
  }'
```

#### GET /api/v1/tasks

Get all maintenance tasks

#### GET /api/v1/tasks/:id

Get task by ID

#### PUT /api/v1/tasks/:id

Update task

#### DELETE /api/v1/tasks/:id

Delete task

#### GET /api/v1/tasks/:taskId/logs

Get all logs for a maintenance task

### Maintenance Logs Endpoints

#### POST /api/v1/logs

Create maintenance log (akan auto-update last_completed_date pada task)

```bash
curl -X POST http://localhost:8080/api/v1/logs \
  -H "Content-Type: application/json" \
  -d '{
    "task_id": 1,
    "provider_id": 2,
    "completion_date": "2024-11-10",
    "cost": 250000,
    "log_notes": "Ganti oli mesin + filter oli"
  }'
```

#### GET /api/v1/logs

Get all logs

#### GET /api/v1/logs/:id

Get log by ID

#### PUT /api/v1/logs/:id

Update log

#### DELETE /api/v1/logs/:id

Delete log

### Service Providers Endpoints

#### POST /api/v1/providers

Create new service provider

```bash
curl -X POST http://localhost:8080/api/v1/providers \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "provider_name": "Bengkel Jaya Motor",
    "phone_number": "081234567890",
    "address": "Jl. Merdeka No. 123",
    "category": "Vehicle Maintenance"
  }'
```

#### GET /api/v1/providers

Get all service providers

#### GET /api/v1/providers/:id

Get provider by ID

#### PUT /api/v1/providers/:id

Update provider

#### DELETE /api/v1/providers/:id

Delete provider

### Maintenance Management

#### GET /api/v1/maintenance/upcoming?days=30

Get upcoming maintenance tasks

- Query param `days`: jumlah hari ke depan untuk cek maintenance (default: 30)

Response:

```json
{
  "success": true,
  "message": "Upcoming maintenance tasks retrieved",
  "data": [
    {
      "task": {
        /* task object */
      },
      "status": "upcoming",
      "days_until": 15,
      "next_due": "2024-11-25",
      "is_overdue": false
    }
  ]
}
```

Status:

- `never_completed`: Task belum pernah dikerjakan
- `upcoming`: Task akan jatuh tempo dalam X hari
- `overdue`: Task sudah melewati tanggal jatuh tempo

## 🗄 Database Schema

### Users

- `user_id` (PK)
- `full_name`
- `email` (unique)
- `password_hash`
- `created_at`
- `reminder_preference_days`

### Assets

- `asset_id` (PK)
- `user_id` (FK → Users)
- `asset_name`
- `category`
- `description`
- `purchase_date`

### Maintenance_Tasks

- `task_id` (PK)
- `asset_id` (FK → Assets)
- `task_name`
- `frequency_days`
- `last_completed_date`
- `notes`

### Maintenance_Logs

- `log_id` (PK)
- `task_id` (FK → Maintenance_Tasks)
- `provider_id` (FK → Service_Providers, nullable)
- `completion_date`
- `cost`
- `log_notes`

### Service_Providers

- `provider_id` (PK)
- `user_id` (FK → Users)
- `provider_name`
- `phone_number`
- `address`
- `category`

## 🧪 Testing

### Manual Testing dengan curl

Lihat contoh curl commands di bagian API Documentation di atas.

### Testing dengan Postman

Import collection yang tersedia atau buat request manual sesuai dokumentasi API di atas.

## 🐛 Troubleshooting

### Database connection failed

1. Pastikan container MySQL sudah running: `docker-compose ps`
2. Check logs: `docker-compose logs mysql-server`
3. Verifikasi environment variables di `.env` sesuai dengan `docker-compose.yml`

### Port already in use

Jika port 8080 atau 3306 sudah digunakan:

1. Edit `docker-compose.yml`
2. Ubah port mapping, contoh: `"8081:80"` atau `"3307:3306"`

### Cannot find module

```bash
cd go-server
go mod tidy
go mod download
```

## 📝 Development

### Menambah Endpoint Baru

1. Buat method di repository (`internal/repository/`)
2. Buat handler function (`internal/handler/`)
3. Register route di `internal/routes/routes.go`

### Struktur Response Standard

**Success Response:**

```json
{
  "success": true,
  "message": "Operation successful",
  "data": {
    /* your data */
  }
}
```

**Error Response:**

```json
{
  "success": false,
  "message": "Error message",
  "error": "Detailed error description"
}
```

## 🔐 Security Notes

- Password di-hash menggunakan bcrypt
- Untuk production, tambahkan JWT authentication
- Implementasikan rate limiting
- Gunakan HTTPS
- Jangan commit `.env` ke repository

## 📌 TODO / Future Enhancements

- [ ] Implementasi JWT Authentication & Authorization
- [ ] Email notification untuk maintenance reminder
- [ ] Dashboard analytics (total cost, most frequent tasks, etc.)
- [ ] File upload untuk maintenance logs (foto/dokumen)
- [ ] WebSocket untuk real-time notifications
- [ ] Pagination untuk list endpoints
- [ ] Search & filter functionality
- [ ] Export data (PDF/Excel)

## 👥 Author

**Ghozi Waridi**

- GitHub: [@Ghozi-Waridi](https://github.com/Ghozi-Waridi)
- Repository: server-maintanly

## 📄 License

[Add your license here]

---

**Happy Coding! 🚀**
