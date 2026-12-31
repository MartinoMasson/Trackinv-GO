# Etapa 1: Compilación del binario
# Asegurate de que la versión coincida (o sea mayor) a la de tu go.mod
FROM golang:1.26-alpine AS builder

WORKDIR /api

# Primero go.mod/go.sum para aprovechar la caché de Docker
COPY go.mod go.sum ./
RUN go mod download

# Código fuente según tu nueva estructura
COPY cmd ./cmd
COPY internal ./internal
COPY db ./db
COPY static ./static
COPY about.html .

# Compila el binario estático y sin símbolos de debug (más liviano)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o trackinv ./cmd/server

# Etapa 2: Imagen final (liviana y más segura)
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata \
    && adduser -D -H appuser

WORKDIR /api

COPY --from=builder /api/trackinv .
COPY --from=builder /api/static ./static
COPY --from=builder /api/about.html .

USER appuser

EXPOSE 8080

CMD ["./trackinv"]