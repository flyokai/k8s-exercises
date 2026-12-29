# Build from the repository root (single Go module):
#   docker build -f todo-backend/Dockerfile -t todo-backend:2.10 .
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY internal/ ./internal/
COPY todo-backend/ ./todo-backend/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/todo-backend ./todo-backend

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/todo-backend /todo-backend
USER nonroot:nonroot
ENTRYPOINT ["/todo-backend"]
