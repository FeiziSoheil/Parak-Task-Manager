FROM golang:1.25-alpine AS builder

# Go proxy mirrors
ENV GOPROXY=https://mirror.abrha.net/repository/go/,direct
ENV GOSUMDB=off

# Alpine ArvanCloud mirror
RUN echo "https://mirror.arvancloud.ir/alpine/v3.21/main" > /etc/apk/repositories && \
    echo "https://mirror.arvancloud.ir/alpine/v3.21/community" >> /etc/apk/repositories

WORKDIR /app

RUN apk update && apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /api ./cmd/api

FROM alpine:3.20

# Alpine ArvanCloud mirror
RUN echo "https://mirror.arvancloud.ir/alpine/v3.20/main" > /etc/apk/repositories && \
    echo "https://mirror.arvancloud.ir/alpine/v3.20/community" >> /etc/apk/repositories

RUN apk update && apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /api .

EXPOSE 8080

CMD ["./api"]