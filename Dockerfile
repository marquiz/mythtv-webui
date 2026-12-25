# Build the SPA, then the server with the SPA embedded, then copy the
# static binary into a distroless image.

FROM node:26-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist/spa web/dist/spa
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /mythtv-guide ./cmd/mythtv-guide

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=go /mythtv-guide /mythtv-guide
EXPOSE 8080
ENTRYPOINT ["/mythtv-guide"]
