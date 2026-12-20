# Article Service

REST API for articles, built with Go and MySQL.

## Requirements

- Go (version in `go.mod`)
- Docker

## Setup

```bash
cp .env.example .env   # then set DB_PASSWORD
make up                # start MySQL
make migrate           # create the database and tables
make run               # start the API
```

`GET /healthz` returns 200 when the API can reach MySQL.

For development, `make dev` restarts the API when the code changes. It needs [Air](https://github.com/air-verse/air): `go install github.com/air-verse/air@latest`.

Run the tests with `make test`, and stop MySQL with `make down`.

## Project structure

```
main.go                  entry point
internal/
  console/               commands: server, migrate
  config/                settings from environment variables
  database/              MySQL connection
  delivery/rest/         router, HTTP handlers, CORS middleware
  modules/article/       model, repository (SQL), service (validation)
  intl/                  message keys and language selection
lang/                    English and Indonesian messages
migration/               SQL migrations
```

## Endpoints

| Method | URL | Description | Success |
|---|---|---|---|
| POST | `/article/` | Create an article | 201 `{}` |
| GET | `/article/<limit>/<offset>` | List articles, newest first | 200 array |
| GET | `/article/<id>` | Get one article | 200 object |
| PUT | `/article/<id>` | Update an article | 200 `{}` |
| DELETE | `/article/<id>` | Delete an article | 200 `{}` |

Body for create and update:

| Field | Rules |
|---|---|
| `title` | required, 20 to 200 characters |
| `content` | required, 200 to 16,000 characters |
| `category` | required, 3 to 100 characters |
| `status` | required: `publish`, `draft` or `thrash` |

### Errors

```json
{
  "code": "article_not_found",
  "error": "Article not found"
}
```

Validation errors also have a message for each invalid field:

```json
{
  "code": "validation_failed",
  "error": "Some fields need your attention",
  "fields": {
    "title": "Please enter at least 20 characters"
  }
}
```

| Status | `code` |
|---|---|
| 400 | `invalid_json`, `invalid_id`, `invalid_limit`, `invalid_offset`, `invalid_status` |
| 404 | `article_not_found` |
| 413 | `body_too_large` |
| 422 | `validation_failed` |
| 500 | `internal_error` |

Use `code` in program logic, because it never changes with the language. `error` and `fields` are for showing to people. They are in English by default, or in Indonesian with `Accept-Language: id`.

## Postman

Import `postman/article-service.postman_collection.json` and run the requests in order. Create stores the new id for the requests after it. Change the `base_url` collection variable if the API is not on `http://localhost:8080`.

## Bruno

Open the `bruno/` folder as a collection and select the `LOC` environment. It has the same requests as the Postman collection.

Run the `Sample data` folder to add 12 published, 3 draft and 2 trashed articles. Each run adds them again.

## Design decisions

- `docs/schema.sql` is the manual version of the table. `make migrate` creates the same database and table from Go. Use one or the other on an empty server.
- Responses include `id`, so the frontend can edit and delete articles.
- The list accepts an optional `?status=` filter and returns the total in the `X-Total-Count` header, for tabs and pagination. `limit` is at most 100.
- Create returns the new article's URL in the `Location` header, so the body stays `{}` as specified.
- Update uses PUT and delete uses DELETE, because POST on the same URL could not tell them apart.
- Moving an article to the trash is an update with status `thrash`. DELETE removes it permanently.
- The maximum lengths are not in the brief. They keep values within the column sizes.
- Error messages are localized in the backend, so a frontend can show them as they are.
- `CORS_ORIGIN` sets which frontend may call the API from a browser.
