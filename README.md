# CMS API

CMS API adalah aplikasi backend berbasis Golang, PostgreSQL, dan GORM.

---

## 🚀 Cara Menjalankan

### 1. **Menjalankan Dengan Docker (Rekomendasi)**

#### **Persyaratan**

- [Docker](https://www.docker.com/) dan [Docker Compose](https://docs.docker.com/compose/) sudah terpasang.

#### **Langkah-langkah**

1. **Clone repository:**
   ```sh
   git clone https://github.com/username/repo.git
   cd repo
   ```
2. **Copy file env jika ada:**
   ```sh
   cp .env.example .env
   ```
3. **Edit `.env` sesuai kebutuhan (khusus variabel DB, PORT, dll).**

4. **Jalankan aplikasi + database:**

   ```sh
   docker compose up --build
   ```

   Atau jika file Anda bernama `docker-compose.yml`:

   ```sh
   docker-compose up --build
   ```

5. **Akses API** di port yang sudah diatur (biasanya http://localhost:8080).

#### **Struktur Docker Compose Umum**

Contoh minimal `docker-compose.yml`:

```yaml
version: "3"
services:
  db:
    image: postgres:14
    ports:
      - "5432:5432"
    environment:
      POSTGRES_USER: cms
      POSTGRES_PASSWORD: cms
      POSTGRES_DB: cms
    volumes:
      - db_data:/var/lib/postgresql/data
  app:
    build: .
    ports:
      - "8080:8080"
    env_file:
      - .env
    depends_on:
      - db
volumes:
  db_data:
```

> **Catatan:** Pastikan konfigurasi database di `.env` sama dengan yang di `docker-compose.yml`.

---

### 2. **Menjalankan Manual (Tanpa Docker)**

#### **Persyaratan**

- Golang (>=1.20)
- PostgreSQL

#### **Langkah-langkah**

1. **Clone repository:**

   ```sh
   git clone https://github.com/username/repo.git
   cd repo
   ```

2. **Copy & edit file env:**

   ```sh
   cp .env.example .env
   ```

   Edit variabel DB sesuai setup PostgreSQL Anda.

3. **Install dependency:**

   ```sh
   go mod tidy
   ```

4. **Jalankan migrasi database:**

   ```sh
   go run cmd/migrate/migrate.go
   ```

5. **Jalankan server utama:**
   ```sh
   go run main.go
   ```
   Atau, jika entrypoint di folder `cmd/api/main.go`:
   ```sh
   go run cmd/api/main.go
   ```

---

## 📝 Catatan

- Pastikan database sudah berjalan & sesuai config sebelum menjalankan aplikasi.
- Untuk migrasi manual (tanpa Docker), buat database PostgreSQL lebih dulu sesuai setting di `.env`.
- Jika ada error constraint/index sudah ada, cek README bagian troubleshooting (atau lihat issue repo).

---

## 📚 Troubleshooting

- **ERROR: relation "xxx" already exists**  
  → Hapus constraint/index terkait di database, lalu coba migrate ulang.

- **Tidak bisa konek database (connection refused)**  
  → Cek lagi host, port, user, dan password di `.env` serta apakah service database sudah berjalan.

---
