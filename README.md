# 10services-docker

10 Go microservices, each with a Dockerfile for containerized deployment.

## Services

| Service            | Port | Docker build context |
|--------------------|------|----------------------|
| user-service       | 9001 | `user-service/`      |
| order-service      | 9002 | `order-service/`     |
| payment-service    | 9003 | `payment-service/`   |
| inventory-service  | 9004 | `inventory-service/` |
| cart-service       | 9005 | `cart-service/`      |
| shipping-service   | 9006 | `shipping-service/`  |
| notification-service | 9007 | `notification-service/` |
| review-service     | 9008 | `review-service/`    |
| coupon-service     | 9009 | `coupon-service/`    |
| analytics-service  | 9010 | `analytics-service/` |

## Build & Run

```bash
# build a single service
docker build -t user-service ./user-service

# run
docker run -p 9001:9001 user-service
```

## License

MIT
