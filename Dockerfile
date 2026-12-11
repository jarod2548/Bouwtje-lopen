FROM golang:1.27-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bouwtje-lopen ./cmd

FROM alpine:3.22

RUN addgroup -S app && adduser -S -G app app
COPY --from=build /app/bouwtje-lopen /usr/local/bin/bouwtje-lopen

USER app
EXPOSE 8080

ENTRYPOINT ["bouwtje-lopen"]
