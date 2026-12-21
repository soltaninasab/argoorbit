FROM node:24.24.0-alpine3.25@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS build
WORKDIR /src
COPY ui/package.json ui/package-lock.json ./
RUN npm ci
COPY ui/ .
RUN npm run build && npm test

FROM golang:1.26.12-alpine3.25@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS installer
WORKDIR /src
COPY images/extension-installer.go .
RUN CGO_ENABLED=0 GOTOOLCHAIN=local go build -trimpath -ldflags="-s -w" -o /install-extension extension-installer.go

FROM scratch
COPY --from=installer /install-extension /install-extension
COPY --from=build /src/dist/extension-argoorbit.js /bundle/extension-argoorbit.js
USER 65532:65532
ENTRYPOINT ["/install-extension"]
