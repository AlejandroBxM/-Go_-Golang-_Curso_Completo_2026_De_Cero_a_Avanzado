FROM golang:1.22-alpine

WORKDIR /app

# Dependencias necesarias para go install
RUN apk add --no-cache git ca-certificates

# Instalar air
RUN go install github.com/cosmtrek/air@v1.49.0


# Asegurar que $GOPATH/bin esté en PATH
ENV PATH=$PATH:/go/bin

COPY go.mod ./
RUN go mod download

COPY . .

EXPOSE 8080

CMD ["go", "run", "main.go", "air"]