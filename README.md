# Food Delivery App

A backend-focused food delivery web application built with Go, Fiber, MongoDB and JWT authentication.

## Features

- User registration and login
- JWT authentication
- Password hashing with bcrypt
- Role-based flow for admin, client and courier
- Category management
- Food management
- Cart functionality
- Order creation
- Courier order flow
- Admin panel
- Basic chat/message model
- Server-rendered HTML views

## Tech Stack

- Go
- Fiber
- MongoDB
- JWT
- bcrypt
- HTML templates
- godotenv

## Project Structure

```text
food-delivery-app/
├── config/
├── controllers/
├── middleware/
├── models/
├── routes/
├── utils/
├── views/
├── main.go
├── go.mod
├── go.sum
├── .env.example
└── README.md
Main Routes
Auth routes
Category routes
Food routes
Cart routes
Order routes
Courier routes
Admin routes
Demo Admin
Email: admin@site.com
Password: admin123

The admin user is created automatically on server startup if it does not already exist.

Environment Variables

Create a .env file:

MONGO_URI=your_mongodb_connection_string
DB_NAME=your_database_name
JWT_SECRET=your_jwt_secret
PORT=3000
How to Run

Install dependencies:

go mod tidy

Run the project:

go run main.go

Open:

http://localhost:3000