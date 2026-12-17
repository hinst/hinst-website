FROM golang AS backend
ADD backend /app
WORKDIR /app
ENV CGO_ENABLED=0
RUN go mod download -x
ENV GOCACHE=/root/.cache/go-build
RUN --mount=type=cache,target="/root/.cache/go-build" go build
RUN ./hinst-website --mode=generateSchema

FROM node:26 AS static-scripts
WORKDIR /app
COPY backend/package.json backend/package-lock.json ./
RUN npm ci
COPY backend/webpack.config.js backend/tsconfig.json ./
COPY backend/pages/TypeScript ./pages/TypeScript
RUN npx webpack

FROM node:26 AS frontend
ADD frontend /app
WORKDIR /app
RUN rm -rf node_modules
RUN rm -rf dist
RUN rm -rf .parcel-cache

COPY --from=backend /app/schema.yaml /backend/schema.yaml
RUN npm install
RUN npm --prefix tools/typegen install
RUN npm run build -- --public-url=/hinst-website

FROM debian:trixie
RUN apt-get update
RUN apt-get -y install git
COPY --from=backend /app/hinst-website /app/hinst-website
COPY --from=backend /app/primeNumbers.json /app/primeNumbers.json
COPY --from=backend /app/pages /app/pages
COPY --from=static-scripts /app/pages/static/js/dist /app/pages/static/js/dist
COPY --from=frontend /app/dist /app/www
WORKDIR /app
EXPOSE 8080
ENTRYPOINT ["/app/hinst-website"]
