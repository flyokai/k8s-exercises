# Build from the repository root (single Go module):
#   docker build -f log-output/writer/Dockerfile -t log-output-writer:2.5 .
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY log-output/writer/ ./log-output/writer/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/log-output-writer ./log-output/writer

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/log-output-writer /log-output-writer
USER nonroot:nonroot
ENTRYPOINT ["/log-output-writer"]
