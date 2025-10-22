FROM golang:1.24-alpine AS builder

COPY . /src
WORKDIR /src

RUN go build -o /docker-volume-virtiofs .

FROM scratch
COPY --from=builder /docker-volume-virtiofs /docker-volume-virtiofs
ENTRYPOINT ["/docker-volume-virtiofs"]