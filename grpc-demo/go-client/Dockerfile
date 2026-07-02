## Build from the REPO ROOT so generate.sh's ../proto reference resolves:
##   docker build -f go-client/Dockerfile -t grpc-demo-client:latest .
##
## NOTE: this Dockerfile assumes you've already run go-client/generate.sh
## locally and committed the generated proto/*.pb.go files, OR you add a
## protoc install step here. Simplest for a demo is to generate once locally.

FROM golang:1.21 AS build
WORKDIR /build
COPY go-client/go.mod go-client/go.sum* ./
RUN go mod download || true
COPY go-client/ .
RUN CGO_ENABLED=0 GOOS=linux go build -o /client .

FROM gcr.io/distroless/static-debian12
COPY --from=build /client /client
ENTRYPOINT ["/client"]
