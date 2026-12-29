# Build from the repository root (single Go module):
#   docker build -f todo-reminder/Dockerfile -t todo-reminder:2.9 .
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY todo-reminder/ ./todo-reminder/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/todo-reminder ./todo-reminder

# distroless/static includes the CA certificates needed for HTTPS.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/todo-reminder /todo-reminder
USER nonroot:nonroot
ENTRYPOINT ["/todo-reminder"]
