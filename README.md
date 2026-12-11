# Course API

## Summary

Course API is a backend service for managing an online course catalog. Each course has a name, a price and an author (full name and website). Clients talk to it over plain HTTP with JSON, so it works with any frontend, mobile app, or tool like Bruno or Postman.

What it can do:

- **Manage courses**: create, list, view, update and delete courses, one at a time or all at once.
- **Persist data**: everything is stored in MongoDB, so courses survive restarts.
- **Export**: one call saves the whole catalog to a JSON file for backup or sharing.
- **Handle errors cleanly**: it returns proper HTTP status codes and times out instead of hanging if the database is unreachable.

It is built with Go, the gorilla/mux router and the official MongoDB driver. The API, MongoDB and Keycloak all run in Docker.

Try the routes with the examples in [RouteTest/Test.md](RouteTest/Test.md).

## Run it

### Option 1: Docker Compose (recommended)

Starts the API, MongoDB and Keycloak together. Requires Docker Desktop. From the project root:

```powershell
docker compose up -d --build
```

| Service | URL / port | Notes |
| --- | --- | --- |
| API (`course-api`) | `http://localhost:4000` | Starts after MongoDB is healthy |
| MongoDB (`GoMongodb`) | `localhost:27017` | Data kept in the `mongo-data` volume |
| Keycloak | `http://localhost:8080` | Dev mode, admin / admin (local testing only) |

| Action | Command |
| --- | --- |
| Logs | `docker compose logs -f app` |
| Stop (keeps data) | `docker compose down` |
| Stop and delete data | `docker compose down -v` |

Inside Docker the API finds MongoDB through the `MONGO_URI` environment variable (`mongodb://mongo:27017`).

### Option 2: Run Go locally

1. Start MongoDB only: `docker compose up -d mongo` (or see [docker/mongo/README.md](docker/mongo/README.md)).
2. From the project root:

```powershell
go run .
```

With no `MONGO_URI` set, the API connects to `mongodb://localhost:27017`. It listens on `http://localhost:4000`.

More detail: [docker/app/README.md](docker/app/README.md), [docker/mongo/README.md](docker/mongo/README.md), [docker/keycloak/README.md](docker/keycloak/README.md).

## Routes

| Method | Path | What it does |
| --- | --- | --- |
| GET | `/` | Home / health message |
| GET | `/course` | List all courses |
| GET | `/course/{id}` | Get one course |
| POST | `/course` | Create a course |
| PUT | `/course/{id}` | Update a course |
| DELETE | `/course/{id}` | Delete a course |
| DELETE | `/course` | Delete all courses |
| GET | `/save` | Save all courses to `files/courses.json` |

## Architecture

```
  Client (Bruno / Postman)
            |
            |  HTTP (JSON)
            v
  +-----------------------+
  |  main.go              |   router (gorilla/mux), port 4000
  +-----------------------+
            |
            v
  +-----------------------+
  |  controller/          |   one handler per route
  +-----------------------+
        |           |
        v           v
  +-----------+  +-----------+
  | model/    |  | database/ |   Mongo connection
  | Course,   |  | db.go     |
  | Author    |  +-----------+
  +-----------+        |
                       v
                 +-----------+
                 |  MongoDB  |   db: coursedb, collection: Courses
                 +-----------+

  /save also writes  --->  files/courses.json
```

## Project structure

| Folder / file | Purpose |
| --- | --- |
| `main.go` | Starts the DB connection and the HTTP server, defines routes |
| `controller/` | Handlers for each route |
| `model/` | `Course` and `Author` structs |
| `database/` | MongoDB connection (`MONGO_URI` env var, default localhost) |
| `middleware/` | Keycloak token verification helpers |
| `docker/` | Dockerfiles for the API, MongoDB and Keycloak |
| `docker-compose.yml` | Runs the API, MongoDB and Keycloak together |
| `files/` | Output of the `/save` route |
| `RouteTest/` | Request examples for Bruno / Postman |
