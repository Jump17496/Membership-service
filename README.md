# KBAO Membership Service

A wallet and loyalty system REST API service built with Go, following clean architecture principles with clear separation between HTTP, Controller, Service, and Repository layers.

## Project Structure

```
.
├── src/                    # Source code directory
│   ├── cmd/               # Command-line applications and CLI commands
│   ├── config/            # Configuration files (YAML)
│   ├── controller/        # HTTP request handlers
│   │   └── wallet/        # Wallet-specific controllers
│   ├── custom_error/      # Custom error definitions and error codes
│   ├── database/          # Database connections and drivers
│   │   ├── postgresql/    # PostgreSQL connection and migrations
│   │   └── redis/         # Redis connection
│   ├── docs/              # API documentation (Swagger)
│   ├── dto/               # Data Transfer Objects
│   │   ├── wallet/        # Wallet-specific DTOs
│   │   └── common/        # Common response DTOs
│   ├── global_variable/   # Global constants and system variables
│   ├── interface/         # HTTP interfaces and API routes
│   │   └── http/          # HTTP server and middleware
│   │       └── api/       # API route definitions
│   │           └── v1/   # Version 1 API endpoints
│   ├── logger/            # Logging utilities
│   ├── repository/        # Data access layer
│   │   └── wallet/        # Wallet data repository
│   ├── service/            # Business logic layer
│   │   └── wallet/        # Wallet business logic
│   ├── util/              # Utility functions and helpers
│   ├── go.mod             # Go module dependencies
│   ├── go.sum             # Go module checksums
│   └── main.go            # Application entry point
├── docker-compose.yml     # Docker Compose configuration (if needed)
├── Dockerfile             # Docker configuration (if needed)
└── README.md              # This file
```

## Features

- **Wallet Management**: Get wallet balances for customers
- **Point Earning**: Earn points for customers
- **Point Burning**: Burn points with balance validation
- **Point Exchange**: Exchange points between different types using exchange rates
- **Idempotency**: All POST endpoints support idempotency using `X-Request-ID` header
- **Transaction Logging**: All API requests and responses are logged
- **Database Transactions**: All balance updates run inside database transactions
- **Soft Delete**: All tables support soft delete using `deleted_at`
- **Race Condition Prevention**: Uses SQL atomic updates to prevent race conditions

## Database Schema

The service uses the following tables:

- `customers`: Customer information
- `points`: Point type definitions
- `point_balances`: Customer point balances
- `exchange_rates`: Exchange rates between point types
- `point_transactions`: Transaction history for all balance changes
- `transaction_logs`: API request/response logs
- `idempotency_keys`: Idempotency key storage

## Prerequisites

- Go 1.24.0 or later
- PostgreSQL (for database)
- Redis (optional, for caching)

## Local Development Setup

### 1. Clone and Setup

```sh
git clone <repository-url>
cd kbao-membership-service
```

### 2. Install Dependencies

```sh
cd src
go mod download
```

### 3. Configuration

Configure your application by editing the configuration file in `src/config/config.yaml`:

- `config.yaml` - Main configuration

### 4. Database Setup

Run database migrations:

```sh
cd src
go run main.go migrate
```

### 5. Run the Application

#### Using Go directly:

```sh
cd src
go run main.go serve
```

#### With specific configuration:

```sh
cd src
go run main.go serve --config=config/config.yaml
```

## API Endpoints

### GET /api/v1/wallet?customer_id={id}

Get wallet balance for a customer.

**Query Parameters:**
- `customer_id` (required): Customer ID

**Response:**
```json
{
  "response_code": 0,
  "response_message": "Success",
  "data": {
    "customer_id": "CUST001",
    "balances": [
      {
        "point_type": "loyalty",
        "balance": "1000.00"
      }
    ]
  }
}
```

### POST /api/v1/earn

Earn points for a customer.

**Headers:**
- `X-Request-ID` (optional): Request ID for idempotency

**Request Body:**
```json
{
  "customer_id": "CUST001",
  "point_type": "loyalty",
  "amount": "100.00",
  "reference_id": "REF001",
  "description": "Purchase reward"
}
```

**Response:**
```json
{
  "response_code": 0,
  "response_message": "Success",
  "data": {
    "customer_id": "CUST001",
    "point_type": "loyalty",
    "amount": "100.00",
    "balance_before": "1000.00",
    "balance_after": "1100.00",
    "transaction_id": 1
  }
}
```

### POST /api/v1/burn

Burn points for a customer. Validates balance before deducting.

**Headers:**
- `X-Request-ID` (optional): Request ID for idempotency

**Request Body:**
```json
{
  "customer_id": "CUST001",
  "point_type": "loyalty",
  "amount": "50.00",
  "reference_id": "REF002",
  "description": "Reward redemption"
}
```

**Response:**
```json
{
  "response_code": 0,
  "response_message": "Success",
  "data": {
    "customer_id": "CUST001",
    "point_type": "loyalty",
    "amount": "50.00",
    "balance_before": "1100.00",
    "balance_after": "1050.00",
    "transaction_id": 2
  }
}
```

### POST /api/v1/exchange

Exchange points from one type to another.

**Headers:**
- `X-Request-ID` (optional): Request ID for idempotency

**Request Body:**
```json
{
  "customer_id": "CUST001",
  "from_point_type": "loyalty",
  "to_point_type": "cashback",
  "amount": "100.00",
  "reference_id": "REF003",
  "description": "Point exchange"
}
```

**Response:**
```json
{
  "response_code": 0,
  "response_message": "Success",
  "data": {
    "customer_id": "CUST001",
    "from_point_type": "loyalty",
    "to_point_type": "cashback",
    "from_amount": "100.00",
    "to_amount": "50.00",
    "exchange_rate": "0.5",
    "from_balance_before": "1050.00",
    "from_balance_after": "950.00",
    "to_balance_before": "0.00",
    "to_balance_after": "50.00",
    "from_transaction_id": 3,
    "to_transaction_id": 4
  }
}
```

## Idempotency

All POST endpoints (`/earn`, `/burn`, `/exchange`) support idempotency. If you send the same request with the same `X-Request-ID` header, the service will return the cached response without applying the transaction again.

## Error Handling

The service uses a consistent error response format:

```json
{
  "response_code": 900001,
  "response_message": "Request payload validation failed"
}
```

Common error codes:
- `900001`: Validation error
- `900010`: Insufficient balance
- `900011`: Exchange rate not found
- `900012`: Customer not found
- `900013`: Point type not found

## Testing

```sh
cd src
go test ./...
```

## Architecture

The project follows clean architecture principles:

- **Controller Layer**: Handles HTTP requests, validates input, manages idempotency, and formats responses
- **Service Layer**: Contains business logic (earn, burn, exchange operations)
- **Repository Layer**: Manages data persistence and database operations with transaction support
- **DTO Layer**: Data Transfer Objects for API communication
- **Database Layer**: PostgreSQL connection and migrations

All balance updates run inside database transactions to ensure atomicity and prevent race conditions.
