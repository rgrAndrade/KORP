# Estágio 1: Build da aplicação com Go 1.23
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copia apenas o arquivo de módulo
COPY go.mod ./

# Se houver um go.sum local, descomente a linha abaixo; se não houver, o Go cria sozinho
# COPY go.sum ./

# Baixa todas as dependências declaradas
RUN go mod download

# Copia o resto do código fonte (incluindo o main.go)
COPY . .

# Força uma checagem final e compila o binário de forma estática
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o http-server-projeto-korp .

# Estágio 2: Imagem final enxuta
FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copia o binário construído no estágio anterior
COPY --from=builder /app/http-server-projeto-korp .

# Porta definida nos requisitos do desafio
EXPOSE 8080

CMD ["./http-server-projeto-korp"]