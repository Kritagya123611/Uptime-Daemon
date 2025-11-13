FROM golang:1.22
WORKDIR /app
COPY . .
RUN go mod init watcher && go mod tidy
CMD ["go", "run", "watcher.go"]
