FROM golang:1.25 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/tus-cli ./cmd/tus-cli \
 && CGO_ENABLED=0 go build -o /out/tus-server ./cmd/tus-server \
 && CGO_ENABLED=0 go build -o /out/tus-demo ./cmd/tus-demo

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/tus-cli /usr/local/bin/tus-cli
COPY --from=build /out/tus-server /usr/local/bin/tus-server
COPY --from=build /out/tus-demo /usr/local/bin/tus-demo
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/tus-server"]
