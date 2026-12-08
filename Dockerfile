# --- Stage 1: build a static binary ---
FROM golang:1.27-alpine AS build
WORKDIR /src

# Download modules first so Docker can cache this layer
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /users ./src

# --- Stage 2: minimal runtime image ---
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /users /users
EXPOSE 8080
ENTRYPOINT ["/users"]
