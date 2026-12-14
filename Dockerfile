from golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/avl-api


FROM alpine:3.20
RUN adduser -D -u 10001 appuser
WORKDIR /app

COPY --from=builder /out/avl-api /app/avl-api
USER 10001:10001
EXPOSE 8080
ENV PORT=8080

ENTRYPOINT ["/app/avl-api"]