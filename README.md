# My First Go API

This project is a simple API built with Go, demonstrating how to create a RESTful service. It now provides a full CRUD for users, including an endpoint to list all users.

## Project Structure

```
my-first-go-api
├── cmd
│   └── main.go          # Entry point of the application
├── internal
│   ├── handlers
│   │   └── user_handler.go   # HTTP request handlers
│   ├── models
│   │   └── model.go     # Data structures
│   └── services
│       └── service.go   # Business logic and data manipulation for users
├── go.mod                # Module definition
├── go.sum                # Dependency checksums
└── README.md             # Project documentation
```

## Setup Instructions

1. **Clone the repository:**
   ```
   git clone <repository-url>
   cd my-first-go-api
   ```

2. **Install dependencies:**
   ```
   docker run --rm -v $(pwd):/app -w /app golang:1.25 go mod tidy
   ```

3. **Build project:**
   ```
   docker-compose build --no-cache 
   ```

4. **Run the application:**
   ```
   docker-compose up
   ```

## Contributing

Feel free to submit issues or pull requests to improve the project!
