## Build from the REPO ROOT (not this folder), because the pom.xml needs
## ../proto (the shared hello.proto) available in the build context:
##   docker build -f java-server/Dockerfile -t grpc-demo-server:latest .

FROM maven:3.9-eclipse-temurin-17 AS build
WORKDIR /build
COPY proto ./proto
COPY java-server/pom.xml ./java-server/pom.xml
COPY java-server/src ./java-server/src
WORKDIR /build/java-server
RUN mvn clean package -DskipTests

FROM eclipse-temurin:17-jre
WORKDIR /app
COPY --from=build /build/java-server/target/grpc-demo-server-1.0.0.jar app.jar
EXPOSE 50051
ENTRYPOINT ["java", "-jar", "app.jar"]
