# Keycloak with Docker

Runs Keycloak in dev mode for local testing only (not for production).

## Requirements

- Docker Desktop installed and running
- `docker --version` works in your terminal

## 1. Build the image

The [Dockerfile](Dockerfile) is based on the latest official Keycloak image. Run from the project root:

```powershell
docker build -t my-keycloak ./docker/keycloak
```

To pick up a newer Keycloak later, rebuild with `docker build --pull --no-cache -t my-keycloak ./docker/keycloak`.

## 2. Run the container

```powershell
docker run -d --name keycloak -p 8080:8080 -v keycloak-data:/opt/keycloak/data -e KC_BOOTSTRAP_ADMIN_USERNAME=admin -e KC_BOOTSTRAP_ADMIN_PASSWORD=admin my-keycloak
```

- `-p 8080:8080` makes Keycloak available at `http://localhost:8080`
- `-v keycloak-data:/opt/keycloak/data` keeps realms and users after the container is removed
- `admin` / `admin` is the first admin login (change it for anything beyond local testing)

## 3. Open the admin console

Go to <http://localhost:8080> and log in with `admin` / `admin`.
The first start can take 20-30 seconds. Watch progress with:

```powershell
docker logs -f keycloak
```

## Everyday commands

| Action | Command |
| --- | --- |
| Stop | `docker stop keycloak` |
| Start again | `docker start keycloak` |
| View logs | `docker logs keycloak` |
| Remove container (data is kept) | `docker rm -f keycloak` |
| Remove the data too | `docker volume rm keycloak-data` |

## Troubleshooting

- **Port 8080 already in use**: use another host port, e.g. `-p 8081:8080`.
- **Container name already in use**: run `docker rm -f keycloak` and then the `docker run` command again.
- **Admin login not working**: the admin user is only created on the first start with an empty data volume. Remove the volume (see above) and run again.
