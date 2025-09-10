 FROM registry.sovcombank.group/web-ecom/golang-1.23-alpine-certs:latest AS builder

 WORKDIR /app
 COPY . .
 RUN go mod download
 RUN go build -o main ./cmd/rest/main.go

 FROM registry.sovcombank.group/web-ecom/golang-1.23-alpine-certs:latest
 RUN apk --no-cache add ca-certificates
 RUN apk add --no-cache tzdata
 WORKDIR /root/
 COPY --from=builder /app/main .
 COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

 EXPOSE 8080
 CMD ["./main"]