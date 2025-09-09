 FROM golang:1.22-alpine AS builder

 WORKDIR /app
 COPY . .
 RUN go mod download
 RUN go build -o main ./cmd/rest/main.go

 FROM alpine:latest
 RUN apk --no-cache add ca-certificates
 RUN apk add --no-cache tzdata
 WORKDIR /root/
 COPY --from=builder /app/main .
 COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

 EXPOSE 8080
 CMD ["./main"]