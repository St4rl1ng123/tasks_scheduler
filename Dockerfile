# образ в GO
FROM golang:1.25 AS builder

# рабочая папка внутри контейнера
WORKDIR /app

# копируем go.mod and go.sum
COPY  go.mod go.sum ./

# скачиваем зависимости
RUN go mod download

# копируем весь проект
COPY  .  .

# собираем linux-library
RUN CGO_ENABLED=1 GOOS=linux go build -o scheduler .

# финальный образ
FROM ubuntu:latest

# устанавливаем SQLite-library
RUN apt-get update && apt-get install -y sqlite3

# рабочая папка внутри контейнера
WORKDIR /app

# копируем бинарник
COPY  --from=builder /app/scheduler .

# копируем fronteed
COPY  --from=builder /app/web ./web

# port
EXPOSE 7540

# ENV
ENV TODO_PORT=7540

# GO to the moon
CMD ["./scheduler"]