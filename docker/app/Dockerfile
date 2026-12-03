# ---- Stage 1: build the binary ----
FROM golang:1.26-alpine AS build

WORKDIR /src

# copy go.mod/go.sum first so the dependency download is cached
# until you actually change a dependency
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .

# static binary (no C libraries needed); -trimpath and -s -w drop build paths
# and debug info, so the binary is smaller
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /course-api .

# the /save route writes files/courses.json relative to the working dir
RUN mkdir -p /out/files

# ---- Stage 2: minimal runtime image ----
# distroless: no shell, no package manager, no OS packages to be vulnerable.
# "nonroot" runs as user 65532 instead of root.
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=build /course-api /app/course-api
COPY --from=build --chown=65532:65532 /out/files /app/files

# the API listens on 4000 (see main.go)
EXPOSE 4000

# where MongoDB is; override with -e MONGO_URI=...
ENV MONGO_URI=mongodb://GoMongodb:27017

ENTRYPOINT ["/app/course-api"]
