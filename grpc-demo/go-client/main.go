package main

import (
	"context"
	"io"
	"log"
	"sync/atomic"
	"time"

	hellopb "grpc-demo/go-client/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	_ "google.golang.org/grpc/resolver/dns" // registers the "dns" scheme resolver
)

// Hardcoded cluster DNS address for the greeter-server Service.
// Format: <service-name>.<namespace>.svc.cluster.local:<port>
// This only resolves when running inside the grpc-demo cluster/namespace --
// it will NOT work for local (non-k8s) testing.
const serverAddr = "greeter-server.grpc-demo.svc.cluster.local:50051"

// Load-generation knobs. A single request every 15s barely registers on
// `kubectl top` -- the JVM's idle footprint dwarfs it. Running many
// concurrent workers hammering the server continuously produces enough
// sustained load that the "hot" pod's CPU actually shows up as elevated
// versus the idle one.
const (
	numWorkers    = 20
	workerPause   = 50 * time.Millisecond
	statsInterval = 10 * time.Second
)

var totalCalls uint64

func main() {
	// dns:/// + round_robin: gRPC resolves the Service DNS name itself and
	// balances RPCs across whatever addresses come back. Note: with a
	// ClusterIP Service (see helm/grpc-demo/templates/server-service.yaml),
	// DNS only resolves to a single virtual IP, so round_robin has nothing
	// to actually balance between -- kube-proxy handles spreading traffic
	// across pod replicas underneath that one IP instead. This config
	// becomes meaningful again if the Service is switched to headless.
	target := "dns:///" + serverAddr

	conn, err := grpc.NewClient(
		target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultServiceConfig(`{"loadBalancingConfig": [{"round_robin":{}}]}`),
	)
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := hellopb.NewGreeterClient(conn)

	// numWorkers goroutines share the same underlying connection (safe --
	// gRPC connections are designed for concurrent use) and hammer SayHello
	// in a tight loop. This is what generates enough sustained load to move
	// the needle on `kubectl top pods`.
	for i := 0; i < numWorkers; i++ {
		go worker(client)
	}

	// Periodic summary so you don't have to eyeball a wall of per-call logs.
	ticker := time.NewTicker(statsInterval)
	defer ticker.Stop()
	for range ticker.C {
		log.Printf("total calls so far: %d", atomic.LoadUint64(&totalCalls))
	}
}

func worker(client hellopb.GreeterClient) {
	for {
		callSayHelloQuiet(client, "World")
		atomic.AddUint64(&totalCalls, 1)
		time.Sleep(workerPause)
	}
}

// Same as callSayHello but without per-call logging -- with numWorkers
// goroutines running continuously, logging every call would flood stdout.
// Errors still log immediately since those matter.
func callSayHelloQuiet(client hellopb.GreeterClient, name string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := client.SayHello(ctx, &hellopb.HelloRequest{Name: name}); err != nil {
		log.Printf("SayHello failed: %v", err)
	}
}

func callSayHello(client hellopb.GreeterClient, name string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.SayHello(ctx, &hellopb.HelloRequest{Name: name})
	if err != nil {
		// Log and continue rather than Fatalf -- a transient RPC failure
		// shouldn't kill the whole process (and retrigger CrashLoopBackOff).
		log.Printf("SayHello failed: %v", err)
		return
	}
	log.Printf("Unary response: %s", resp.GetMessage())
}

func callSayHelloStream(client hellopb.GreeterClient, name string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := client.SayHelloStream(ctx, &hellopb.HelloRequest{Name: name})
	if err != nil {
		log.Printf("SayHelloStream failed: %v", err)
		return
	}

	for {
		reply, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("stream error: %v", err)
			return
		}
		log.Printf("Stream response: %s", reply.GetMessage())
	}
}
