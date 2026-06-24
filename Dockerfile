FROM golang:1.26 AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

ENV CGO_ENABLED=0
RUN go build -o /eep-server ./cmd/server

FROM alpine:3.18

RUN apk add --no-cache ca-certificates postgresql-client

WORKDIR /app

COPY --from=build /eep-server /app/eep-server
COPY scripts/startup.sh /app/scripts/startup.sh

RUN chmod +x /app/scripts/startup.sh

EXPOSE 8080

CMD ["/app/scripts/startup.sh"]
