# Build from the workspace root: docker build -t github-cms .

# 1. Admin UI
FROM node:26.13.1-alpine AS admin
WORKDIR /src
COPY cms/web/admin/package*.json ./
RUN npm ci
COPY cms/web/admin ./
RUN npm run build

# 2. Go server, with the admin UI and the blog templates embedded
FROM golang:1.27.4-alpine AS server
WORKDIR /src
COPY cms/go.mod cms/go.sum ./
RUN go mod download
COPY cms ./
COPY --from=admin /src/dist ./web/admin/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/github-cms ./cmd/server \
    && mkdir -p /out/data

# 3. Small runtime image
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=server /out/github-cms /github-cms
COPY --from=server --chown=65532:65532 /out/data /var/data
ENV DATA_DIR=/var/data PORT=8080
VOLUME /var/data
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/github-cms"]
