# Chirpy

Chirpy is a REST API built with Go and PostgreSQL. It allows users to create accounts, authenticate, and publish short messages called chirps.

The project was built as part of the [Boot.dev](https://www.boot.dev/) Go course.

## Features

- User registration and login
- Password hashing
- JWT authentication
- Refresh token management and revocation
- Create, retrieve, and delete chirps
- Filter chirps by author
- Sort chirps by creation date
- Profanity filtering
- Chirpy Red account upgrades through authenticated Polka webhooks

## Technologies

- **Go** – HTTP server and application logic
- **PostgreSQL** – Database
- **SQLC** – Type-safe Go code generation from SQL queries
- **Goose** – Database migrations

## Requirements

- Go
- PostgreSQL
- Goose
- SQLC

## Setup

Clone the repository:

```bash
git clone https://github.com/arayakim/chirpy.git
cd chirpy
```

Create a `.env` file in the project root:

```env
DB_URL=your_postgres_connection_string
PLATFORM=dev
JWT_SECRET=your_jwt_secret
POLKA_KEY=your_polka_api_key
```

Apply the database migrations:

```bash
goose -dir sql/schema postgres "$DB_URL" up
```

Generate the database code:

```bash
sqlc generate
```

Start the server:

```bash
go run .
```

The server runs at `http://localhost:8080`.

## API Endpoints

### Health

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/healthz` | Check server health |

### Users and Authentication

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/users` | Create an account |
| PUT | `/api/users` | Update account details |
| POST | `/api/login` | Log in and receive tokens |
| POST | `/api/refresh` | Refresh an access token |
| POST | `/api/revoke` | Revoke a refresh token |

### Chirps

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/chirps` | Create a chirp |
| GET | `/api/chirps` | Retrieve chirps |
| GET | `/api/chirps/{chirpID}` | Retrieve a specific chirp |
| DELETE | `/api/chirps/{chirpID}` | Delete a chirp |

The chirp listing endpoint supports optional query parameters:

- `author_id` – Filter chirps by author.
- `sort` – Sort by creation date using `asc` or `desc`. Defaults to `asc`.

Example:

```text
GET /api/chirps?author_id=USER_ID&sort=desc
```

### Webhooks

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/polka/webhooks` | Process Polka account upgrade events |

Webhook requests require a valid Polka API key in the `Authorization` header.

### Admin

| Method | Endpoint | Description |
|---|---|---|
| GET | `/admin/metrics` | View server metrics |
| POST | `/admin/reset` | Reset metrics and delete users (development only) |

## Notes

- Protected endpoints require authentication using a Bearer token.
- Passwords are stored as hashes rather than plaintext.
- The admin reset endpoint is restricted to the development environment.
- Keep your `.env` file private and never commit API keys or secrets.

## License

This project was created for educational purposes as part of the Boot.dev Go course.
