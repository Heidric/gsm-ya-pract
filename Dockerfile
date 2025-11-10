# --- build stage ---
FROM golang:1.22 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/server ./cmd/server

# --- run stage ---
FROM gcr.io/distroless/static:nonroot
WORKDIR /app
COPY --from=build /out/server /app/server
ENV PORT=8086
EXPOSE 8086
USER nonroot:nonroot
ENTRYPOINT ["/app/server"]
