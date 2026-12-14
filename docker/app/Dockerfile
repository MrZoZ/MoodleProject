# ---- Stage 1: build the binary ----
FROM golang:1.26-alpine AS build

WORKDIR /src

# copy go.mod/go.sum first so the dependency download is cached
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .

# static binary (no C libraries needed); -trimpath and -s -w drop build paths
# and debug info, so the binary is smaller
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /course-api .

# ---- Stage 2: minimal runtime image ----
# distroless: no shell, no package manager, no OS packages to be vulnerable.
# "nonroot" runs as user 65532 instead of root.
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=build /course-api /app/course-api

# The API listens port 4000
EXPOSE 4000

ENTRYPOINT ["/app/course-api"]
