# 🦄 Unicorn CRUD API

A **crazy little Go project** to manage your very own unicorn registry!
This API allows you to **create, read, update, and delete unicorns**, all in memory with a modular folder structure.

---

## 📂 Folder Structure

```
unicorn-api/
├── go.mod
├── main.go
├── controllers/       # API logic for each endpoint
├── models/            # Data models (Unicorn struct)
├── routes/            # Route definitions
└── storage/           # In-memory data storage
```

---

## ⚡ Features

* Create a new unicorn 🦄
* Get all unicorns 🌈
* Get a unicorn by ID 🔍
* Update a unicorn ✨
* Delete a unicorn ❌
* Proper Go project structure ready for future enhancements

---

## 🚀 Getting Started

### Prerequisites

* Go 1.20+ installed
* [Gin framework](https://github.com/gin-gonic/gin)

```bash
go get github.com/gin-gonic/gin
```

---

### Run the API

```bash
git clone <your-repo-url>
cd unicorn-api
go run main.go
```

The API runs on **[http://localhost:8080](http://localhost:8080)**

---

## 📌 API Endpoints

| Method | Endpoint        | Description          |
| ------ | --------------- | -------------------- |
| POST   | `/unicorns`     | Create a new unicorn |
| GET    | `/unicorns`     | Get all unicorns     |
| GET    | `/unicorns/:id` | Get unicorn by ID    |
| PUT    | `/unicorns/:id` | Update a unicorn     |
| DELETE | `/unicorns/:id` | Delete a unicorn     |

---

### Example: Create a Unicorn

```bash
curl -X POST http://localhost:8080/unicorns \
-H "Content-Type: application/json" \
-d '{"name":"Sparkle","color":"pink"}'
```

**Response:**

```json
{
  "id": 1,
  "name": "Sparkle",
  "color": "pink"
}
```

---

### Example: Get All Unicorns

```bash
curl http://localhost:8080/unicorns
```

**Response:**

```json
[
  {
    "id": 1,
    "name": "Sparkle",
    "color": "pink"
  }
]
```

---

## 🎨 Next Enhancements (Ideas)

* Add **SQLite or JSON storage** to persist unicorns
* Add **unit tests** for controllers
* Add **fun random unicorn facts** endpoint
* Validate **colors or names** (rainbow-only mode!) 🌈

---

## 📜 License

MIT License – free to use for unicorn enthusiasts everywhere 🦄
