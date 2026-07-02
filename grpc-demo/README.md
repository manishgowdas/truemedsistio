# gRPC Demo: Java Server + Go Client

A minimal, self-contained test setup: a **Java gRPC server** and a **Go gRPC client**,
both built from the single shared `proto/hello.proto` definition (the "Greeter" service).

```
grpc-demo/
├── proto/
│   └── hello.proto          # shared service definition
├── java-server/              # Maven project - gRPC server on :50051
│   ├── pom.xml
│   └── src/main/java/com/example/grpc/GreeterServer.java
└── go-client/                 # Go module - gRPC client
    ├── go.mod
    ├── main.go
    └── generate.sh            # generates Go stubs from hello.proto
```

The service has two RPCs, so you can test both unary and streaming calls:
- `SayHello` — unary request/response
- `SayHelloStream` — server-streaming (5 messages, half a second apart)

## 1. Run the Java server

Requires JDK 11+ and Maven. The `protobuf-maven-plugin` in `pom.xml` automatically
downloads `protoc` and generates the Java stubs from `../proto/hello.proto` at build time
— no manual codegen step needed.

```bash
cd java-server
mvn clean package
java -jar target/grpc-demo-server-1.0.0-shaded.jar
```

You should see:
```
Java gRPC server started, listening on port 50051
```

## 2. Run the Go client

Requires Go 1.21+, plus `protoc` and the Go gRPC plugins (one-time setup):

```bash
# one-time tool install
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
export PATH="$PATH:$(go env GOPATH)/bin"

cd go-client
./generate.sh        # generates proto/hello.pb.go + proto/hello_grpc.pb.go
go mod tidy
go run main.go
```

> **Note:** `go-client/main.go` now hardcodes the server address to the
> cluster DNS name `greeter-server.grpc-demo.svc.cluster.local:50051`. This
> `go run main.go` step will only succeed **inside the cluster/namespace**
> (e.g. exec'd into a debug pod there) — running it on your laptop against a
> local Java server will fail to resolve that hostname. For pure local
> testing, temporarily change the `serverAddr` const in `main.go` back to
> `localhost:50051`.

Expected output:
```
Unary response: Hello, World! (from Java gRPC server)
Stream response: Hello #1, Streamer! (streamed from Java)
Stream response: Hello #2, Streamer! (streamed from Java)
Stream response: Hello #3, Streamer! (streamed from Java)
Stream response: Hello #4, Streamer! (streamed from Java)
Stream response: Hello #5, Streamer! (streamed from Java)
```

## Notes
- Server listens on plaintext `localhost:50051` (no TLS) — fine for local testing, don't use as-is in production.
- To test with a GUI/CLI tool instead of the Go client, use [grpcurl](https://github.com/fullstorydev/grpcurl):
  ```bash
  grpcurl -plaintext -d '{"name": "World"}' localhost:50051 hello.Greeter/SayHello
  ```
- If you change `hello.proto`, re-run `mvn package` (Java) and `./generate.sh` (Go) to regenerate stubs on both sides.

## 3. Deploying to Kubernetes via Helm (with AWS ECR)

Inside a cluster, the Go client dials the Java server's **Service DNS name**
instead of `localhost`. The `helm/grpc-demo/` chart is the deployment
method — it templates the namespace, both Deployments, and the server's
Service, with values you can override, in particular your ECR registry.

```
helm/grpc-demo/
├── Chart.yaml
├── values.yaml
└── templates/
    ├── _helpers.tpl
    ├── namespace.yaml
    ├── server-deployment.yaml
    ├── server-service.yaml
    ├── client-deployment.yaml
    └── NOTES.txt
```

### What's wired up

- `go-client/main.go` **hardcodes** the server address as a constant:
  `greeter-server.grpc-demo.svc.cluster.local:50051` — the full cluster DNS
  name for the server's Service — and connects using the `dns:///` gRPC
  target scheme with a `round_robin` load balancing policy.
- `server-service.yaml` — a normal `ClusterIP` Service. Note: with
  `ClusterIP`, DNS resolves to a single virtual IP, so `round_robin` on the
  client doesn't have multiple addresses to balance between — Kubernetes'
  own kube-proxy spreads traffic across the server's pod replicas underneath
  that one IP instead. That's fine for this setup; you'd only need a headless
  Service (`clusterIP: None`) if you wanted gRPC itself to pick between pod
  IPs directly.

### DNS name reference
The hardcoded address in `main.go` follows the standard Kubernetes cluster
DNS format:
```
<service-name>.<namespace>.svc.cluster.local:<port>
# greeter-server.grpc-demo.svc.cluster.local:50051
```
Because it's hardcoded (not read from an env var), the `server.name` and
`namespace.name` values in `helm/grpc-demo/values.yaml` **must match** what's
in `main.go`. If you rename either in `values.yaml`, update the `serverAddr`
const in `main.go` to match and rebuild the client image — the chart no
longer injects this value at deploy time.

### Push images to ECR

```bash
AWS_ACCOUNT_ID=123456789012
AWS_REGION=us-east-1
ECR_REGISTRY="${AWS_ACCOUNT_ID}.dkr.ecr.${AWS_REGION}.amazonaws.com"

# Create the repos once (skip if they already exist)
aws ecr create-repository --repository-name grpc-demo-server --region $AWS_REGION
aws ecr create-repository --repository-name grpc-demo-client --region $AWS_REGION

# Authenticate Docker to ECR
aws ecr get-login-password --region $AWS_REGION \
  | docker login --username AWS --password-stdin $ECR_REGISTRY

# Build & push (from the repo root)
docker build -f java-server/Dockerfile -t $ECR_REGISTRY/grpc-demo-server:latest .
docker push $ECR_REGISTRY/grpc-demo-server:latest

cd go-client && ./generate.sh && cd ..
docker build -f go-client/Dockerfile -t $ECR_REGISTRY/grpc-demo-client:latest .
docker push $ECR_REGISTRY/grpc-demo-client:latest
```

### Install the chart

Set your account ID/region (or the full registry host directly) via
`--set`, or edit `helm/grpc-demo/values.yaml`:

```bash
helm upgrade --install grpc-demo helm/grpc-demo \
  --set ecr.accountId=123456789012 \
  --set ecr.region=us-east-1 \
  --set server.image.tag=latest \
  --set client.image.tag=latest
```

Or with a values override file:

```yaml
# my-values.yaml
ecr:
  accountId: "123456789012"
  region: "us-east-1"
server:
  image:
    tag: "v1"
client:
  image:
    tag: "v1"
```
```bash
helm upgrade --install grpc-demo helm/grpc-demo -f my-values.yaml
```

`values.yaml` also exposes `namespace.name` and `server.replicaCount` — see
the comments in the file for details. (The client's target address is
hardcoded in `go-client/main.go`, not driven by `values.yaml` — see the DNS
name reference note above.)

### ECR image pulls — do you need imagePullSecrets?

On **EKS**, if your node IAM role (or a pod's IRSA role, if using Pod
Identity) has `ecr:GetAuthorizationToken`, `ecr:BatchGetImage`, and
`ecr:GetDownloadUrlForLayer`, pods can pull from ECR with **no
`imagePullSecrets` needed** — this is the default and recommended setup on
EKS. Only populate `imagePullSecrets` in `values.yaml` if you're
authenticating a different way (e.g. a non-EKS cluster pulling from ECR via
long-lived `kubectl create secret docker-registry` credentials, which expire
every 12 hours and need rotating).

### Uninstall
```bash
helm uninstall grpc-demo
```
