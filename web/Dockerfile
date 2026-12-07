FROM --platform=$BUILDPLATFORM golang:alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -o /app/main .

FROM alpine:latest

WORKDIR /app

COPY --from=builder --chmod=0755 /app/main /app/main

EXPOSE 5000

CMD ["/app/main"]