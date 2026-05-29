package services

import (
	"testing"
)

func TestAuthService_GenerateToken(t *testing.T) {
	service := NewAuthService("test-secret-key", 24)

	token, err := service.GenerateToken("user-123", "testuser", "admin")
	if err != nil {
		t.Fatalf("生成令牌失败: %v", err)
	}

	if token == "" {
		t.Fatal("生成的令牌为空")
	}
}

func TestAuthService_ValidateToken(t *testing.T) {
	service := NewAuthService("test-secret-key", 24)

	token, err := service.GenerateToken("user-123", "testuser", "admin")
	if err != nil {
		t.Fatalf("生成令牌失败: %v", err)
	}

	claims, err := service.ValidateToken(token)
	if err != nil {
		t.Fatalf("验证令牌失败: %v", err)
	}

	if claims.UserID != "user-123" {
		t.Errorf("期望 UserID 为 user-123, 实际为 %s", claims.UserID)
	}
	if claims.Username != "testuser" {
		t.Errorf("期望 Username 为 testuser, 实际为 %s", claims.Username)
	}
	if claims.Role != "admin" {
		t.Errorf("期望 Role 为 admin, 实际为 %s", claims.Role)
	}
}

func TestAuthService_RefreshToken(t *testing.T) {
	service := NewAuthService("test-secret-key", 24)

	token, err := service.GenerateToken("user-123", "testuser", "admin")
	if err != nil {
		t.Fatalf("生成令牌失败: %v", err)
	}

	newToken, err := service.RefreshToken(token)
	if err != nil {
		t.Fatalf("刷新令牌失败: %v", err)
	}

	if newToken == "" {
		t.Fatal("刷新后的令牌为空")
	}

	claims, err := service.ValidateToken(newToken)
	if err != nil {
		t.Fatalf("验证刷新后的令牌失败: %v", err)
	}

	if claims.UserID != "user-123" {
		t.Errorf("刷新后 UserID 不匹配")
	}
}

func TestAuthService_InvalidToken(t *testing.T) {
	service := NewAuthService("test-secret-key", 24)

	_, err := service.ValidateToken("invalid-token")
	if err == nil {
		t.Fatal("期望验证无效令牌失败, 但成功了")
	}
}

func TestAuthService_WrongSecretKey(t *testing.T) {
	service1 := NewAuthService("secret-1", 24)
	service2 := NewAuthService("secret-2", 24)

	token, err := service1.GenerateToken("user-123", "testuser", "admin")
	if err != nil {
		t.Fatalf("生成令牌失败: %v", err)
	}

	_, err = service2.ValidateToken(token)
	if err == nil {
		t.Fatal("期望用错误密钥验证令牌失败, 但成功了")
	}
}
