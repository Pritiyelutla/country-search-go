Country Search API (Golang)
Overview

This project is a REST API service built in Go that provides country information by integrating with the REST Countries API. It includes a custom in-memory cache, proper error handling, and unit testing.

Features
Search country by name
Custom in-memory cache (thread-safe)
External API integration
Context-based timeout handling
Clean architecture (handler, service, cache, client)
Unit testing (cache, service, handler)
Race condition safe design

API Endpoint
GET /api/countries/search
Query Parameter:
name (string): Country name
Example Request:

curl "http://localhost:8000/api/countries/search?name=India"

Example Response:

{
"name": "India",
"capital": "New Delhi",
"currency": "₹",
"population": 1380004385
}

How It Works
Request hits API handler
Service checks cache
If cache hit → return cached data
If cache miss → call external API
Transform response
Store in cache
Return result

Project Structure
main.go → server setup
handler.go → API layer
service.go → business logic
cache.go → custom cache
client.go → external API handling
*_test.go → unit tests
Setup Instructions
Clone repository
Initialize Go module:
go mod init country-search
Run application:
go run .
Test API:
http://localhost:8000/api/countries/search?name=India
Running Tests

Run all tests:
go test ./...

Run with race detection (64-bit systems only):
go test -race ./...

Note:
Race detection is not supported on 32-bit systems (windows/386).

Technical Highlights
Implemented custom Cache interface with thread-safe operations using sync.Mutex
Used dependency injection for testability
Implemented context-based timeout for HTTP calls
Handled multiple API responses by selecting exact match
Structured code using clean architecture principles
Future Improvements
Add cache expiration (TTL)
Improve logging
Add more test coverage
Dockerize the application