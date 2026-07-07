# Week 5 Day 1 - User Authentication API

##  Task
Implement User Registration API with authentication basics and password hashing.

This project demonstrates how to create a secure user registration backend using Go, Gin framework, PostgreSQL database, GORM ORM, and bcrypt password hashing.


##  Features

- User Registration API
- Password Hashing using bcrypt
- PostgreSQL Database Integration
- GORM Auto Migration
- REST API using Gin Framework
- Secure password storage


##  Tech Stack

- Go (Golang)
- Gin Web Framework
- PostgreSQL
- GORM
- bcrypt
- REST API


## 📂 Project Structure

```
GO_day21/

├── main.go
├── go.mod
├── go.sum
│
├── config/
│   └── database.go
│
├── models/
│   └── user.go
│
├── controllers/
│   └── authController.go
│
└── routes/
    └── routes.go
```


##  Installation

Clone the repository

```bash
git clone <repository-url>

cd GO_day21
```


Install dependencies

```bash
go mod tidy
```


## Database Setup

Create PostgreSQL database:

```sql
CREATE DATABASE blogdb;
```


Database connection:

```go
postgres://snehamittal@localhost:5432/blogdb?sslmode=disable
```


##  Run Project

Start server:

```bash
go run .
```


Successful Output:

```
Database Connected Successfully

[GIN-debug] Listening and serving HTTP on :8080
```


##  API Endpoints


### User Registration


**POST**

```
http://localhost:8080/api/auth/register
```


Request Body:

```json
{
    "name":"Sneha",
    "email":"sneha@gmail.com",
    "password":"12345678"
}
```


Response:

```json
{
    "message":"User Registered Successfully",
    "user":{
        "id":1,
        "name":"Sneha",
        "email":"sneha@gmail.com"
    }
}
```


##  Password Security

User passwords are encrypted before storing.

Example:

Normal password:

```
12345678
```

Stored password:

```
$2a$10$zXt823jdhshA....
```

Hashing is implemented using:

```go
bcrypt.GenerateFromPassword()
```


## Database Table


Users Table:

| Column | Type |
|---|---|
| id | Primary Key |
| name | String |
| email | Unique String |
| password | Hashed String |



## Learning Outcomes

Completed:

✔ REST API creation  
✔ Gin routing  
✔ PostgreSQL connection  
✔ GORM models  
✔ User registration flow  
✔ Password encryption with bcrypt  
