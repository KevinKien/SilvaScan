package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/dgrijalva/jwt-go"
)

// Biến toàn cục để lưu trữ secret key và thời gian sống của token
var jwtSecretKey string
var tokenDuration time.Duration

// InitJWT khởi tạo secret key và thời gian sống của token từ cấu hình
func InitJWT(secret string, duration time.Duration) {
	jwtSecretKey = secret
	tokenDuration = duration
}

// Claims là cấu trúc payload của JWT
type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.StandardClaims
}

// GenerateJWT tạo token mới
func GenerateJWT(username, role string) (string, error) {
	fmt.Println(jwtSecretKey)
	// Kiểm tra xem jwtSecretKey đã được khởi tạo chưa
	if jwtSecretKey == "" {
		return "", errors.New("JWT secret key not initialized")
	}

	// Thiết lập thời gian hết hạn cho token
	expirationTime := time.Now().Add(tokenDuration)

	// Tạo claims
	claims := &Claims{
		Username: username,
		Role:     role,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
		},
	}

	// Tạo token với phương thức ký HMAC SHA256 và claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Ký token với secret key
	return token.SignedString([]byte(jwtSecretKey))
}

// ValidateJWT xác thực token và trả về claims nếu hợp lệ
func ValidateJWT(tokenStr string) (*Claims, error) {
	// Kiểm tra xem jwtSecretKey đã được khởi tạo chưa
	if jwtSecretKey == "" {
		return nil, errors.New("JWT secret key not initialized")
	}

	// Phân tích token với claims
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Kiểm tra phương thức ký
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(jwtSecretKey), nil
	})

	if err != nil {
		return nil, err
	}

	// Chuyển đổi claims nếu token hợp lệ
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	// Kiểm tra thời gian hết hạn
	if time.Unix(claims.ExpiresAt, 0).Before(time.Now()) {
		return nil, errors.New("token is expired")
	}

	return claims, nil
}

// RefreshJWT làm mới token nếu token cũ hợp lệ
func RefreshJWT(tokenStr string) (string, error) {
	// Xác thực token hiện tại
	claims, err := ValidateJWT(tokenStr)
	if err != nil {
		return "", err
	}

	// Tạo token mới với cùng thông tin
	return GenerateJWT(claims.Username, claims.Role)
}
