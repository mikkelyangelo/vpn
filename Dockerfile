FROM golang:1.24.5-alpine


# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем файлы
COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .

# Сборка бинарника
RUN go build -o server

# Экспонируем порт
EXPOSE 8080

# Запускаем сервер
CMD ["./server"]
