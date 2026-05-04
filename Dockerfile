FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/thelinuxers-ssh .

FROM alpine:3.20
RUN adduser -D -u 10001 tlx && mkdir -p /app/.ssh && chown -R tlx:tlx /app
USER tlx
WORKDIR /app
COPY --from=build /out/thelinuxers-ssh /usr/local/bin/thelinuxers-ssh
ENV TLX_SSH_HOST=0.0.0.0 \
    TLX_SSH_PORT=23234 \
    TLX_SSH_HOSTKEY=/app/.ssh/id_ed25519
EXPOSE 23234
ENTRYPOINT ["/usr/local/bin/thelinuxers-ssh"]
