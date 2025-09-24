package services

import (
	"asmbackend/internal/models"
	"asmbackend/internal/repositories"
	"asmbackend/internal/utils"
	"errors"
)

type AuthService struct {
	userRepo *repositories.UserRepository
}

func NewAuthService(userRepo *repositories.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

// Register xử lý logic đăng ký người dùng
func (auth *AuthService) Register(username, password string) error {
	// Kiểm tra username đã tồn tại chưa
	exists, err := auth.userRepo.CheckUserExists(username)
	if err != nil {
		return errors.New("error checking user existence")
	}
	if exists {
		return errors.New("username already exists")
	}

	// Hash mật khẩu
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return errors.New("error hashing password")
	}

	// Tạo user mới với role mặc định là "member"
	newUser := models.User{
		Username: username,
		Password: hashedPassword,
		Role:     "member",
	}

	return auth.userRepo.CreateUser(&newUser)
}

// Login xử lý logic đăng nhập
func (auth *AuthService) Login(username, password string) (string, error) {
	// Tìm user
	user, err := auth.userRepo.FindUserByUsername(username)
	if err != nil {
		return "", errors.New("invalid username or password")
	}

	// Kiểm tra mật khẩu
	if !utils.CheckPasswordHash(password, user.Password) {
		return "", errors.New("invalid username or password")
	}

	// Tạo token JWT
	token, err := utils.GenerateJWT(user.Username, user.Role)
	if err != nil {
		return "", errors.New("error generating token")
	}

	return token, nil
}

// RefreshToken xử lý logic làm mới token
func (auth *AuthService) RefreshToken(token string) (string, error) {
	newToken, err := utils.RefreshJWT(token)
	if err != nil {
		return "", errors.New("invalid or expired token")
	}
	return newToken, nil
}

func (auth *AuthService) ChangePassword(username, currentPassword, newPassword string) error {
	// Tìm user
	user, err := auth.userRepo.FindUserByUsername(username)
	if err != nil {
		return errors.New("user not found")
	}

	// Kiểm tra mật khẩu hiện tại
	if !utils.CheckPasswordHash(currentPassword, user.Password) {
		return errors.New("current password is incorrect")
	}

	// Kiểm tra mật khẩu mới không được trống
	if newPassword == "" {
		return errors.New("new password cannot be empty")
	}

	// Kiểm tra mật khẩu mới phải khác mật khẩu cũ
	if currentPassword == newPassword {
		return errors.New("new password must be different from current password")
	}

	// Hash mật khẩu mới
	hashedNewPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return errors.New("error hashing new password")
	}

	// Cập nhật mật khẩu trong database
	err = auth.userRepo.ChangePassword(username, hashedNewPassword)
	if err != nil {
		return errors.New("error updating password")
	}

	return nil
}
