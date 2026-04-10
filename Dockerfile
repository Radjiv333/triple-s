FROM golang:1.25.6

WORKDIR /app

COPY go.mod ./

RUN go mod download

COPY . .

RUN go build -o triple-s cmd/main.go

EXPOSE 8081

ENTRYPOINT ["./triple-s"]

CMD ["--port", "8081"]