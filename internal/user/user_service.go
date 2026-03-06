package user

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type IUserService interface {
	Create(createUserDto CreateUserDto) error
	ValidateLoginAndPassword(login string, password string) (*User, error)
}

type UserService struct {
	userRepository IUserRepository
}

func NewUserService(userRepository IUserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func (s *UserService) Create(createUserDto CreateUserDto) error {
	user := User{
		Name:         createUserDto.Name,
		Login:        createUserDto.Login,
		PasswordHash: createUserDto.Password,
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashedPassword)

	return s.userRepository.Create(&user)
}

func (s *UserService) ValidateLoginAndPassword(login string, password string) (*User, error) {
	defaultError := fmt.Errorf("invalid login or password") // Default error message for invalid login or password due to security reasons
	user, err := s.userRepository.GetByLogin(login)
	if err != nil {
		return nil, defaultError
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, defaultError
	}

	return user, nil
}
