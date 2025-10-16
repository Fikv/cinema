FROM golang:1.25.2 AS builder

WORKDIR /app

ENV GO111MODULE=on

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=0

RUN go build -o /bin/cinema ./cmd/

FROM gcr.io/distroless/static:nonroot

COPY --from=builder /bin/cinema /cinema

EXPOSE 8080
ENTRYPOINT ["/cinema"]