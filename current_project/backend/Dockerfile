FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api .

FROM alpine:3
RUN adduser -D app
COPY --from=build /api /api
USER app
EXPOSE 8080
CMD ["/api"]
