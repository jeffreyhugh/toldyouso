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
COPY ./pocketbase .
RUN go mod download
RUN go build -o tys .

FROM scratch
WORKDIR /app
COPY --from=app /app/build ./static
COPY --from=pb go/src/app/tys .

EXPOSE 3000
CMD ["./tys", "--dir", "/data", "--http", "0.0.0.0:3000", "serve"]
