# syntax=docker/dockerfile:1.7
#
# Build context for this Dockerfile is the *workspace root* — the sample
# imports sibling modules through go.work, so the Docker build needs the
# whole tree visible:
#
#   docker build -t orders-web -f samples/orders/web/Dockerfile .
#
# The make target `make docker-sample` does exactly that.

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . /src
WORKDIR /src/samples/orders/web
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/orders-web .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/orders-web /usr/local/bin/orders-web
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/orders-web"]
