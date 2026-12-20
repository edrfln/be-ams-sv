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

## Endpoints

TODO

## Design decisions

TODO
