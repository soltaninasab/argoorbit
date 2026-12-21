FROM node:24.24.0-alpine3.25 AS build
WORKDIR /src
COPY ui/package.json ui/package-lock.json ./
RUN npm ci
COPY ui/ .
RUN npm run build && npm test

FROM busybox:1.37.0
COPY --from=build /src/dist/extension-argoorbit.js /bundle/extension-argoorbit.js
USER 65532:65532
ENTRYPOINT ["cp","/bundle/extension-argoorbit.js","/target/extension-argoorbit.js"]
