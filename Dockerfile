# Этап 1: сборка бинарника
FROM golang:1.24-alpine AS builder

WORKDIR /app

# go.mod и go.sum - docker кэширует слой и не будет заново скачивать
COPY go.mod go.sum ./
RUN go mod download

# копируем весь исходный код
COPY . .

# собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux go build -o auth-service ./cmd/

# Этап 2: минимальный финальный образ
# scratch — пустой образ, только наш бинарник
FROM scratch

COPY --from=builder /app/auth-service /auth-service

EXPOSE 8080

ENTRYPOINT ["/auth-service"]