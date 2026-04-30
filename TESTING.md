# Testing Guide

This document describes how testing is implemented for this REST API project and how to run the automated checks locally and in CI.

## Scope

The automated test suite validates the main API flows for:

- Authentication
- Movies CRUD workflow
- Credits read endpoints
- Ratings read endpoints

The suite is implemented in Postman and executed with Newman.

## Collection Overview

Collection file:

- postman_collection.json

Environment file:

- production.postman_environment.json

Current suite metrics:

- 11 requests
- 51 Postman assertions
- 4 top-level folders: Auth, Movies, Credits, Ratings

## Endpoints Covered

### Auth

- POST /users/register
- POST /users/login

### Movies

- POST /movies
- GET /movies
- GET /movies/:id
- PUT /movies/:id
- DELETE /movies/:id

### Credits

- GET /credits
- GET /credits/:id

### Ratings

- GET /ratings
- GET /ratings/:id

## Test Strategy

The collection validates both successful and failure-oriented behavior.

Covered assertion types include:

- Correct HTTP status codes (200, 201, and expected non-401/non-404 checks in valid flows)
- JSON response structure and key fields
- Response time checks (under 2000 ms)
- Authentication token generation and reuse
- Request chaining by storing IDs between requests

Failure-oriented checks in this collection are mainly implemented as guard assertions in successful flows (for example, asserting a valid authenticated request is not 401 and a valid existing resource is not 404).

## Dynamic Test Data and Variables

The suite avoids static auth data by generating random registration emails in a pre-request script.

Environment variables used by the collection:

- baseUrl
- authToken
- movieId
- creditId
- ratingId
- reg_email
- reg_password

Flow dependencies:

1. Register creates a unique user.
2. Login stores authToken.
3. Create Movie stores movieId.
4. Update/Delete use movieId.

## Running Tests Locally

### Prerequisites

- Node.js and npm installed
- Newman installed globally or available through npx

Install Newman globally:

```bash
npm install -g newman
```

### Run against production environment

Bash:

```bash
export NODE_EXTRA_CA_CERTS=certs/LNU_FTK_Campus_Root_CA_2025.crt
newman run postman_collection.json -e production.postman_environment.json
```

PowerShell:

```powershell
$env:NODE_EXTRA_CA_CERTS = "certs/LNU_FTK_Campus_Root_CA_2025.crt"
newman run postman_collection.json -e production.postman_environment.json
```

## CI Usage

The same Newman command can be executed in CI to validate API behavior on every push and merge request.

Recommended CI step:

```bash
newman run postman_collection.json -e production.postman_environment.json
```

If your CI environment requires trusting the local certificate chain, set NODE_EXTRA_CA_CERTS there as well.

## Summary

Testing is automated, repeatable, and environment-driven, with randomized registration data and token/ID chaining. The suite is ready for local execution and CI integration via Newman.
