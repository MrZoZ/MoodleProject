# Course API with Docker

The [Dockerfile](Dockerfile) in this folder builds the Go API into a small image. It is a two-stage build: the first stage compiles the binary with Go, the second copies only the binary into a tiny Alpine image.

## Why in Docker?

Containers on the same Docker network reach each other **by name**, not `localhost`. The API container talks to MongoDB at `mongodb://GoMongodb:27017`.

## Requirements

- Docker Desktop installed and running
- The MongoDB image built (see [../mongo/README.md](../mongo/README.md))

## 1. Build the image

The build context must be the **project root** (the Dockerfile needs `go.mod` and the source). Run from the project root:

```powershell
docker build -f docker/app/Dockerfile -t my-app .
```

## 2. Create a shared network (once)

```powershell
docker network create moodle-net
```

## 3. Start MongoDB on that network

```powershell
docker run -d --name GoMongodb --network moodle-net -p 27017:27017 -v mongo-data:/data/db my-mongo
```

If `GoMongodb` already exists, remove it first with `docker rm -f GoMongodb`.

## 4. Run the API

```powershell
docker run -d --name course-api --network moodle-net -p 4000:4000 -e MONGO_URI=mongodb://GoMongodb:27017 my-app
```

- `--network moodle-net` lets it find `GoMongodb` by name
- `-p 4000:4000` makes the API available at `http://localhost:4000`
- `-e MONGO_URI=...` tells the API where MongoDB is (this is also the default in the Dockerfile)

## 5. Check it

```powershell
docker logs course-api
```

Then open <http://localhost:4000/course> or use the examples in [../../RouteTest/Test.md](../../RouteTest/Test.md).

## Docker Compose (easier)

[docker-compose.yml](../../docker-compose.yml) in the project root starts MongoDB, Keycloak and the API together, on one shared network. From the project root:

```powershell
docker compose up -d --build
```

| Action | Command |
| --- | --- |
| Logs | `docker compose logs -f app` |
| Stop (keeps data) | `docker compose down` |
| Stop and delete data | `docker compose down -v` |

If you already started the containers by hand, remove them first: `docker rm -f course-api GoMongodb keycloak`.

## Running without Docker

`go run .` still works. With no `MONGO_URI` set it uses `mongodb://localhost:27017`.

## Everyday commands

| Action | Command |
| --- | --- |
| Stop | `docker stop course-api` |
| Start again | `docker start course-api` |
| View logs | `docker logs -f course-api` |
| Rebuild after code changes | `docker build -f docker/app/Dockerfile -t my-app .` then `docker rm -f course-api` and run step 4 again |
| Remove the container | `docker rm -f course-api` |

## Troubleshooting

- **`cannot reach MongoDB at ...`**: the API is not on the same network as Mongo, or Mongo is not running. Check `docker ps` and that both containers use `--network moodle-net`.
- **`localhost:27017` in the error inside Docker**: `MONGO_URI` was not applied, so rebuild the image.
- **Port 4000 already in use**: stop `go run .` or use another host port, e.g. `-p 4001:4000`.
- **Saved file disappears**: `/save` writes to `/app/files` inside the container, so it is lost when the container is removed. Add `-v course-files:/app/files` to keep it.
