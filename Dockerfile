# Use a imagem oficial do Go como base
FROM golang:1.25

# Defina o diretório de trabalho dentro do container
WORKDIR /app

# Copie apenas os arquivos necessários para baixar as dependências
COPY go.mod go.sum ./

# Baixe as dependências do projeto
RUN go mod tidy

# Copie o restante dos arquivos do projeto
COPY . .

# Compile o binário da aplicação
RUN go build -o main ./cmd/main.go

# Exponha a porta que a aplicação usará
EXPOSE 8080

# Comando para rodar a aplicação
CMD ["/app/main"]