# Build from the repository root (single Go module):
#   docker build -f log-output/Dockerfile -t log-output:1.7 .
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY log-output/ ./log-output/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/log-output ./log-output

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/log-output /log-output
USER nonroot:nonroot
ENTRYPOINT ["/log-output"]
