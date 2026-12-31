FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS server
WORKDIR /src
COPY go.mod ./
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -o /server ./cmd/server

FROM gcr.io/distroless/static-debian13:nonroot
WORKDIR /app
COPY --from=server /server ./server
COPY --from=web /src/web/dist web/dist
COPY downloads/japanese-foreign-country.xlsx downloads/
# Cloud Run overrides PORT. The default makes the image listen on all interfaces elsewhere too.
ENV PORT=8080
ENTRYPOINT ["/app/server"]
