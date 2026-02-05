
FROM golang:alpine
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o notificator main.go
RUN go build -o consumer consumer.go
EXPOSE 8080
CMD ["./notificator"] 
