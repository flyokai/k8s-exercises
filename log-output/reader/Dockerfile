# Build from the repository root (single Go module):
#   docker build -f log-output/reader/Dockerfile -t log-output-reader:2.5 .
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY log-output/reader/ ./log-output/reader/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/log-output-reader ./log-output/reader

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/log-output-reader /log-output-reader
USER nonroot:nonroot
ENTRYPOINT ["/log-output-reader"]
