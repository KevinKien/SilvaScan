package repositories

import (
	"asmbackend/internal/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CheckUserExists kiểm tra username đã tồn tại
func (r *UserRepository) CheckUserExists(username string) (bool, error) {
	var count int64
	err := r.db.Model(&models.User{}).Where("username = ?", username).Count(&count).Error
	return count > 0, err
}

// CreateUser tạo user mới
func (r *UserRepository) CreateUser(user *models.User) error {
	return r.db.Create(user).Error
}

// FindUserByUsername tìm user theo username
func (r *UserRepository) FindUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// ChangePassword cập nhật mật khẩu cho user
func (r *UserRepository) ChangePassword(username, newPassword string) error {
	return r.db.Model(&models.User{}).
		Where("username = ?", username).
		Update("password", newPassword).Error
}
