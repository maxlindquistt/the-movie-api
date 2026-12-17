# 🎬 The Movie API

A REST API for exploring and managing movie data, built with **Go**, **Gin**, **GORM** and **PostgreSQL**. It serves 190,000+ records from Kaggle's *The Movies Dataset*, with JWT authentication, filtering, pagination, HATEOAS links, Swagger docs and an automated Postman/Newman test suite.

![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-008ECF?logo=gin&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?logo=postgresql&logoColor=white)
![JWT](https://img.shields.io/badge/JWT-000000?logo=jsonwebtokens&logoColor=white)
![Swagger](https://img.shields.io/badge/Swagger-85EA2D?logo=swagger&logoColor=black)
![Postman](https://img.shields.io/badge/Postman-FF6C37?logo=postman&logoColor=white)

## Features

- **Full CRUD** on movies, plus read-only access to credits and ratings
- **JWT authentication** (HS256, 24h expiry) with bcrypt-hashed passwords protecting all write operations
- **Filtering & pagination** with metadata and `next`/`prev` links
- **HATEOAS** — responses include links to related resources (`self`, `credits`, `ratings`)
- **Consistent error format** with proper HTTP status codes
- **Interactive API docs** generated with Swaggo / Swagger UI
- **Automated tests** with Postman + Newman, run in CI on every push
- **Seed script** that imports and cleans the raw CSV dataset

## Dataset

[The Movies Dataset](https://www.kaggle.com/datasets/rounakbanik/the-movies-dataset) from Kaggle:

| File | Rows | Resource |
|---|---|---|
| `movies_metadata.csv` | 45,573 | Movies (CRUD) |
| `credits.csv` | 45,477 | Credits (read-only) |
| `ratings_small.csv` | 100,005 | Ratings (read-only) |

## Endpoints

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| `POST` | `/users/register` | | Register a new user |
| `POST` | `/users/login` | | Log in and receive a JWT |
| `GET` | `/movies` | | List movies (filterable, paginated) |
| `GET` | `/movies/:id` | | Get a single movie |
| `POST` | `/movies` | 🔒 | Create a movie |
| `PUT` | `/movies/:id` | 🔒 | Update a movie |
| `DELETE` | `/movies/:id` | 🔒 | Delete a movie |
| `GET` | `/credits` | | List credits |
| `GET` | `/credits/:id` | | Get credits for a movie |
| `GET` | `/ratings` | | List ratings (filterable, paginated) |
| `GET` | `/ratings/:id` | | Get a single rating |

Protected endpoints require an `Authorization: Bearer <token>` header.

### Query parameters

| Endpoint | Parameters |
|---|---|
| `/movies` | `title`, `genre`, `language`, `release_year`, `page`, `limit` |
| `/ratings` | `movieId`, `userId`, `page`, `limit` |

```
GET /movies?genre=comedy&release_year=1995&page=2&limit=10
```

### Errors

All errors share the same shape:

```json
{ "error": "descriptive message" }
```

Status codes used: `200`, `201`, `400`, `401`, `404`, `500`.

## Getting Started

### Prerequisites

- Go 1.26+
- PostgreSQL

### Setup

1. Clone the repo:
   ```bash
   git clone https://github.com/maxlindquistt/the-movie-api.git
   cd the-movie-api
   ```
2. Create a `.env` file in the project root:
   ```env
   DATABASE_CONNECTION_STRING=postgres://user:password@localhost:5432/movies?sslmode=disable
   JWT_SECRET=your-secret
   PORT=8080
   ```
3. Run the server:
   ```bash
   go run main.go
   ```
   The database is migrated and seeded from the CSV files in `data/` on startup. The seed can also be run on its own with `go run seed/seed.go`.

4. Open the Swagger docs at http://localhost:8080/swagger/index.html

## Testing

The Postman collection contains success and failure cases for every resource. Run it with Newman:

```bash
newman run postman_collection.json -e production.postman_environment.json
```

See [TESTING.md](TESTING.md) for details.

## Project Structure

```
├── config/        # Database connection
├── controllers/   # Request handlers
├── middleware/    # JWT auth middleware
├── models/        # GORM models
├── routes/        # Route definitions
├── seed/          # CSV import / seeding
├── data/          # Raw dataset CSVs
└── main.go        # Entry point
```

## Design Notes

- **JWT over sessions** keeps the API stateless and easy to scale horizontally; the trade-off is that tokens can't easily be revoked before they expire.
- **Middleware-based auth** keeps authentication logic in one place instead of spread across handlers.
- **Declarative filter rules** make it easy to add new `/movies` filters without touching the query logic.
- **Sequence repair after seeding** makes sure newly created movies get valid IDs after bulk-importing rows with explicit IDs.

## What I Learned

The hardest parts were dealing with inconsistent CSV formatting during seeding, keeping ID sequences correct after bulk imports, and writing tests that stay stable across repeated runs. The project taught me how to structure a Go REST API with Gin middleware, JWT, GORM and Swagger, and showed how much automated API tests help catch regressions.

**Next steps:** stricter validation schemas, better handling of edge cases in pagination/filter parameters, and more negative tests for malformed input.

## Acknowledgements

- [Kaggle — The Movies Dataset](https://www.kaggle.com/datasets/rounakbanik/the-movies-dataset)
- Originally built as a course project for 1DV027 at Linnaeus University
