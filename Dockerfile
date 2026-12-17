FROM golang:latest AS builder

RUN apt-get update && apt-get install -y zstd

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go generate ./... && CGO_ENABLED=0 go build -o server .

FROM gcr.io/distroless/static:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

COPY --from=builder /app/server /usr/bin/server
EXPOSE 8080
ENTRYPOINT ["/usr/bin/server"]
