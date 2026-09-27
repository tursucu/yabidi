# syntax=docker/dockerfile:1

# 1) Derleme
FROM golang:1.25-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api
# İnceleme hesabı aracı (örnek veri, kilit açma): docker compose exec api /review …
RUN go build -trimpath -ldflags="-s -w" -o /out/review ./cmd/review

# 2) Çalışma: kabuksuz, root olmayan kullanıcı
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
COPY --from=build /out/review /review
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/api"]
