# Build from the repository root (single Go module):
#   docker build -f todo-app/Dockerfile -t todo-app:1.12 .
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY todo-app/ ./todo-app/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/todo-app ./todo-app

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/todo-app /todo-app
ENV PORT=3000
EXPOSE 3000
USER nonroot:nonroot
ENTRYPOINT ["/todo-app"]
