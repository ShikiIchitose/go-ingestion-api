# syntax=docker/dockerfile:1

ARG GO_VERSION=1.25

FROM golang:${GO_VERSION}-bookworm AS builder

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM debian:bookworm-slim AS runtime

WORKDIR /app

ENV PORT=8080
ENV RAW_EVENTS_PATH=/app/data/raw/events.jsonl
ENV USERS_PATH=/app/testdata/reference/users.json
ENV TOOLS_PATH=/app/testdata/reference/tools.json

COPY --from=builder /out/server /app/server
COPY testdata/reference/ /app/testdata/reference/

RUN mkdir -p /app/data/raw

EXPOSE 8080

CMD ["/app/server"]
