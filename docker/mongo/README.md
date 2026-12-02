# MongoDB with Docker

The [Dockerfile](Dockerfile) in this folder builds a MongoDB image (based on the official `mongo:8`).

## Requirements

- Docker Desktop installed and running
- `docker --version` works in your terminal (restart the terminal/VS Code if it isn't found)

## 1. Build the image

Run from the project root:

```powershell
docker build -t my-mongo ./docker/mongo
```

## 2. Run the container

```powershell
docker run -d --name GoMongodb -p 27017:27017 -v mongo-data:/data/db my-mongo
```

- `-d` runs it in the background
- `--name GoMongodb` names the container
- `-p 27017:27017` makes MongoDB available at `localhost:27017`
- `-v mongo-data:/data/db` stores data in a volume so it survives restarts

## 3. Check it is running

```powershell
docker ps
```

You should see a container named `GoMongodb`.

## Connection string

```
mongodb://localhost:27017
```

## Open a Mongo shell inside the container

```powershell
docker exec -it GoMongodb mongosh
```

## Everyday commands

| Action | Command |
| --- | --- |
| Stop | `docker stop GoMongodb` |
| Start again | `docker start GoMongodb` |
| View logs | `docker logs GoMongodb` |
| Remove container (data is kept) | `docker rm -f GoMongodb` |
| Remove the data too | `docker volume rm mongo-data` |

## Troubleshooting

- **`docker` not recognized**: close and reopen VS Code or the terminal, so it picks up Docker's PATH entry.
- **Port 27017 already in use**: stop the other MongoDB, or use another host port, e.g. `-p 27018:27017`.
- **Container name already in use**: run `docker rm -f GoMongodb` and then the `docker run` command again.
