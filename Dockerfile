# Build the SPA, then the server with the SPA embedded, then copy the
# static binary into a distroless image.

FROM node:26.15.1-alpine3.25@sha256:5f34ae846dc28d3666d2929d94301a3cf79ca946c36f467525ee869dfb171e33 AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26.12-alpine3.25@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist/spa web/dist/spa
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /mythtv-guide ./cmd/mythtv-guide

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=go /mythtv-guide /mythtv-guide
EXPOSE 8080
ENTRYPOINT ["/mythtv-guide"]
