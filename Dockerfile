# ---- Build stage ----
FROM golang:1.26-alpine AS build
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o fixtures ./cmd/fixtures

# ---- Run stage ----
FROM alpine:latest
WORKDIR /app

COPY --from=build /app/server .
COPY --from=build /app/fixtures .

EXPOSE 80
CMD ["./server"]
