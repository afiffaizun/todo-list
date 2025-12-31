# To-Do List API - Golang + Gin + PostgreSQL

RESTful API untuk aplikasi To-Do List yang dibangun menggunakan Golang, Gin framework, dan PostgreSQL.

## Fitur

- ✅ Create Todo
- ✅ Read All Todos
- ✅ Read Single Todo
- ✅ Update Todo
- ✅ Delete Todo

## Teknologi

- **Golang** - Bahasa pemrograman
- **Gin** - Web framework
- **GORM** - ORM untuk database
- **PostgreSQL** - Database
- **Docker** - Containerization

## Struktur Proyek

```
todo-list/
├── cmd/
│   └── api/
│       └── main.go           # Entry point aplikasi
├── internal/
│   ├── handlers/
│   │   └── todo.go          # HTTP handlers untuk CRUD
│   └── models/
│       └── todo.go          # Model Todo
├── pkg/
│   └── database/
│       └── postgres.go      # Koneksi database
├── Dockerfile               # Docker image configuration
├── docker-compose.yml       # Docker compose orchestration
├── go.mod                   # Go module dependencies
└── README.md
```

## Cara Menjalankan

### Menggunakan Docker Compose (Recommended)

1. Pastikan Docker dan Docker Compose sudah terinstall
2. Jalankan aplikasi:

```bash
docker-compose up --build
```

3. API akan berjalan di `http://localhost:8080`

### Menjalankan Secara Manual

1. Pastikan PostgreSQL sudah berjalan
2. Set environment variables:

```bash
export DB_HOST=localhost
export DB_USER=user
export DB_PASSWORD=password
export DB_NAME=todo_db
export DB_PORT=5432
```

3. Install dependencies:

```bash
go mod download
```

4. Jalankan aplikasi:

```bash
go run cmd/api/main.go
```

## API Endpoints

### Get All Todos
```bash
GET /todos
```

### Create Todo
```bash
POST /todos
Content-Type: application/json

{
  "title": "Belajar Golang",
  "completed": false
}
```

### Get Single Todo
```bash
GET /todos/:id
```

### Update Todo
```bash
PUT /todos/:id
Content-Type: application/json

{
  "title": "Belajar Golang & Gin",
  "completed": true
}
```

### Delete Todo
```bash
DELETE /todos/:id
```

## Contoh Penggunaan dengan cURL

### Create Todo
```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Belajar Docker","completed":false}'
```

### Get All Todos
```bash
curl http://localhost:8080/todos
```

### Get Single Todo
```bash
curl http://localhost:8080/todos/1
```

### Update Todo
```bash
curl -X PUT http://localhost:8080/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Belajar Docker & Kubernetes","completed":true}'
```

### Delete Todo
```bash
curl -X DELETE http://localhost:8080/todos/1
```

## Database Schema

Tabel `todos`:
- `id` (Primary Key, Auto Increment)
- `title` (String)
- `completed` (Boolean)
- `created_at` (Timestamp)
- `updated_at` (Timestamp)
- `deleted_at` (Timestamp, Nullable - Soft Delete)

## Lisensi

MIT
