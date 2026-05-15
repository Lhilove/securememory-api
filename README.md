# SecureMemory API

A secure REST API built in Go demonstrating real-world security 
practices in API development.

## Endpoints

| Method | Endpoint    | Description        |
|--------|------------ |-------------       |
| GET    | /users      | Get all users      |
| GET    | /users/{id} | Get one user by ID |
| POST   | /users      | Create a new user  |
| PUT    | /users/{id} | Update a user      |
| DELETE | /users/{id} | Delete a user      |

## Security Features
- Password field hidden from all API responses using `json:"-"`
- UUID generated server-side; clients cannot set their own ID
- Content-Type headers enforced on every endpoint
- Excessive data exposure mitigation; create endpoint returns only message and ID, not full user object
- HTTP method restriction per endpoint

## Tech Stack
- Go
- Gorilla Mux
- UUID (google/uuid)

## Project Structure
    securememory-api/
    ├── main.go
    ├── models/
    │   └── user.go
    └── controllers/
        └── user_controllers.go

## Part of
SecureMemory API is the second phase of the SecureMemory project, evolving from a CLI data store to a REST API. Both are building blocks toward SecureFlow, an end-to-end secure fintech microservices platform on AWS with real-world SSDLC.

## Coming Soon
- JWT authentication
- Role-based access control (RBAC)
- Password hashing with bcrypt
- PostgreSQL or MongoDB integration

