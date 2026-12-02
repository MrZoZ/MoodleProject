# Course API

## Summary

Course API is a backend service for managing an online course catalog. Each course has a name, a price and an author (full name and website). Clients talk to it over plain HTTP with JSON, so it works with any frontend, mobile app, or tool like Bruno or Postman.

What it can do:

- **Manage courses**: create, list, view, update and delete courses, one at a time or all at once.
- **Persist data**: everything is stored in MongoDB, so courses survive restarts.
- **Export**: one call saves the whole catalog to a JSON file for backup or sharing.
- **Handle errors cleanly**: it returns proper HTTP status codes and times out instead of hanging if the database is unreachable.

It is built with Go, the gorilla/mux router and the official MongoDB driver. MongoDB runs in Docker.

Try the routes with the examples in [RouteTest/Test.md](RouteTest/Test.md).

## Run it

1. Start MongoDB (see [docker/mongo/README.md](docker/mongo/README.md)).
2. From the project root:

```powershell
go run .
```

The API listens on `http://localhost:4000`.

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
| `database/` | MongoDB connection |
| `docker/` | Docker setup for MongoDB and Keycloak |
| `files/` | Output of the `/save` route |
| `RouteTest/` | Request examples for Bruno / Postman |
