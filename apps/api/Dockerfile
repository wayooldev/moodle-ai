# Build from apps/api:
#   docker build -t moodle-ai-go:local apps/api
FROM golang:1.27.5-alpine AS build
WORKDIR /src
ENV GOTOOLCHAIN=auto
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/moodle-ai-api ./cmd/api \
 && CGO_ENABLED=0 GOOS=linux go build -o /out/moodle-ai-mcp ./cmd/mcp

FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget
WORKDIR /app
COPY --from=build /out/moodle-ai-api /app/moodle-ai-api
COPY --from=build /out/moodle-ai-mcp /app/moodle-ai-mcp
USER nobody
EXPOSE 8095 8096
CMD ["/app/moodle-ai-api"]
