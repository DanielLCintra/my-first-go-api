# My First Go API

This project is a simple API built with Go, demonstrating how to create a RESTful service. It includes basic functionalities such as handling GET and POST requests.

## Project Structure

```
my-first-go-api
├── cmd
│   └── main.go          # Entry point of the application
├── internal
│   ├── handlers
│   │   └── handler.go   # HTTP request handlers
│   ├── models
│   │   └── model.go     # Data structures
│   └── services
│       └── service.go   # Business logic and data manipulation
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

## Usage Examples

- **GET Request:**
  To retrieve a user, send a GET request to:
  ```
  GET /users/{id}
  ```

- **POST Request:**
  To create a new product, send a POST request to:
  ```
  POST /products
  Content-Type: application/json

  {
      "name": "Product Name",
      "price": 99.99
  }
  ```

## Contributing

Feel free to submit issues or pull requests to improve the project!