FROM golang:1.22-alpine

WORKDIR /app

RUN apk add --no-cache git

ENV GOPROXY=https://goproxy.cn,direct
ENV GOSUMDB=off

RUN go install github.com/cosmtrek/air@v1.52.0

COPY go.mod go.sum ./
RUN go mod download 2>/dev/null || true

COPY . .

RUN go build -o main . 2>/dev/null || true

EXPOSE 8080

CMD ["sh", "-c", "go mod download 2>/dev/null || true; go build -o main . 2>/dev/null || air -c .air.toml; air -c .air.toml"]
