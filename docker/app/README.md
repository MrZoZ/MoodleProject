# Course API with Docker

The [Dockerfile](Dockerfile) in this folder builds the Go API into a small image. It is a two-stage build: the first stage compiles the binary with Go, the second copies only the binary into a tiny distroless image (no shell, runs as a non-root user).

## Why in Docker?

Containers on the same Docker network reach each other **by name**, not `localhost`. The API container talks to MongoDB at `mongodb://GoMongodb:27017` and to Keycloak at `http://keycloak:8080`.

## Requirements

- Docker Desktop installed and running
- The MongoDB image built (see [../mongo/README.md](../mongo/README.md))
- The Keycloak image built (see [../keycloak/README.md](../keycloak/README.md))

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

## 4. Start Keycloak on the same network

```powershell
docker run -d --name keycloak --network moodle-net -p 8080:8080 -v keycloak-data:/opt/keycloak/data -e KC_BOOTSTRAP_ADMIN_USERNAME=admin -e KC_BOOTSTRAP_ADMIN_PASSWORD=admin my-keycloak
```

If `keycloak` already exists, remove it first with `docker rm -f keycloak`.

The API expects this setup in Keycloak (`http://localhost:8080`, admin / admin):

- a realm named `MoodleProject`
- a client with the Client ID `course-api` (turn on **Direct access grants** to get tokens with a username and password)
- the realm roles `admin` and `user`, assigned to your users

## 5. Run the API

```powershell
docker run -d --name course-api --network moodle-net -p 4000:4000 -e MONGO_URI=mongodb://GoMongodb:27017 -e KEYCLOAK_JWKS_URL=http://keycloak:8080/realms/MoodleProject/protocol/openid-connect/certs my-app
```

- `--network moodle-net` lets it find `GoMongodb` by name
- `-e KEYCLOAK_JWKS_URL=...` tells the API where to download Keycloak's public keys
- `-p 4000:4000` makes the API available at `http://localhost:4000`
- `-e MONGO_URI=...` tells the API where MongoDB is

`KEYCLOAK_ISSUER` is not set here: its default, `http://localhost:8080/realms/MoodleProject`, matches the address you use to get tokens.

## 6. Check it

```powershell
docker logs course-api
```

Every route needs a token. Get one, then send it as `Authorization: Bearer <token>` to `http://localhost:4000/course`.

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
| Rebuild after code changes | `docker build -f docker/app/Dockerfile -t my-app .` then `docker rm -f course-api` and run step 5 again |
| Remove the container | `docker rm -f course-api` |

## Troubleshooting

- **`cannot reach MongoDB at ...`**: the API is not on the same network as Mongo, or Mongo is not running. Check `docker ps` and that both containers use `--network moodle-net`.
- **`401 invalid token` with a fresh token**: check that `KEYCLOAK_JWKS_URL` was passed, Keycloak is running on `moodle-net`, and the token came from the `course-api` client.
- **`localhost:27017` in the error inside Docker**: `MONGO_URI` was not set, so pass `-e MONGO_URI=...` to `docker run`.
- **Port 4000 already in use**: stop `go run .` or use another host port, e.g. `-p 4001:4000`.
