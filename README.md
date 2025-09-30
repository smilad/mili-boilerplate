# Clean Architecture Go Boilerplate with DDD

A comprehensive clean architecture boilerplate for Go applications implementing Domain-Driven Design (DDD) patterns, using Echo framework, GORM, and Uber FX for dependency management.

## Project Structure

```
clean-arch/
├── cmd/                          # Application entry points
│   ├── main.go                   # Main application
│   └── cli/                      # CLI application
│       └── main.go
├── internal/                     # Private application code
│   ├── domain/                   # Domain layer (business logic)
│   │   ├── entities/             # Domain entities and aggregates
│   │   ├── value_objects/        # Value objects (Email, UserID, etc.)
│   │   ├── events/               # Domain events
│   │   ├── errors/               # Domain-specific errors
│   │   ├── services/             # Domain services
│   │   ├── repositories/         # Repository interfaces and implementations
│   │   └── usecases/             # Use case interfaces and implementations
│   ├── adapters/                 # External system adapters
│   │   ├── database/             # Database adapters (PostgreSQL, SQLite)
│   │   └── messaging/            # Messaging adapters (NATS)
│   ├── server/                   # Server implementations
│   │   ├── http/                 # HTTP server with routes and middleware
│   │   └── grpc/                 # gRPC server implementation
│   └── handlers/                 # Request/Response handlers
│       ├── http/                 # HTTP handlers
│       │   ├── dto/              # Data transfer objects
│       │   └── middleware/       # HTTP middleware
│       └── grpc/                 # gRPC handlers
├── pkg/                          # Public packages
│   └── config/                   # Configuration management
├── proto/                        # Protocol buffer definitions
│   └── user.proto
├── scripts/                      # Build and utility scripts
│   └── generate-proto.sh
├── go.mod                        # Go module file
├── env.example                   # Environment variables example
├── Makefile                      # Build automation
├── Dockerfile                    # Container configuration
└── README.md                     # This file
```

## Features

- **Clean Architecture**: Separation of concerns with clear layer boundaries
- **Domain-Driven Design**: Value objects, aggregates, domain events, and domain services
- **Dependency Injection**: Uber FX for advanced dependency management
- **Database Support**: GORM with SQLite (easily extensible to PostgreSQL)
- **HTTP Server**: Echo framework with comprehensive middleware
- **gRPC Server**: High-performance gRPC API with protocol buffers
- **Graceful Shutdown**: Proper application lifecycle management
- **Configuration Management**: Environment-based configuration with validation
- **Domain Events**: Event-driven architecture with domain events
- **Error Handling**: Custom domain errors and proper error propagation
- **Business Rules**: Domain services for complex business logic validation
- **Dual API Support**: Both HTTP REST and gRPC APIs
- **Command Pattern**: CLI interface for running commands
- **External Adapters**: Clean separation of external connections (DB, NATS)
- **Configuration Management**: Centralized config in pkg/config
- **Example Implementation**: User aggregate with CRUD operations

## Getting Started

### Prerequisites

- Go 1.21 or higher
- Git
- Protocol Buffers compiler (protoc)
- Go protobuf plugins

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd clean-arch
```

2. Install dependencies:
```bash
make install-deps
go mod tidy
```

3. Generate protobuf files:
```bash
make proto
```

4. Copy environment file:
```bash
cp env.example .env
```

5. Run the application:
```bash
# Run servers
make server
# or
go run cmd/cli/main.go server

# Run migrations
make migrate
# or
go run cmd/cli/main.go migrate

# List available commands
go run cmd/cli/main.go help
```

The servers will start on:
- HTTP: port 8080
- gRPC: port 9090

## API Endpoints

### Health Check
- `GET /health` - Health check endpoint

### Users (HTTP REST API)
- `POST /api/v1/users` - Create a new user
- `GET /api/v1/users/:id` - Get user by ID
- `PUT /api/v1/users/:id` - Update user
- `DELETE /api/v1/users/:id` - Delete user (soft delete)
- `GET /api/v1/users` - List users (with pagination)

### Users (gRPC API)
- `CreateUser` - Create a new user
- `GetUser` - Get user by ID
- `UpdateUser` - Update user
- `DeleteUser` - Delete user (soft delete)
- `ListUsers` - List users (with pagination)

### Configuration

The application uses environment variables for configuration. See `env.example` for available options:

- `APP_NAME`: Application name
- `APP_VERSION`: Application version
- `APP_ENV`: Environment (development/staging/production)
- `APP_DEBUG`: Debug mode
- `SERVER_PORT`: Server port
- `SERVER_HOST`: Server host
- `DB_DRIVER`: Database driver (sqlite/postgres)
- `DB_NAME`: Database name
- `JWT_SECRET`: JWT secret key
- `LOG_LEVEL`: Logging level

### Example Usage

#### HTTP REST API

Create a user:
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"email": "john@example.com", "name": "John Doe"}'
```

Get all users:
```bash
curl http://localhost:8080/api/v1/users
```

#### gRPC API

Test with grpcurl (install with `go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest`):

```bash
# List services
grpcurl -plaintext localhost:9090 list

# Create a user
grpcurl -plaintext -d '{"email": "john@example.com", "name": "John Doe"}' \
  localhost:9090 user.UserService/CreateUser

# Get a user
grpcurl -plaintext -d '{"id": 1}' \
  localhost:9090 user.UserService/GetUser
```

## Architecture Layers

### Domain Layer (DDD)
- **Entities**: Core business objects and aggregates
- **Value Objects**: Immutable objects representing concepts (Email, UserID)
- **Domain Events**: Events that occur in the domain
- **Domain Services**: Complex business logic that doesn't belong to entities
- **Repositories**: Interfaces for data access
- **Use Cases**: Application-specific business logic
- **Domain Errors**: Business-specific error types

### Adapters Layer
- **Database**: Database connection adapters (PostgreSQL, SQLite)
- **Messaging**: Messaging adapters (NATS)
- **Server**: HTTP and gRPC server setup

### Application Layer
- **Commands**: Command pattern implementation
- **CLI**: Command line interface
- **FX**: Uber FX dependency injection

### Infrastructure Layer
- **Logging**: Syslog logging implementation
- **Repositories**: Repository implementations that depend on database adapters

### Handlers Layer
- **HTTP**: Echo HTTP request/response handling
- **gRPC**: Protocol buffer-based gRPC handling
- **DTOs**: Data transfer objects
- **Middleware**: Cross-cutting concerns

## DDD Patterns Implemented

### Value Objects
- `Email`: Validates email format and provides immutability
- `UserID`: Represents user identifiers with validation

### Aggregates
- `User`: Root aggregate with business rules and domain events

### Domain Events
- `UserCreatedEvent`: Raised when a user is created
- `UserUpdatedEvent`: Raised when a user is updated
- `UserDeletedEvent`: Raised when a user is deleted

### Domain Services
- `UserDomainService`: Handles complex business rules like email uniqueness

### Repository Pattern
- `UserRepository`: Interface for user data operations
- Database implementations in adapters layer

## Command Pattern

The application includes a command pattern for running various operations:

### Available Commands

- `migrate` - Run database migrations
- `server` - Start HTTP and gRPC servers
- `help` - Show help information
- `list` - List all available commands

### Usage

```bash
# Run a specific command
go run cmd/cli/main.go <command>

# Examples
go run cmd/cli/main.go migrate
go run cmd/cli/main.go server
go run cmd/cli/main.go help
```

### Adding New Commands

1. Create a new command in `internal/application/commands/`
2. Implement the `Command` interface
3. Register the command in the FX module
4. Add CLI help text if needed

## Configuration

The application uses environment variables for configuration. See `env.example` for available options:

- `PORT`: Server port (default: 8080)
- `GIN_MODE`: Gin mode (debug/release)
- `DB_DRIVER`: Database driver (sqlite/postgres)
- `DB_NAME`: Database name
- `JWT_SECRET`: JWT secret key

## Database

The application uses SQLite by default for simplicity. To use PostgreSQL:

1. Update the database configuration in `env.example`
2. Modify the database connection in `internal/infrastructure/database/connection.go`
3. Add PostgreSQL driver to `go.mod`

## Adding New Features

1. **Domain Layer**: Define entities, repository interfaces, and use cases
2. **Infrastructure Layer**: Implement repositories and add to container
3. **Presentation Layer**: Create handlers and DTOs
4. **Routes**: Add routes in `internal/infrastructure/server/server.go`

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is open source and available under the [MIT License](LICENSE).
