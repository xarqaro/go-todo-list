FROM golang:1.27.1 AS build
WORKDIR /app
COPY go.sum go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o scheduler .

FROM alpine:latest
WORKDIR /app
COPY --from=build /app/scheduler .
COPY web ./web

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db
EXPOSE 7540
CMD ["./scheduler"]