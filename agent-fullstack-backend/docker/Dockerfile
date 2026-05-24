# Stage 1 (build)
FROM golang:1.25-alpine AS build
RUN apk add --no-cache gcc musl-dev
WORKDIR /app
COPY agent-fullstack-backend/code/go.mod agent-fullstack-backend/code/go.sum ./
RUN go mod download
COPY agent-fullstack-backend/code/ .
RUN CGO_ENABLED=1 go build -o main .

# Stage 2 (run)
FROM alpine:latest
WORKDIR /app
COPY --from=build /app/main .
COPY agent-fullstack-backend/code/.env .env
RUN mkdir -p /app/storage
EXPOSE 8080
CMD ["./main"]
