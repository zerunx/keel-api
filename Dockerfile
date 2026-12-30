FROM golang:1.26.3-trixie AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main ./cmd/api/main.go


FROM alpine:3.23

WORKDIR /app

ENV TZ=Asia/Shanghai

RUN apk add --no-cache ca-certificates tzdata \
    && ln -sf /usr/share/zoneinfo/${TZ} /etc/localtime

COPY --from=builder /app/main .

EXPOSE 8000

CMD ["./main"]