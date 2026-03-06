package auth

import (
	"rainanDeveloper/golang-templ-htmx-crm/internal/config"
	"rainanDeveloper/golang-templ-htmx-crm/internal/user"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenPayload struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

type IAuthService interface {
	Register(createUserDto user.CreateUserDto) error
	Authenticate(loginDto LoginDto) (TokenPayload, error)
	Logout() error
}

type AuthService struct {
	userService user.IUserService
	cfg         *config.Config
}

func NewAuthService(userService user.IUserService, cfg *config.Config) *AuthService {
	return &AuthService{userService: userService, cfg: cfg}
}

func (s *AuthService) Register(createUserDto user.CreateUserDto) error {
	return s.userService.Create(createUserDto)
}

func (s *AuthService) Authenticate(loginDto LoginDto) (TokenPayload, error) {
	user, err := s.userService.ValidateLoginAndPassword(loginDto.Login, loginDto.Password)
	if err != nil {
		return TokenPayload{}, err
	}

	token, err := s.generateToken(user)
	if err != nil {
		return TokenPayload{}, err
	}

	return token, nil
}

func (s *AuthService) generateToken(user *user.User) (TokenPayload, error) {
	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject:   user.ID.String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(1 * time.Hour)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(s.cfg.JwtSecret))
	if err != nil {
		return TokenPayload{}, err
	}

	return TokenPayload{Token: tokenString, ExpiresAt: now.Add(1 * time.Hour)}, nil
}

func (s *AuthService) Logout() error {
	return nil
}
