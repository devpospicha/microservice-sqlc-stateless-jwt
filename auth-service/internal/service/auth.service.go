package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"auth-service/config"
	db "auth-service/db/sqlc"
	"auth-service/internal/domain"
	"auth-service/internal/repository"
	"auth-service/pkg/utils"

	"github.com/golang-jwt/jwt"
	"github.com/redis/go-redis/v9"
)

type authService struct {
	store *repository.Store
	rdb   *redis.Client
	cfg   *config.Config
}

func NewAuthService(store *repository.Store, rdb *redis.Client, cfg *config.Config) domain.AuthService {
	return &authService{
		store: store,
		rdb:   rdb,
		cfg:   cfg,
	}
}
func (s *authService) Login(ctx context.Context, req domain.LoginRequest) (interface{}, error) {
	dbUser, err := s.store.GetUserByUsername(ctx, sql.NullString{
		String: req.Username,
		Valid:  true,
	})
	if err != nil {
		return "", errors.New("Invalid credentials")
	}
	user := domain.UserAuthResponse{
		ID:          dbUser.ID,
		Username:    dbUser.Username.String,
		Fname:       dbUser.Fname.String,
		Lname:       dbUser.Lname.String,
		RoleID:      dbUser.RoleID.Int64,
		CompanyID:   dbUser.CompanyID.Int64,
		DeptManager: dbUser.DeptManager.String,
		AccessLevel: dbUser.AccessLevel.Int64,
		Status:      dbUser.Status.Bool,
	}
	var dbHash string
	if dbUser.Password.Valid {
		dbHash = dbUser.Password.String
	}
	err = utils.ComparePasswordss(dbHash, req.Password, s.cfg.JWTSecret)
	if err != nil {
		log.Printf("Password mismatch for %s: %v", req.Username, err)
		return "", errors.New("invalid credentials")
	}
	// generate token
	token, err := s.GenerateToken(&user)
	if err != nil {
		return nil, err
	}
	response := struct {
		Token string                  `json:"token"`
		User  domain.UserAuthResponse `json:"user"`
	}{
		Token: token,
		User:  user,
	}
	userKey := fmt.Sprintf("user:%d", user.ID)
	jsonData, _ := json.Marshal(response)
	s.rdb.Set(ctx, userKey, jsonData, 24*time.Hour)
	return response, nil
}

func (s *authService) GenerateToken(user *domain.UserAuthResponse) (string, error) {
	claims := jwt.MapClaims{
		"sub":          user.ID,
		"exp":          time.Now().Add(time.Hour * time.Duration(s.cfg.JWTExpiryHour)).Unix(),
		"iat":          time.Now().Unix(),
		"username":     user.Username,
		"id":           user.ID,
		"role_id":      user.RoleID,
		"company_id":   user.CompanyID,
		"dept_manager": user.DeptManager,
		"access_level": user.AccessLevel,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		log.Printf("JWT Error: %v", err)
		return "", errors.New("failed to generate token")
	}

	return tokenString, nil
}
func (s *authService) Signup(ctx context.Context, req domain.LoginRequest) error {
	hashed, err := utils.HashPassword(req.Password)
	if err != nil {
		return err
	}

	// sqlc generates the struct based on the order and number of '?' in your query
	return s.store.CreateUser(ctx, db.CreateUserParams{
		Username:  sql.NullString{String: req.Username, Valid: true},
		Password:  sql.NullString{String: hashed, Valid: true},
		FirstName: sql.NullString{String: "", Valid: false},
		LastName:  sql.NullString{String: "", Valid: false},
		Email:     sql.NullString{String: "", Valid: false},
		Status:    sql.NullBool{Bool: true, Valid: true},
	})
}

func (s *authService) Logout(ctx context.Context, token string) error {
	expiry := time.Duration(s.cfg.JWTExpiryHour) * time.Hour
	// Add to blacklist
	return s.rdb.Set(ctx, "blacklist:"+token, "revoked", expiry).Err()
}

func (s *authService) Validate(ctx context.Context, token string) (bool, error) {
	val, err := s.rdb.Get(ctx, "blacklist:"+token).Result()
	if err == nil && val == "revoked" {
		return false, errors.New("token has been logged out")
	}
	return utils.ValidateToken(token, s.cfg.JWTSecret)
}
