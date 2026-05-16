FROM golang:1.26.0-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go run github.com/swaggo/swag/cmd/swag init --parseInternal --output docs
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/todo-api .

FROM alpine:3.21

RUN adduser -D -H todo
WORKDIR /app

COPY --from=builder /out/todo-api /usr/local/bin/todo-api
COPY migrations ./migrations
COPY --from=builder /src/docs ./docs

USER todo
EXPOSE 8080

ENTRYPOINT ["todo-api"]
CMD ["serve"]
