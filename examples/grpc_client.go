package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "kms/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Connect to the gRPC server
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewKeyManagementServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Example 1: Generate an ECDSA key
	fmt.Println("=== Generating ECDSA Key ===")
	ecdsaResp, err := client.GenerateKey(ctx, &pb.GenerateKeyRequest{
		KeyType:   pb.KeyType_KEY_TYPE_ECDSA,
		CreatedBy: "test-user",
	})
	if err != nil {
		log.Fatalf("Failed to generate ECDSA key: %v", err)
	}
	fmt.Printf("ECDSA Key Generated:\n")
	fmt.Printf("  ID: %s\n", ecdsaResp.Id)
	fmt.Printf("  Type: %s\n", ecdsaResp.Type)
	fmt.Printf("  Version: %d\n", ecdsaResp.Version)
	fmt.Printf("  Public Key (first 50 chars): %s...\n", ecdsaResp.PublicKey[:min(50, len(ecdsaResp.PublicKey))])
	fmt.Printf("  Created At: %s\n", ecdsaResp.CreatedAt)
	fmt.Printf("  Created By: %s\n\n", ecdsaResp.CreatedBy)

	// Example 2: Generate an ECDH key
	fmt.Println("=== Generating ECDH Key ===")
	ecdhResp, err := client.GenerateKey(ctx, &pb.GenerateKeyRequest{
		KeyType:   pb.KeyType_KEY_TYPE_ECDH,
		CreatedBy: "test-user",
	})
	if err != nil {
		log.Fatalf("Failed to generate ECDH key: %v", err)
	}
	fmt.Printf("ECDH Key Generated:\n")
	fmt.Printf("  ID: %s\n", ecdhResp.Id)
	fmt.Printf("  Type: %s\n", ecdhResp.Type)
	fmt.Printf("  Version: %d\n", ecdhResp.Version)
	fmt.Printf("  Public Key (first 50 chars): %s...\n", ecdhResp.PublicKey[:min(50, len(ecdhResp.PublicKey))])
	fmt.Printf("  Created At: %s\n", ecdhResp.CreatedAt)
	fmt.Printf("  Created By: %s\n\n", ecdhResp.CreatedBy)

	// Example 3: Get key by ID
	fmt.Println("=== Getting Key by ID ===")
	getKeyResp, err := client.GetKey(ctx, &pb.GetKeyRequest{
		Id: ecdsaResp.Id,
	})
	if err != nil {
		log.Fatalf("Failed to get key: %v", err)
	}
	fmt.Printf("Key Retrieved:\n")
	fmt.Printf("  ID: %s\n", getKeyResp.Id)
	fmt.Printf("  Type: %s\n", getKeyResp.Type)
	fmt.Printf("  Version: %d\n\n", getKeyResp.Version)

	// Example 4: Get latest key by type
	fmt.Println("=== Getting Latest ECDSA Key ===")
	latestKeyResp, err := client.GetLatestKey(ctx, &pb.GetLatestKeyRequest{
		KeyType: "ECDSA",
	})
	if err != nil {
		log.Fatalf("Failed to get latest key: %v", err)
	}
	fmt.Printf("Latest ECDSA Key:\n")
	fmt.Printf("  ID: %s\n", latestKeyResp.Id)
	fmt.Printf("  Type: %s\n", latestKeyResp.Type)
	fmt.Printf("  Version: %d\n", latestKeyResp.Version)
	fmt.Printf("  Created At: %s\n", latestKeyResp.CreatedAt)

	fmt.Println("\n✓ All operations completed successfully!")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
