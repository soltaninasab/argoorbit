FROM node:24.24.0-alpine3.25@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS build
WORKDIR /src
COPY ui/package.json ui/package-lock.json ./
RUN npm ci
COPY ui/ .
RUN npm run build && npm test

FROM busybox:1.37.0@sha256:5b0da975d434fb4475a57a353c505122dffbe8b066b7414a3a4391e20bc41028
COPY --from=build /src/dist/extension-argoorbit.js /bundle/extension-argoorbit.js
USER 65532:65532
ENTRYPOINT ["cp","/bundle/extension-argoorbit.js","/target/extension-argoorbit.js"]
