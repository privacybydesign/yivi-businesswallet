# syntax=docker/dockerfile:1
FROM golang:1.26-alpine

ENV CGO_ENABLED=0

# Installed on its own, not as a go.mod tool: air pulls in hugo, whose glob
# version clashes with golangci-lint and whose CVEs would land in go.mod.
RUN go install github.com/air-verse/air@v1.67.4

WORKDIR /app

CMD ["air", "-c", ".air.toml"]
