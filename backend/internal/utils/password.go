package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword tạo hash từ mật khẩu
func HashPassword(password string) (string, error) {
	// Tạo hash với bcrypt và độ khó mặc định
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

// CheckPasswordHash kiểm tra mật khẩu với hash đã lưu
func CheckPasswordHash(password, hashedPassword string) bool {
	// So sánh mật khẩu với hash
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}
