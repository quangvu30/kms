package handler

import (
	"context"
	"fmt"

	"kms/internal/model"
	"kms/internal/service"
	pb "kms/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// KeyManagementHandler implements the gRPC KeyManagementService
type KeyManagementHandler struct {
	pb.UnimplementedKeyManagementServiceServer
	service *service.KeyManagementService
}

// NewKeyManagementHandler creates a new KeyManagementHandler
func NewKeyManagementHandler(service *service.KeyManagementService) *KeyManagementHandler {
	return &KeyManagementHandler{
		service: service,
	}
}

// GenerateKey handles key generation requests
func (h *KeyManagementHandler) GenerateKey(ctx context.Context, req *pb.GenerateKeyRequest) (*pb.GenerateKeyResponse, error) {
	if req.KeyType == pb.KeyType_KEY_TYPE_UNSPECIFIED {
		return nil, status.Error(codes.InvalidArgument, "key type must be specified")
	}

	if req.CreatedBy == "" {
		return nil, status.Error(codes.InvalidArgument, "created_by is required")
	}

	var keyManagement interface{}
	var err error
	var keyTypeStr string

	switch req.KeyType {
	case pb.KeyType_KEY_TYPE_ECDSA:
		keyTypeStr = "ECDSA"
		keyManagement, err = h.service.GenerateECDSAKey(req.CreatedBy)
	case pb.KeyType_KEY_TYPE_ECDH:
		keyTypeStr = "ECDH"
		keyManagement, err = h.service.GenerateECDHKey(req.CreatedBy)
	default:
		return nil, status.Error(codes.InvalidArgument, "unsupported key type")
	}

	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("failed to generate %s key: %v", keyTypeStr, err))
	}

	// Type assertion to get the key management model
	key, ok := keyManagement.(*model.KeyManagement)
	if !ok {
		return nil, status.Error(codes.Internal, "failed to convert key management model")
	}

	return &pb.GenerateKeyResponse{
		Id:        key.ID,
		Type:      key.Type,
		PublicKey: key.Pub,
		Version:   int32(key.Version),
		CreatedAt: key.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		CreatedBy: key.CreatedBy,
	}, nil
}

// GetKey retrieves a key by ID
func (h *KeyManagementHandler) GetKey(ctx context.Context, req *pb.GetKeyRequest) (*pb.GetKeyResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	key, err := h.service.GetKeyByID(req.Id)
	if err != nil {
		return nil, status.Error(codes.NotFound, fmt.Sprintf("key not found: %v", err))
	}

	return &pb.GetKeyResponse{
		Id:        key.ID,
		Type:      key.Type,
		PublicKey: key.Pub,
		Version:   int32(key.Version),
		CreatedAt: key.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		CreatedBy: key.CreatedBy,
		UpdatedAt: key.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedBy: key.UpdatedBy,
	}, nil
}

// GetLatestKey retrieves the latest key of a specific type
func (h *KeyManagementHandler) GetLatestKey(ctx context.Context, req *pb.GetLatestKeyRequest) (*pb.GetKeyResponse, error) {
	if req.KeyType == "" {
		return nil, status.Error(codes.InvalidArgument, "key_type is required")
	}

	key, err := h.service.GetLatestKeyByType(req.KeyType)
	if err != nil {
		return nil, status.Error(codes.NotFound, fmt.Sprintf("key not found: %v", err))
	}

	return &pb.GetKeyResponse{
		Id:        key.ID,
		Type:      key.Type,
		PublicKey: key.Pub,
		Version:   int32(key.Version),
		CreatedAt: key.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		CreatedBy: key.CreatedBy,
		UpdatedAt: key.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedBy: key.UpdatedBy,
	}, nil
}
