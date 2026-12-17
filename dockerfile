FROM golang:1.27

WORKDIR /app

COPY go.mod ./

COPY *.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o server .

EXPOSE 8080

CMD ["./server"]