FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/waitlist ./cmd/waitlist

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/waitlist /waitlist
EXPOSE 8080
ENTRYPOINT ["/waitlist"]
