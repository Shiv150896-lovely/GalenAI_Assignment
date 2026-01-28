# GalenAI Assignment - Backend API

Production-ready backend API built with Go (Gin framework) and PostgreSQL for employee management with authentication and salary calculations.

## Features

- **Authentication**: JWT-based authentication with user registration and login
- **Employee Management**: Full CRUD operations for employee records
- **Salary Calculation**: Net salary calculation based on country tax rules
- **Salary Metrics**: Aggregated salary statistics by country and job title
- **Database Migrations**: Versioned, reproducible database migrations
- **API Versioning**: All endpoints prefixed with `/api/v1`

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Make sure PostgreSQL is running and accessible

## Setup Instructions

### 1. Clone the Repository

```bash
git clone https://github.com/Shiv150896-lovely/GalenAI_Assignment.git
cd GalenAI-Assignment
```

### 2. Create PostgreSQL Database

```sql
CREATE DATABASE galenai_db;
```

### 3. Configure Environment Variables

Create a `.env` file in the root directory (or update the existing one):

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=galenai_db
JWT_SECRET=your-secret-key-change-in-production
SERVER_PORT=8080
```

**Important**: Change the `JWT_SECRET` to a secure random string in production.

### 4. Install Dependencies

```bash
go mod download
```

### 5. Run the Application

```bash
go run main.go
```

The server will start on port 8080 (or the port specified in `SERVER_PORT` environment variable).

Database migrations will run automatically on startup.

## Docker (recommended)

Run API + PostgreSQL with minimal setup:

```bash
docker compose up --build
```

- API: `http://localhost:8080`
- Postgres: `localhost:5432`

Stop:

```bash
docker compose down
```

## API Endpoints

### Authentication

#### Register User
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "shiv.rana@dispatchnetwork.co",
  "password": "securepassword123"
}
```

#### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "shiv.rana@dispatchnetwork.co",
  "password": "securepassword123"
}
```

Response includes JWT token:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 3600
}
```

### Employee Management

All employee endpoints require JWT authentication. Include the token in the `Authorization` header:
```
Authorization: Bearer <your_jwt_token>
```

#### Create Employee
```http
POST /api/v1/employees
Authorization: Bearer <token>
Content-Type: application/json

{
  "full_name": "Shiv Rana",
  "job_title": "Software Engineer",
  "country": "United States",
  "salary": 100000
}
```

#### Get All Employees
```http
GET /api/v1/employees?page=1&limit=10
Authorization: Bearer <token>
```

#### Get Employee by ID
```http
GET /api/v1/employees/:id
Authorization: Bearer <token>
```

#### Update Employee
```http
PUT /api/v1/employees/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "full_name": "Shiv Updated",
  "job_title": "Senior Software Engineer",
  "country": "United States",
  "salary": 120000
}
```

#### Delete Employee
```http
DELETE /api/v1/employees/:id
Authorization: Bearer <token>
```

### Salary Calculation

#### Calculate Net Salary
```http
GET /api/v1/employees/:id/salary/calculate
Authorization: Bearer <token>
```

**Tax Rules**:
- India: 10% deduction
- United States: 12% deduction
- All other countries: 0% deduction

### Salary Metrics

#### Country Salary Metrics
```http
GET /api/v1/salary/metrics/country/:country
Authorization: Bearer <token>
```

Returns minimum, maximum, and average salary for the specified country.

#### Job Title Salary Metrics
```http
GET /api/v1/salary/metrics/job-title/:jobTitle
Authorization: Bearer <token>
```

Returns average salary for the specified job title.

## Project Structure

```
GalenAI-Assignment/
├── config/              # Configuration management
├── database/            # Database connection and migrations
├── handler/             # HTTP request handlers
├── middleware/          # Authentication and error handling middleware
├── models/              # Data models
├── repository/          # Data access layer
├── routes/              # Route definitions
├── service/             # Business logic layer
├── utils/               # Utility functions (JWT, password hashing)
├── .env                 # Environment variables
├── main.go              # Application entry point
└── README.md            # This file
```

## Database Schema

### Users Table
- `id` (SERIAL PRIMARY KEY)
- `email` (VARCHAR UNIQUE NOT NULL)
- `password_hash` (VARCHAR NOT NULL)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

### Employees Table
- `id` (SERIAL PRIMARY KEY)
- `full_name` (VARCHAR NOT NULL)
- `job_title` (VARCHAR NOT NULL)
- `country` (VARCHAR NOT NULL)
- `salary` (DECIMAL NOT NULL, CHECK salary > 0)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

See `ERD.md` for the complete Entity Relationship Diagram.

## Testing

You can test the API using tools like:
- Postman
- cURL
- HTTPie

### Example cURL Commands

#### Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"shiv.rana@dispatchnetwork.co","password":"password123"}'
```

#### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"shiv.rana@dispatchnetwork.co","password":"password123"}'
```

#### Create Employee (with token)
```bash
curl -X POST http://localhost:8080/api/v1/employees \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your_token>" \
  -d '{
    "full_name": "Shiv Rana",
    "job_title": "Software Engineer",
    "country": "United States",
    "salary": 100000
  }'
```

## Error Handling

The API returns appropriate HTTP status codes:
- `200 OK`: Successful request
- `201 Created`: Resource created successfully
- `400 Bad Request`: Invalid input data
- `401 Unauthorized`: Missing or invalid JWT token
- `404 Not Found`: Resource not found
- `500 Internal Server Error`: Server errors

Error responses follow this format:
```json
{
  "error": "Error message here"
}
```

## Security

- Passwords are hashed using bcrypt
- JWT tokens expire after 1 hour
- All non-authentication endpoints require valid JWT token
- SQL injection prevention via parameterized queries

## License

This project is part of a take-home assignment.
