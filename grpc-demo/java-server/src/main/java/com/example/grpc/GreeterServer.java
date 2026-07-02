package com.example.grpc;

import io.grpc.Server;
import io.grpc.ServerBuilder;
import io.grpc.stub.StreamObserver;

import java.io.IOException;
import java.util.concurrent.atomic.AtomicLong;

public class GreeterServer {

    private static final int PORT = 50051;

    // Kubernetes sets HOSTNAME to the pod name by default -- use it to
    // identify which replica handled a given request, so you can see (both
    // in this server's logs AND in the client's logs, since it's echoed
    // back in the reply message) whether traffic is landing evenly across
    // pods or sticking to just one.
    private static final String POD_NAME = System.getenv().getOrDefault("HOSTNAME", "unknown-pod");

    private static final AtomicLong requestCount = new AtomicLong(0);

    public static void main(String[] args) throws IOException, InterruptedException {
        Server server = ServerBuilder.forPort(PORT)
                .addService(new GreeterServiceImpl())
                .build();

        server.start();
        System.out.println("Java gRPC server started on pod [" + POD_NAME + "], listening on port " + PORT);

        Runtime.getRuntime().addShutdownHook(new Thread(() -> {
            System.out.println("[" + POD_NAME + "] Shutting down gRPC server... total requests served: " + requestCount.get());
            server.shutdown();
        }));

        server.awaitTermination();
    }

    /**
     * Implements the Greeter service defined in proto/hello.proto
     */
    static class GreeterServiceImpl extends GreeterGrpc.GreeterImplBase {

        @Override
        public void sayHello(HelloRequest request, StreamObserver<HelloReply> responseObserver) {
            long count = requestCount.incrementAndGet();
            System.out.println("[" + POD_NAME + "] SayHello request #" + count + " from " + request.getName());

            String message = "Hello, " + request.getName() + "! (from pod " + POD_NAME + ")";
            HelloReply reply = HelloReply.newBuilder().setMessage(message).build();

            responseObserver.onNext(reply);
            responseObserver.onCompleted();
        }

        @Override
        public void sayHelloStream(HelloRequest request, StreamObserver<HelloReply> responseObserver) {
            long count = requestCount.incrementAndGet();
            System.out.println("[" + POD_NAME + "] SayHelloStream request #" + count + " from " + request.getName());

            for (int i = 1; i <= 5; i++) {
                String message = "Hello #" + i + ", " + request.getName() + "! (streamed from pod " + POD_NAME + ")";
                responseObserver.onNext(HelloReply.newBuilder().setMessage(message).build());
                try {
                    Thread.sleep(500);
                } catch (InterruptedException e) {
                    Thread.currentThread().interrupt();
                }
            }
            responseObserver.onCompleted();
        }
    }
}
