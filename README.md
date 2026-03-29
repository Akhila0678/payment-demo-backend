# Payment Demo Backend

A Golang-based payment processing backend with Stripe integration.

## Features

- Payment intent creation and processing
- Stripe webhook handling
- Transaction logging and history
- RESTful API endpoints
- PostgreSQL database integration

## Tech Stack

- **Language:** Go 1.21+
- **Framework:** Gin
- **Payment Provider:** Stripe
- **Database:** PostgreSQL
- **ORM:** GORM

## Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 14+
- Stripe account (test mode)

### Installation

1. Clone the repository:
```bash
git clone https://github.com/Akhila0678/payment-demo-backend.git
cd payment-demo-backend
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables:
```bash
cp .env.example .env
# Edit .env with your Stripe credentials
```

4. Run database migrations:
```bash
go run main.go migrate
```

5. Start the server:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Payments

- `POST /api/v1/payments/create-intent` - Create a payment intent
- `POST /api/v1/payments/confirm` - Confirm a payment
- `GET /api/v1/payments/:id` - Get payment details
- `GET /api/v1/payments` - List all payments

### Webhooks

- `POST /api/v1/webhooks/stripe` - Stripe webhook endpoint

## Environment Variables

See `.env.example` for all required environment variables.

## Docker

Build and run with Docker:

```bash
docker build -t payment-demo-backend .
docker run -p 8080:8080 --env-file .env payment-demo-backend
```

## Testing

```bash
go test ./...
```

## License

MIT
