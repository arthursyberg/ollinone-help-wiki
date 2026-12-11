FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG GO_LDFLAGS=""
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w ${GO_LDFLAGS}" -o /help-wiki .

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /help-wiki /help-wiki
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/help-wiki"]
