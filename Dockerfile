FROM golang:1.24-alpine AS builder

COPY go.mod /src/go.mod
COPY go.sum /src/go.sum

WORKDIR /src

RUN go mod download

COPY . /src

RUN go build -o /docker-volume-virtiofs .

FROM debian
COPY --from=builder /docker-volume-virtiofs /docker-volume-virtiofs

RUN mkdir -p /docker-virtiofs-volumes \
    && touch /docker-virtiofs-volumes/.keep

ENTRYPOINT ["/docker-volume-virtiofs"]