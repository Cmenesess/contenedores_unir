FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod .
COPY main.go .
RUN go build -o rand-api

FROM alpine:3.19
WORKDIR /app
COPY --from=build /src/rand-api /app/rand-api
EXPOSE 8081
CMD ["/app/rand-api"]