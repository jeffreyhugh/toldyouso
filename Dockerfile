FROM node:lts-alpine AS app
RUN npm install -g pnpm
WORKDIR /app
COPY ./package.json ./
COPY ./pnpm-lock.yaml ./
COPY ./pnpm-workspace.yaml ./
RUN pnpm install
COPY --exclude=pocketbase --exclude=node_modules . .
RUN pnpm run build

FROM golang:alpine AS pb
WORKDIR /go/src/app
# https://gist.github.com/michaelboke/564bf96f7331f35f1716b59984befc50
RUN apk update && apk upgrade && apk add --no-cache ca-certificates
RUN update-ca-certificates
COPY ./pocketbase .
RUN go mod download
RUN go build -o tys .

FROM scratch
WORKDIR /app
COPY --from=app /app/build ./static
COPY --from=pb go/src/app/tys .
COPY --from=pb /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

EXPOSE 3000
CMD ["./tys", "--dir", "/data", "--http", "0.0.0.0:3000", "serve"]
