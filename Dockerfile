ARG GO_VERSION=1.27

FROM golang:${GO_VERSION}-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dalumn . \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dalumn-migrate ./cmd/migrate

FROM alpine:3.22
RUN adduser -D -H -u 10001 app
USER app
WORKDIR /app
COPY --from=build /out/dalumn /out/dalumn-migrate /usr/local/bin/
COPY migrations ./migrations
EXPOSE 3000
ENTRYPOINT ["/usr/local/bin/dalumn"]