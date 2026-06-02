FROM golang:1.25-alpine AS builder

WORKDIR /app

# copy only dependency files first (better caching)
COPY go.mod go.sum ./
RUN go mod download

# now copy source
COPY . .

# build binary
RUN CGO_ENABLED=0 go build -o main .

# runtime image (small)
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/main .

CMD ["./main"]