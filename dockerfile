# Etapa 1: Build del binario
FROM golang:1.24 AS builder

WORKDIR /app

# Copiar dependencias y descargarlas
COPY go.mod go.sum ./
RUN go mod download

# Copiar el resto del código
COPY . .

# Compilar binario y mostrar su ubicación
RUN go build -o stori-challenge ./cmd/app && ls -l stori-challenge

# Etapa 2: Imagen final
FROM gcr.io/distroless/base-debian12

WORKDIR /app

# Copiar el binario desde la etapa anterior
COPY --from=builder /app/stori-challenge .

# Copiar los archivos necesarios
COPY smtp_config.json .
COPY transactions.csv .

# Comando de ejecución
ENTRYPOINT ["./stori-challenge"]
