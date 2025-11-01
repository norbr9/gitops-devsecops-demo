FROM golang:1.24.3@sha256:81bf5927dc91aefb42e2bc3a5abdbe9bb3bae8ba8b107e2a4cf43ce3402534c6 AS builder

WORKDIR /src

COPY . /src
RUN CGO_ENABLED=0 go build -o entrypoint ./main.go

FROM debian:stable-20251020@sha256:5bdced7b0c02512895dd702dfc903f3249755de86f72ab86e12b514ca9e4505e
#FROM gcr.io/distroless/static-debian12@sha256:127eb3c971acb50a3c7b511a978bb497b56add4c91225e57605b3b43cc0a9662
COPY --from=builder /src/entrypoint /main

ENTRYPOINT ["/main"]