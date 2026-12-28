FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN apk add --no-cache git && GOPROXY=direct go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /ai .
FROM scratch
COPY --from=build /ai /ai
USER 65534
ENTRYPOINT ["/ai","-addr",":9123"]
