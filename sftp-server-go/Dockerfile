FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/sftp-dev-server ./cmd/sftp-dev-server

FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=build /out/sftp-dev-server /app/sftp-dev-server
EXPOSE 2222
ENTRYPOINT ["/app/sftp-dev-server"]
CMD ["-config", "/config/config.yaml"]
