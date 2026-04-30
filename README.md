# API Design Assignment

## Project Name

Movie Dataset REST API

## Objective

Design and develop a robust, well-documented API (REST or GraphQL) that allows users to retrieve and manage information from a dataset of your choice. The API must include JWT authentication, automated testing via Postman/Newman in a CI/CD pipeline, and be publicly deployed.

Choose a dataset (10000+ data points) that interests you — it should include at least one primary CRUD resource and two additional read-only resources. Sources like [Kaggle](https://www.kaggle.com/datasets), public APIs, or CSV files work well. Pick something you find interesting, as you will reuse this API in the next assignment (WT dashboard).

This project is a REST API built with Go, Gin, GORM, and PostgreSQL around a movie dataset from Kaggle (The Movies Dataset). It exposes one primary CRUD resource (`movies`) and two secondary read-only resources (`credits` and `ratings`).

Users can browse and filter large movie/rating collections with pagination, read related credit/rating data, and perform write operations on movies after authenticating with JWT.

## Implementation Type

REST

## Links and Testing

| | URL / File |
|---|---|
| **Production API** | https://cu2145.camp.lnu.se/ |
| **API Documentation** | https://cu2145.camp.lnu.se/swagger/index.html |
| **Postman Collection** | `*.postman_collection.json` |
| **Production Environment** | `production.postman_environment.json` |

**Examiner can verify tests in one of the following ways:**

1. **CI/CD pipeline** — check the pipeline output in GitLab for test results.
2. **Run manually** — no setup needed:
   ```
   export NODE_EXTRA_CA_CERTS=certs/LNU_FTK_Campus_Root_CA_2025.crt
   newman run postman_collection.json -e production.postman_environment.json
   ```

## Dataset

This API uses **The Movies Dataset** from Kaggle (CSV-based movie metadata, credits, and ratings). The seed process ingests the CSV files in `data/` and stores them in PostgreSQL.

- `movies_metadata.csv` (45,573 rows)
- `credits.csv` (45,477 rows)
- `ratings_small.csv` (100,005 rows)

| Field | Description |
|---|---|
| **Dataset source** | Kaggle — The Movies Dataset |
| **Primary resource (CRUD)** | Movies |
| **Secondary resource 1 (read-only)** | Credits |
| **Secondary resource 2 (read-only)** | Ratings |


## Seeding

To run the seed script (Database already seeded, Do not run if not neccesary):
   ```
   go run seed/seed.go
   ```

## Design Decisions

### Authentication

Authentication is implemented with email/password registration and login endpoints (`/users/register`, `/users/login`). Passwords are hashed with `bcrypt`, and login returns a signed JWT (HS256) with user claims and a 24-hour expiration.

Protected endpoints (`POST /movies`, `PUT /movies/:id`, `DELETE /movies/:id`) use middleware that validates `Authorization: Bearer <token>` and returns `401` on missing/invalid/expired tokens.

Why this approach:
- JWT keeps the API stateless and simple to deploy horizontally.
- `bcrypt` ensures credentials are never stored in plaintext.
- Middleware-based protection keeps auth concerns centralized.

Alternatives and trade-offs:
- Server-side sessions: easier token revocation but adds state/store complexity.
- OAuth2/OpenID Connect: stronger ecosystem integration, but more setup overhead for this course scope.
- API keys: simple but weaker user-level security and rotation patterns compared to JWT + credentials.

### API Design

**REST students:**

HATEOAS is implemented in movie responses by returning related links in each payload (for example `self`, `credits`, `ratings`) and pagination navigation links (`next`, `prev`). This helps clients discover valid follow-up actions without hardcoding endpoint paths.

Resource URL and method design:
- `POST /users/register` and `POST /users/login` for authentication flows.
- `GET /movies`, `GET /movies/:id` for public movie reads.
- `POST /movies`, `PUT /movies/:id`, `DELETE /movies/:id` for authenticated movie writes.
- `GET /credits`, `GET /credits/:id` and `GET /ratings`, `GET /ratings/:id` for read-only secondary resources.

Status codes are used consistently:
- `200` for successful reads/updates/deletes.
- `201` for successful resource creation.
- `400` for invalid payloads or malformed requests.
- `401` for authentication failures.
- `404` when a requested resource does not exist.

**GraphQL students:**
- Not applicable in this project (REST implementation).

### Error Handling

Errors are returned as JSON with a consistent shape:

```json
{
   "error": "descriptive message"
}
```

The API returns appropriate HTTP status codes (`400`, `401`, `404`, `500`) and keeps error messages explicit enough for API clients and Postman tests.

## Core Technologies Used

- **Go**: fast, simple, and well suited for backend API development.
- **Gin**: lightweight HTTP framework with clear routing and middleware support.
- **GORM**: ORM for database operations, migration support, and query composition.
- **PostgreSQL**: reliable relational database for structured movie/ratings data.
- **JWT (`golang-jwt/jwt/v5`)**: stateless authentication for protected endpoints.
- **bcrypt (`x/crypto/bcrypt`)**: secure password hashing.
- **Swaggo / Swagger UI**: generated interactive API documentation.
- **Postman + Newman**: automated API test execution for local and CI validation.


## Reflection

The most difficult parts were handling inconsistent CSV formatting during seeding, keeping IDs/sequences safe after bulk imports, and creating test flows that remain stable across repeated runs.

I learned how to combine Gin middleware, JWT auth, GORM, and Swagger in a clean REST structure, and how valuable automated API tests are for preventing regressions.

If I were to continue this project, I would standardize validation/error schemas further, improve edge-case handling for pagination/filter parameters, and add a broader negative-test suite around malformed query inputs.

## Acknowledgements

- Kaggle: The Movies Dataset (source data).
- LNU 1DV027 course materials and assignment requirements.
- Gin, GORM, Swaggo, PostgreSQL, and Postman/Newman documentation.

## Requirements

See [all requirements in Issues](../../issues/). Close issues as you implement them. Create additional issues for any custom functionality. See [TESTING.md](TESTING.md) for detailed testing requirements.

### Functional Requirements — Common

| Requirement | Issue | Status |
|---|---|---|
| Data acquisition — choose and document a dataset (1000+ data points) | [#1](../../issues/1) | :white_check_mark: |
| Full CRUD for primary resource, read-only for secondary resources | [#2](../../issues/2) | :white_check_mark: |
| JWT authentication for write operations | [#3](../../issues/3) | :white_check_mark: |
| Error handling (400, 401, 404 with consistent format) | [#4](../../issues/4) | :white_check_mark: |
| Filtering and pagination for large result sets | [#17](../../issues/17) | :white_check_mark: |

### Functional Requirements — REST

| Requirement | Issue | Status |
|---|---|---|
| RESTful endpoints with proper HTTP methods and status codes | [#12](../../issues/12) | :white_check_mark: |
| HATEOAS (hypermedia links in responses) | [#13](../../issues/13) | :white_check_mark: |

### Functional Requirements — GraphQL

| Requirement | Issue | Status |
|---|---|---|
| Queries and mutations via single `/graphql` endpoint | [#14](../../issues/14) | :white_large_square: |
| At least one nested query | [#15](../../issues/15) | :white_large_square: |
| GraphQL Playground available | [#16](../../issues/16) | :white_large_square: |

### Non-Functional Requirements

| Requirement | Issue | Status |
|---|---|---|
| API documentation (Swagger/OpenAPI or Postman) | [#6](../../issues/6) | :white_check_mark: |
| Automated Postman tests (20+ test cases, success + failure) | [#7](../../issues/7) | :white_check_mark: |
| CI/CD pipeline running tests on every commit/MR | [#8](../../issues/8) | :white_check_mark: |
| Seed script for sample data | [#5](../../issues/5) | :white_check_mark: |
| Code quality (consistent standard, modular, documented) | [#10](../../issues/10) | :white_check_mark: |
| Deployed and publicly accessible | [#9](../../issues/9) | :white_check_mark: |
| Peer review reflection submitted on merge request | [#11](../../issues/11) | :white_large_square: |


