<div align="center">
  <h1>🎸 May Guitar Center</h1>
  <p>
    <strong>A Next-Generation Music Learning & Chord Progression Platform</strong>
  </p>
  <p>
    <i>Built with Go, Gin, Firebase Firestore, and Clean Architecture</i>
  </p>

  <!-- Badges -->
  <p>
    <img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=for-the-badge&logo=go" alt="Go" />
    <img src="https://img.shields.io/badge/Gin-Web_Framework-00ADD8?style=for-the-badge&logo=go" alt="Gin" />
    <img src="https://img.shields.io/badge/Firebase-Firestore-FFCA28?style=for-the-badge&logo=firebase" alt="Firebase" />
    <img src="https://img.shields.io/badge/JWT-Authentication-000000?style=for-the-badge&logo=json-web-tokens" alt="JWT" />
  </p>
</div>

---

## 📖 About The Project

**ChordMaster** is a backend API for a modern music web application. It supports user registration, authentication, and profile management while using a clean architecture structure to separate business logic and delivery concerns.

This project is built using **Gin** and **Firebase Firestore**, with JWT-based authentication and a REST interface.

### 🌟 Key Features
- **👤 User Management:** Register, login, update, and delete users.
- **🔐 JWT Authentication:** Token-based auth for protected endpoints.
- **☁️ Firebase Firestore:** Cloud-hosted document database for user storage.
- **🧩 Clean Architecture:** Separate services, repositories, middleware, and HTTP delivery.

---

## 🏗️ Architecture & Tech Stack

This project separates concerns into layers:
1. **Domain:** Models and business entities.
2. **Use Cases:** Service logic for authentication and user management.
3. **Delivery:** HTTP controllers using Gin.
4. **Infrastructure:** Firebase Firestore repository implementation.

### Tech Stack
* **Language:** Go 1.25+
* **Web Framework:** Gin
* **Database:** Firebase Firestore
* **Auth:** JWT

---

## 🚀 Getting Started

Follow these instructions to set up the project locally.

### 1. Prerequisites
- Go 1.25 or higher
- Firebase project with Firestore enabled
- Service account JSON credentials

### 2. Installation

Clone the repository and install dependencies:
```bash
git https://github.com/nhnam2003/MayCenterGuitar-backend.git
cd backend
go mod tidy
```

### 3. Environment Variables
Create a `.env` file in the root directory with the following values:
```env
# Firebase Admin configuration for server-side Firestore access
FIREBASE_PROJECT_ID=your-firebase-project-id
GOOGLE_APPLICATION_CREDENTIALS=/path/to/service-account.json

# JWT secret used for signing tokens
JWT_SECRET=your_jwt_secret
```

> Note: This backend uses the Firebase Admin SDK with a service account JSON file, so you do not need to set all Firebase web client keys like apiKey, authDomain, or projectId separately.

### 4. Running the Application

Run the server with:
```bash
go run ./cmd/api/main.go
```

The server will start on `http://localhost:8080`.

---

## 🚧 API Endpoints

The API now uses REST endpoints instead of GraphQL.

- `POST /register` - register a new user
- `POST /login` - login and receive JWT
- `GET /users/:id` - get user by ID
- `PUT /users/:id` - update user name
- `DELETE /users/:id` - delete user
- `GET /me` - get the authenticated user profile

### Authentication
Use the `Authorization: Bearer <token>` header for protected endpoints.

---
---

<div align="center">
  <i>Made with ❤️ by a passionate Gopher & Guitarist.</i>
</div>
