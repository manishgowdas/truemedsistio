package main

import (
	"context"
	"io"
	"log"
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

	// 1. Unary call
	callSayHello(client, "World")

	// 2. Server-streaming call
	callSayHelloStream(client, "Streamer")
}

func callSayHello(client hellopb.GreeterClient, name string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.SayHello(ctx, &hellopb.HelloRequest{Name: name})
	if err != nil {
		log.Fatalf("SayHello failed: %v", err)
	}
	log.Printf("Unary response: %s", resp.GetMessage())
}

func callSayHelloStream(client hellopb.GreeterClient, name string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := client.SayHelloStream(ctx, &hellopb.HelloRequest{Name: name})
	if err != nil {
		log.Fatalf("SayHelloStream failed: %v", err)
	}

	for {
		reply, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("stream error: %v", err)
		}
		log.Printf("Stream response: %s", reply.GetMessage())
	}
}
