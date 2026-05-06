# File Sync Downloader

## Overview

The application only responsibilities are:
- folder management
- file downloads

The app is receiving update requests via message broker and sends the success or failure notices back.

## Development

### Install Husky

Commit linters and other automations are enabled using `husky`.
Enable it in the repo by running:

```
yarn install
yarn husky
```

### Install `golangci-lint`

Use [`golangci-lint`](https://golangci-lint.run/welcome/install/#other-ci).
You should have it installed on your local machine, then run `make lint` to see the review results.

### Prerequisites

1. The app is using private repos, pull them:

```bash
# Private repo
export GOPRIVATE=github.com/micronetbd

# Download private packages
go get github.com/micronetbd/logger-golang@v1.2.1
go get github.com/micronetbd/rabbitmq-golang/v3@v3.0.2
go get github.com/micronetbd/salesforce-golang@v1.1.1

go mod download
```

### Configuration

Copy `.env.example` to `.env`

- NOTE: `APP_ENV` should not be `production` on local
- You can control the number of active file download workers using `DOWNLOAD_WORKERS_COUNT`


### Running the application (localhost)

```
make run
```


### Running the application (docker, production)

1. You'd need to [configure](#configuration) the application first.
2. To access private repos in docker build you will need the classic github token.

In the below examples it is stored in `GITHUB_TOKEN` env variable.

To set it execute:
```bash
# macos / linux
export GITHUB_TOKEN=ghp_...

# windows
# set GITHUB_TOKEN=ghp_...
```

3. Run the below command:
```
docker compose up -d
```
