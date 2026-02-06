package domain

import (
	"context"
)

// LoginRequest defines the payload
type LoginRequest struct {
	Username string `json:"username" validate:"required,min=3,max=32"`
	Password string `json:"password" validate:"required,min=6"`
}

// LoginResponse defines
type LoginResponse struct {
	Token string `json:"token"`
}

// User represents the core user entity within the domain
type User struct {
	ID           int64  `json:"id"`
	Fname        string `json:"fname"`
	Lname        string `json:"lname"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	RoleID       int64  `json:"role_id"`
	CompanyID    int64  `json:"company_id"`
	Sex          string `json:"sex"`
	Phone        string `json:"phone"`
	Status       bool   `json:"status"`
	Token        string `json:"token"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	DepartmentID int64  `json:"department_id"`
	Email        string `json:"email"`
	Position     string `json:"position"`
	Description  string `json:"description"`
	DeptManager  string `json:"dept_manager"`
	AccessLevel  int64  `json:"access_level"`
}
type UserAuthResponse struct {
	ID           int64  `json:"id"`
	Fname        string `json:"fname"`
	Lname        string `json:"lname"`
	Username     string `json:"username"`
	RoleID       int64  `json:"role_id"`
	CompanyID    int64  `json:"company_id"`
	Status       bool   `json:"status"`
	DepartmentID int64  `json:"department_id"`
	DeptManager  string `json:"dept_manager"`
	AccessLevel  int64  `json:"access_level"`
	Email        string `json:"email"`
}

// AuthService defines the business logic contract
type AuthService interface {
	Signup(ctx context.Context, req LoginRequest) error
	Login(ctx context.Context, req LoginRequest) (interface{}, error)
	Logout(ctx context.Context, token string) error
	Validate(ctx context.Context, token string) (bool, error)
}
