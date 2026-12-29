FROM golang:1.27.5-alpine AS build

WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/litellm-memory-mcp ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/litellm-memory-mcp /litellm-memory-mcp
USER nonroot:nonroot
ENTRYPOINT ["/litellm-memory-mcp"]
