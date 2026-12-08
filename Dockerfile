FROM golang:1.27.1-alpine AS build
ARG SERVICE=game
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/app ./cmd/${SERVICE}

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/app /app/app
COPY config.docker.yaml /app/config.docker.yaml
COPY internal/pb/swagger /app/internal/pb/swagger
CMD ["/app/app"]