package main

import (
	"fmt"
	"log"
	"net"

	"kms/internal/config"
	"kms/internal/config/database"
	"kms/internal/handler"
	"kms/internal/repository"
	"kms/internal/service"
	pb "kms/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	log.Println("Database initialized successfully")

	// Initialize repository
	keyRepo := repository.NewKeyManagementRepository(db)

	// Initialize service
	keyService := service.NewKeyManagementService(keyRepo)

	// Initialize gRPC handler
	keyHandler := handler.NewKeyManagementHandler(keyService)

	// Set default port if not specified
	port := cfg.PORT_GRPC
	if port == "" {
		port = "50051"
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Register the KeyManagement service
	pb.RegisterKeyManagementServiceServer(grpcServer, keyHandler)

	// Enable reflection for tools like grpcurl
	reflection.Register(grpcServer)

	// Start listening
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("gRPC server listening on port %s", port)
	log.Println("Available services:")
	log.Println("  - KeyManagementService")
	log.Println("    * GenerateKey (ECDSA/ECDH)")
	log.Println("    * GetKey")
	log.Println("    * GetLatestKey")

	// Start serving
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
