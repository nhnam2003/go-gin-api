<div align="center">
  <h1>🎸 ChordMaster API</h1>
  <p>
    <strong>A Next-Generation Music Learning & Chord Progression Platform</strong>
  </p>
  <p>
    <i>Built with Go, Gin, GraphQL, and Clean Architecture</i>
  </p>

  <!-- Badges -->
  <p>
    <img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go" alt="Go" />
    <img src="https://img.shields.io/badge/Gin-Web_Framework-00ADD8?style=for-the-badge&logo=go" alt="Gin" />
    <img src="https://img.shields.io/badge/GraphQL-E10098?style=for-the-badge&logo=graphql" alt="GraphQL" />
    <img src="https://img.shields.io/badge/PostgreSQL-316192?style=for-the-badge&logo=postgresql" alt="PostgreSQL" />
  </p>
</div>

---

## 📖 About The Project

**ChordMaster** is a comprehensive backend API designed for a modern music web application. It goes beyond traditional chord-sharing sites like *HopAmChuan* or *Ultimate Guitar* by integrating structured guitar courses, dynamic chord progressions for songs from YouTube/MP3, and interactive community features.

This project is built from scratch strictly following **Clean Architecture** principles to ensure the codebase is highly maintainable, testable, and scalable.

### 🌟 Key Features (Vision)
- **🎼 Chord Progressions:** Advanced chord displays synchronized with YouTube or MP3 playback.
- **🎓 Guitar Courses:** Structured learning paths from beginner to advanced fingerstyle/solo techniques.
- **👤 User Management:** JWT-based authentication and profile management.
- **🎸 Community:** Users can submit their own chord arrangements, tab files, and discuss techniques.

---

## 🏗️ Architecture & Tech Stack

This project adopts **Clean Architecture**, separating concerns into 4 distinct layers:
1. **Domain:** Enterprise business rules (Entities & Ports).
2. **Use Cases:** Application business rules (Services).
3. **Delivery (Interfaces):** HTTP/GraphQL controllers (Gin + Gqlgen).
4. **Infrastructure:** External tools (PostgreSQL, GORM, JWT).

### Tech Stack
* **Language:** [Go (Golang)](https://go.dev/)
* **Web Framework:** [Gin](https://gin-gonic.com/)
* **GraphQL Engine:** [gqlgen](https://gqlgen.com/)
* **ORM:** [GORM](https://gorm.io/)
* **Database:** PostgreSQL
* **Live Reload:** [Air](https://github.com/air-verse/air)

---

## 🚀 Getting Started

Follow these instructions to set up the project locally.

### 1. Prerequisites
- Go 1.25 or higher
- PostgreSQL 17+ installed and running
- `make` (optional, for Linux/macOS)

### 2. Installation

Clone the repository and install dependencies:
```bash
git clone https://github.com/yourusername/go-gin-api.git
cd go-gin-api
go mod tidy
```

### 3. Environment Variables
Create a `.env` file in the root directory based on `.env.example` (or configure it manually):
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_super_secret_password
DB_NAME=go-gin-api
```

### 4. Database Setup
Create a PostgreSQL database matching the `DB_NAME` in your `.env`:
```sql
CREATE DATABASE "go-gin-api";
```

### 5. Running the Application

**Using Air (Hot-Reload) - Recommended for Development:**
```bash
air
```

**Using Makefile:**
```bash
make dev
```

**Standard Go Command:**
```bash
go run ./cmd/api/main.go
```

The server will start on `http://localhost:8080`.

---

## 🎮 Testing with GraphQL Playground

Once the server is running, visit **`http://localhost:8080/`** in your browser to access the GraphQL Playground.

### Sample Mutation: Register User
```graphql
mutation {
  register(
    name: "John Doe"
    email: "john@example.com"
    password: "securepassword123"
  ) {
    id
    name
    email
  }
}
```

---

## 📂 Project Structure

```text
go-gin-api/
├── cmd/
│   └── api/                  # Main entry point (Wiring all layers together)
├── domain/                   # Enterprise Business Logic
│   ├── entities/             # Core models (User, Song, Course)
│   └── ports/                # Interfaces (Repositories, UseCases)
├── usecases/                 # Application Business Logic
│   ├── auth/                 # Authentication logic
│   └── user/                 # User management logic
├── infrastructure/           # External Data Providers
│   ├── database/             # PostgreSQL connection & setup
│   └── repositories/         # GORM implementations of ports
├── internal/                 
│   ├── config/               # Configuration & Env Loading
│   └── delivery/             # Presentation Layer
│       ├── http/             # REST/Gin Handlers
│       └── graphql/          # GraphQL Schemas & Resolvers
├── utils/                    # Helper functions (JWT, Hash)
├── Makefile                  # Build commands
└── .air.toml                 # Hot-reload configuration
```

---
<div align="center">
  <i>Made with ❤️ by a passionate Gopher & Guitarist.</i>
</div>
