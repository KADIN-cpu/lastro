# syntax=docker/dockerfile:1

FROM golang:1.24-alpine AS build
WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
# -mod=mod lets the first build fill go.sum if it was not committed yet.
RUN CGO_ENABLED=0 go build -mod=mod -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -mod=mod -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

# distroless: no shell, no package manager, runs as non-root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /app/
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/api"]
