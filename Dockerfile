FROM golang:1.23 AS build

ARG GITHUB_TOKEN

WORKDIR /app

COPY go.mod go.sum ./

# Setup GitHub and Go to allow private packages
ENV GOPRIVATE=github.com/micronetbd
RUN git config --global url."https://${GITHUB_TOKEN}:x-oauth-basic@github.com/".insteadOf "https://github.com/"

# Download private packages
RUN go get github.com/micronetbd/logger-golang@v1.2.1
RUN go get github.com/micronetbd/rabbitmq-golang/v3@v3.0.2
RUN go get github.com/micronetbd/salesforce-golang@v1.1.1

# Download dependencies
RUN go mod download

ADD cmd cmd
ADD internal internal

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main ./cmd/server/main.go


FROM alpine:latest

WORKDIR /app

COPY --from=build /app/main /app/cmd/server/main

ENTRYPOINT ["/app/cmd/server/main"]
