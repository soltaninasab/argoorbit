FROM golang:1.26.12-alpine3.25 AS build
WORKDIR /src
COPY backend/ .
RUN CGO_ENABLED=0 GOTOOLCHAIN=local go build -trimpath -ldflags="-s -w" -o /server ./cmd/argoorbit
FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /server /server
USER 65532:65532
ENTRYPOINT ["/server"]
