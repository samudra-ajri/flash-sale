# Scalable Coupon System

A REST API in Golang for a "Flash Sale" Coupon System.

## Prerequisites

- Docker Desktop
- Go 1.20+ (Optional, for local development)

## How to Run

1. Clone the repository.
2. Run the application using Docker Compose:

```bash
docker-compose up --build
```

The server will start on `http://localhost:8080`.

## How to Test

You can run the included stress test script to verify the "Flash Sale" and "Double Dip" scenarios.

```bash
go run cmd/test/main.go
```

## API Documentation

### Postman Collection
A Postman collection is included in this repository as `postman_collection.json`. This file contains pre-configured requests for all the API endpoints:
- **Create Coupon**: Registers a new coupon.
- **Claim Coupon**: Attempts to claim a coupon (handles concurrency).
- **Get Coupon Details**: Retrieves coupon info and claim history.

You can import this file into [Postman](https://www.postman.com/) to easily test and interact with the API.

### cURL Commands
You can also use `curl` to test the endpoints:

**Create Coupon:**
```bash
curl -X POST http://localhost:8080/api/coupons \
  -H "Content-Type: application/json" \
  -d '{"name": "PROMO_SUPER", "amount": 100}'
```

**Claim Coupon:**
```bash
curl -X POST http://localhost:8080/api/coupons/claim \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user_12345", "coupon_name": "PROMO_SUPER"}'
```

**Get Coupon Details:**
```bash
curl http://localhost:8080/api/coupons/PROMO_SUPER
```

## Architecture Notes

### Database Design
- **PostgreSQL** is used for its ACID compliance and strong consistency.
- **`coupons` table**: Stores coupon details and stock (`remaining_amount`).
- **`claims` table**: Stores the history of claims.
  - A unique constraint on `(user_id, coupon_name)` prevents a user from claiming the same coupon twice.

### Locking Strategy (Concurrency Safety)
To handle high concurrency and race conditions:
1. **Pessimistic Locking**: When a claim is attempted, we use `SELECT ... FOR UPDATE` on the coupon row. This locks the specific coupon record, preventing other transactions from modifying the stock or reading an inconsistent state until the current transaction commits or rolls back.
2. **Atomic Transaction**: The check for eligibility (implicit via unique constraint), stock check, claim insertion, and stock deduction happen within a single database transaction.
   - If the user already claimed the coupon, the `INSERT` into `claims` fails with a unique constraint violation, and the transaction is rolled back.
   - If stock is 0, the transaction is rolled back.
   - If successful, the stock is decremented and the claim is recorded atomically.

This ensures that under high load (e.g., 50 requests for 5 items), exactly 5 items are claimed, and no user can claim more than once.
