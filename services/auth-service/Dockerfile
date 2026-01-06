FROM golang:1.23-alpine AS builder
WORKDIR /build

COPY go.mod go.mod
COPY go.sum go.sum

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /api ./cmd/api/main.go

FROM scratch
COPY --from=builder api /bin/api
COPY configs/config.yaml /configs/config.yaml
COPY migrations /migrations

ENV CONFIG=/configs/config.yaml

ENTRYPOINT ["/bin/api"]

