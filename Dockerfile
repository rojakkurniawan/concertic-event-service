FROM golang:1.26.3-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go tool swag init \
	-g router.go \
	-d internal/controller/restapi,internal/entity \
	--parseInternal \
	--v3.1 \
	--outputTypes json,yaml

RUN CGO_ENABLED=0 GOOS=linux go build \
	-trimpath \
	-ldflags="-s -w" \
	-o /out/concertic-product-service \
	./cmd/app

RUN CGO_ENABLED=0 GOOS=linux go build \
	-trimpath \
	-ldflags="-s -w" \
	-o /out/goose \
	github.com/pressly/goose/v3/cmd/goose

FROM alpine:3.23.5 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
	&& addgroup -S app \
	&& adduser -S -G app app

WORKDIR /app

FROM runtime AS migration

COPY --from=builder --chown=app:app /out/goose /usr/local/bin/goose
COPY --chown=app:app migrations ./migrations

USER app

ENTRYPOINT ["goose"]

FROM runtime AS app

COPY --from=builder --chown=app:app /out/concertic-product-service ./concertic-product-service
COPY --from=builder --chown=app:app /src/docs ./docs

USER app

EXPOSE 8080

ENTRYPOINT ["./concertic-product-service"]