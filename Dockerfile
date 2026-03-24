FROM golang:1.22-alpine AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o goforge ./cmd/server/

FROM node:20-alpine AS frontend
WORKDIR /app
COPY web/package*.json ./
RUN npm install
COPY web/ .
RUN npm run build

FROM alpine:3.20
WORKDIR /app
COPY --from=backend /app/goforge .
COPY --from=frontend /app/dist ./web/dist
COPY skills/ ./skills/
EXPOSE 8080
CMD ["./goforge"]
