# Key Management System - gRPC Server

## Overview

This KMS provides gRPC endpoints for generating and managing cryptographic keys, specifically ECDSA and ECDH keys.

## Features

- **Generate ECDSA Keys**: Generate Elliptic Curve Digital Signature Algorithm keys for signing
- **Generate ECDH Keys**: Generate Elliptic Curve Diffie-Hellman keys for key exchange
- **Key Versioning**: Automatic version management for keys
- **Key Retrieval**: Get keys by ID or retrieve the latest key by type

## Prerequisites

- Go 1.24+
- PostgreSQL database
- Protocol Buffers compiler (protoc)

## Setup

1. **Install dependencies**:

```bash
go mod download
```

2. **Configure environment**:

```bash
cp .env.example .env
# Edit .env with your database credentials
```

3. **Run database migrations** (automatic on startup):
   The application will automatically create the `key_management` table on first run.

## Running the Server

```bash
# Run directly
go run cmd/grpc/main.go

# Or build and run
go build -o bin/grpc-server cmd/grpc/main.go
./bin/grpc-server
```

The server will start on port `50051` by default (configurable via `PORT_GRPC` env var).

## gRPC Service Definition

### Methods

#### GenerateKey

Generates a new cryptographic key (ECDSA or ECDH).

**Request**:

```protobuf
message GenerateKeyRequest {
  KeyType key_type = 1;     // KEY_TYPE_ECDSA or KEY_TYPE_ECDH
  string created_by = 2;     // User identifier
}
```

**Response**:

```protobuf
message GenerateKeyResponse {
  string id = 1;
  string type = 2;
  string public_key = 3;     // Base64 encoded
  int32 version = 4;
  string created_at = 5;
  string created_by = 6;
}
```

#### GetKey

Retrieves a key by its ID.

**Request**:

```protobuf
message GetKeyRequest {
  string id = 1;
}
```

#### GetLatestKey

Retrieves the latest key of a specific type.

**Request**:

```protobuf
message GetLatestKeyRequest {
  string key_type = 1;       // "ECDSA" or "ECDH"
}
```

## Testing with grpcurl

Install grpcurl:

```bash
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
```

### List available services:

```bash
grpcurl -plaintext localhost:50051 list
```

### Generate ECDSA Key:

```bash
grpcurl -plaintext -d '{
  "key_type": 1,
  "created_by": "admin"
}' localhost:50051 keymanagement.KeyManagementService/GenerateKey
```

### Generate ECDH Key:

```bash
grpcurl -plaintext -d '{
  "key_type": 2,
  "created_by": "admin"
}' localhost:50051 keymanagement.KeyManagementService/GenerateKey
```

### Get Key by ID:

```bash
grpcurl -plaintext -d '{
  "id": "your-key-id-here"
}' localhost:50051 keymanagement.KeyManagementService/GetKey
```

### Get Latest Key:

```bash
grpcurl -plaintext -d '{
  "key_type": "ECDSA"
}' localhost:50051 keymanagement.KeyManagementService/GetLatestKey
```

## Project Structure

```
.
├── cmd/
│   └── grpc/
│       └── main.go                    # gRPC server entry point
├── proto/
│   ├── key_management.proto           # Protocol Buffer definition
│   ├── key_management.pb.go           # Generated Go code
│   └── key_management_grpc.pb.go      # Generated gRPC code
├── internal/
│   ├── config/                        # Configuration
│   │   ├── config.go
│   │   ├── cache/
│   │   └── database/
│   │       └── postgre.go
│   ├── model/
│   │   └── key_management.go          # Database model
│   ├── repository/
│   │   └── key_management.go          # Database operations
│   ├── service/
│   │   └── key_management.go          # Business logic & key generation
│   └── handler/
│       └── key_management_grpc.go     # gRPC handler
└── go.mod
```

## Key Generation Details

### ECDSA (Elliptic Curve Digital Signature Algorithm)

- **Curve**: P-256 (secp256r1)
- **Use Case**: Digital signatures for authentication and data integrity
- **Output**: Private key and public key pair
- Keys are stored with version tracking

### ECDH (Elliptic Curve Diffie-Hellman)

- **Curve**: P-256 (secp256r1)
- **Use Case**: Key exchange for establishing shared secrets
- **Output**: Private key and public key pair
- Keys are stored with version tracking

## Security Notes

- Private keys are stored in base64 encoded format
- Private keys are never exposed through the API (marked with json:"-")
- Public keys are returned in base64 encoded X.509 PKIX format
- Consider encrypting private keys at rest in production
- Use TLS for gRPC in production environments

## Database Schema

```sql
CREATE TABLE key_management (
    id VARCHAR(36) PRIMARY KEY,
    type VARCHAR(100) NOT NULL,
    priv TEXT NOT NULL,
    pub TEXT,
    secret TEXT,
    version INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(50),
    updated_at TIMESTAMP,
    updated_by VARCHAR(50)
);
```

## Development

### Regenerate Proto Files

If you modify the `.proto` file:

```bash
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       proto/key_management.proto
```

### Run Tests

```bash
go test ./...
```

## Environment Variables

| Variable    | Description       | Default     |
| ----------- | ----------------- | ----------- |
| PORT_GRPC   | gRPC server port  | 50051       |
| ENV         | Environment name  | development |
| DB_HOST     | PostgreSQL host   | localhost   |
| DB_PORT     | PostgreSQL port   | 5432        |
| DB_USER     | Database user     | postgres    |
| DB_PASSWORD | Database password | -           |
| DB_NAME     | Database name     | kms         |
| DB_SSL_MODE | SSL mode          | disable     |
| REDIS_HOST  | Redis host        | localhost   |
| REDIS_PORT  | Redis port        | 6379        |

## License

MIT
