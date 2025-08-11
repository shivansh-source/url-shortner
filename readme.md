# URL Shortener

A **scalable URL shortener** built in Go and containerized with Docker. Provides core functionality to shorten long URLs, redirect to the original link, and is designed for easy extension to persistent storage and production-grade features.

## Project Structure

```plaintext
url-shortner/
├── cmd/
│   └── server/
│       └── main.go    # Entry point, sets up routes and HTTP server
├── internal/
│   ├── datastore/
│   │   ├── store.go   # Store interface definition
│   │   └── memory.go  # In-memory implementation of Store
│   ├── service/
│   │   └── service.go # Business logic for shortening and resolving URLs
│   └── handlers/
│       └── handlers.go# HTTP handlers for API endpoints
├── go.mod             # Go module declaration
├── go.sum             # Go module checksums
├── Dockerfile         # Multi-stage Docker build for the Go application
├── docker-compose.yml # Docker Compose setup for app (and later Redis)
└── README.md          # Project overview and instructions
```

## Features

- **Shorten URLs**: POST `/shorten` with JSON `{ "url": "<long_url>" }` to receive a short code and link.
- **Redirect**: GET `/{code}` to be redirected (302) to the original URL.
- **In-Memory Storage**: Simple `MemoryStore` implementing a `Store` interface for quick prototyping.
- **Dockerized**: Multi-stage Dockerfile and Docker Compose for easy local setup and scaling.

## Usage

1. **Build and Start**

   ```bash
   docker-compose build
   docker-compose up -d
   ```

2. **Shorten a URL**

   ```bash
   curl.exe -X POST \\
     -H "Content-Type: application/json" \\
     -d '{"url":"https://example.com"}' \\
     http://localhost:8080/shorten
   ```

   Or in PowerShell:

   ```powershell
   Invoke-RestMethod -Uri http://localhost:8080/shorten -Method Post -ContentType "application/json" -Body '{"url":"https://example.com"}'
   ```

3. **Redirect**

   Visit the returned short link, e.g. `http://localhost:8080/Mnw_2ofO`, to be redirected to the original URL.

## Next Steps

- **Persistent Storage**: Swap `MemoryStore` with Redis or a SQL database by implementing the `Store` interface.
- **Rate Limiting**: Add middleware using `golang.org/x/time/rate` for request throttling.
- **Metrics & Logging**: Integrate Prometheus for metrics (`/metrics`) and structured JSON logging with `zap` or `logrus`.
- **Custom Aliases**: Allow users to specify their own short codes and domains.
- **Authentication**: Secure endpoints with API keys or OAuth2 for link management.
- **Analytics**: Build dashboards for click counts, geolocation, and referrer tracking.
- **Deployment**: Create Kubernetes manifests, HPA configuration, and CI/CD pipelines.


