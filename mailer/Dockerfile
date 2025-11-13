# Use Go image
FROM golang:1.22
WORKDIR /app
COPY . .
RUN go mod init mailer && go mod tidy
CMD ["go", "run", "mailer.go"]
