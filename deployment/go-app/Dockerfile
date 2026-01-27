# ---- Builder Stage ----
# Esta fase compila a aplicação Go.
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Instala o GCC e outras ferramentas de compilação necessárias para o CGO.
RUN apk --no-cache add build-base

# Copia os arquivos do módulo para baixar as dependências.
COPY go.mod .
COPY main.go .

# Baixa as dependências necessárias com base no código.
# CGO_ENABLED=1 é necessário para o driver do SQLite.
RUN CGO_ENABLED=1 go mod tidy

# Constrói a aplicação.
# -o /app/server: output do binário.
# tags netgo: usa o resolver de DNS nativo do Go.
# ldflags '-s -w' são OMITIDOS para que o Beyla possa instrumentar o binário.
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -tags netgo -o /app/server .

# ---- Final Stage ----
# Esta fase cria a imagem final, leve e pronta para produção.
FROM alpine:latest

# O SQLite (via CGO) precisa de algumas bibliotecas C.
RUN apk --no-cache add libc6-compat

# Cria um diretório para o banco de dados.
RUN mkdir -p /data

# Copia o binário compilado da fase 'builder'.
COPY --from=builder /app/server /usr/local/bin/server

# Expõe a porta que o servidor Go escuta.
EXPOSE 8080

# Define o comando para iniciar a aplicação.
CMD ["server"]
