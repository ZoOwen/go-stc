# go-stc

```text
      _   ___   _
    _| |_|   |_| |_
   |   _.-----._   |                             _
  _|  /    |    \  |_       __ _  ___        ___| |_ ___
 |   |  _  | .-. |   |     / _` |/ _ \ _____/ __| __/ __|
 |_  | (o) | [+] |  _|    | (_| | (_) |_____\__ \ || (__
  _| |    (_)====| |_      \__, |\___/      |___/\__\___|
 |   |    |_|-||-|   |     |___/
 |_   \    | == /   _|
   |   '-._|_.-'   |      STANDARD TEMPLATE CONSTRUCT
   |_   _     _   _|      Go REST API generator  v1.0.0
     |_| |___| |_|
```

**go-stc** (Standard Template Construct) generates ready-to-run REST APIs in Go. One command creates a project with register, login and JWT authentication. Another adds complete CRUD resources to it.

Generated projects use [Gin](https://github.com/gin-gonic/gin), MySQL through `database/sql` (no ORM), and Docker Compose.

## Requirements

- [Go](https://go.dev/dl/) 1.25 or newer
- [Docker](https://www.docker.com/products/docker-desktop/), to run the generated API and its MySQL database

## Install

```bash
go install github.com/zoowen/go-stc/cmd/go-stc@latest
go-stc version
```

Run the same `go install` command again to update.

If `go-stc` is not recognized, add Go's bin folder to your `PATH` and open a new terminal. It is `%USERPROFILE%\go\bin` on Windows and `$HOME/go/bin` on Linux and macOS.

## Quick start

Create a project and add a resource. Both commands ask for what they need:

```bash
go-stc new
cd toko-api        # the project name you entered
go-stc crud
```

![go-stc crud asking for the fields of a products resource](docs/demo.png)

Start the API and MySQL:

```bash
docker compose up -d --build
```

Open <http://localhost:8080/health>. The API is ready when it returns `"success": true`.

Register a user to get a token, then send it with every protected request:

```bash
curl -H "Content-Type: application/json" \
  -d '{"name":"Budi","email":"budi@example.com","password":"rahasia123"}' \
  http://localhost:8080/api/v1/auth/register

curl -H "Authorization: Bearer <token>" http://localhost:8080/api/v1/users/me
```

## Commands

| Command | Description |
|---|---|
| `go-stc new` | Create a project interactively |
| `go-stc new <name> [-module <path>]` | Create a project in one line |
| `go-stc crud` | Add a resource interactively, inside a project |
| `go-stc crud <resource> <field:type>...` | Add a resource in one line, inside a project |
| `go-stc version` | Show the version |
| `go-stc help` | Show help |

Example:

```bash
go-stc new toko-api -module github.com/user/toko-api
cd toko-api
go-stc crud categories name:string
go-stc crud products name:string price:int "description:text?" category:ref=categories
```

### Field types

| Type | Value |
|---|---|
| `string` | Short text, up to 255 characters |
| `text` | Long text |
| `int` | Whole number |
| `float` | Decimal number |
| `bool` | `true` or `false` |
| `ref=<resource>` | Relation to a resource that already exists |

Add `?` after the type to make a field optional, as in `price:int?`. Empty optional fields are stored as `null`.

### Relations

`category:ref=categories` creates a `category_id` field. The API only accepts a category that exists and belongs to the same user. Choose what happens when that category is deleted:

| Field | When the category is deleted |
|---|---|
| `category:ref=categories` | Blocked with `409` while still in use |
| `category:ref=categories:cascade` | Related items are deleted too |
| `category:ref?=categories:setnull` | `category_id` becomes `null` |

## What you get

Every project includes:

| Endpoint | Description |
|---|---|
| `POST /api/v1/auth/register` | Create an account, returns a token and the user |
| `POST /api/v1/auth/login` | Log in, returns a token and the user |
| `GET /api/v1/users/me` | The logged-in user |
| `GET /health` | API and database status |

Every resource adds these, using `products` as the example:

| Endpoint | Description |
|---|---|
| `GET /api/v1/products?limit=20&offset=0` | List, up to 100 per page |
| `POST /api/v1/products` | Create |
| `GET /api/v1/products/:id` | Read |
| `PUT /api/v1/products/:id` | Replace; omitted optional fields become `null` |
| `DELETE /api/v1/products/:id` | Delete |

Resource endpoints require a Bearer token, and users can only access their own data.

All responses share one format:

```json
{ "success": true, "message": "product created", "data": {} }
{ "success": false, "message": "validation failed", "errors": { "name": "is required" } }
```

## Project structure

Each request goes through `handler → service → repository`:

```text
toko-api/
├── cmd/api/              Entry point
├── internal/
│   ├── handler/          HTTP requests, responses and status codes
│   ├── service/          Business logic
│   ├── repository/       SQL queries
│   ├── model/            Data and request structs, validation rules
│   ├── router/           Routes and dependency wiring
│   ├── middleware/       JWT authentication and CORS
│   ├── config/           Environment variables
│   └── database/         MySQL connection
├── pkg/                  JWT and response helpers
├── migrations/           SQL files that create the tables
├── docker-compose.yml
└── .env
```

A `products` resource lives in `product.go` inside `handler`, `service`, `repository` and `model`. The generated code is yours to edit. Keep the `go-stc:` comments in `router.go`, because `go-stc crud` uses them to register new routes.

## Configuration

`go-stc new` writes a `.env` file with a random database password and JWT secret. It is ignored by Git.

| Variable | Default | Description |
|---|---|---|
| `APP_ENV` | `development` | Set to `production` for Gin's release mode |
| `APP_PORT` | `8080` | API port |
| `CORS_ORIGINS` | `*` | Comma-separated allowed origins; restrict this in production |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASS`, `DB_NAME` | | MySQL connection |
| `JWT_SECRET` | random | Key that signs the tokens |
| `JWT_TTL_HOURS` | `24` | Token lifetime in hours |

## Adding resources to an existing database

MySQL only runs the files in `migrations/` when the database is first created. If you add a resource later, run its new migration file yourself.

During development you can recreate the database instead. **This deletes all of its data:**

```bash
docker compose down -v
docker compose up -d --build
```

## Limitations

These are not supported yet:

- Date and time fields
- File uploads
- Roles, such as admin, and data shared between users
- Search, filtering and sorting
- Changing or removing a generated resource; edit its files and write a new migration instead

## Development

The API code in this repository is the template itself, embedded by `template.go`. CRUD templates are in `internal/generator/templates/`.

```bash
git clone https://github.com/ZoOwen/go-stc.git
cd go-stc
go test ./...
go install ./cmd/go-stc
```

## License

Released under the [MIT License](LICENSE).

The theme is a fan tribute to Warhammer 40,000. This project is not affiliated with or endorsed by Games Workshop.
