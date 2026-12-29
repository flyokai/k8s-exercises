# Build from the repository root (single Go module):
#   docker build -f ping-pong/Dockerfile -t ping-pong:2.7 .
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY internal/ ./internal/
COPY ping-pong/ ./ping-pong/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ping-pong ./ping-pong

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ping-pong /ping-pong
ENV PORT=3000
EXPOSE 3000
USER nonroot:nonroot
ENTRYPOINT ["/ping-pong"]
