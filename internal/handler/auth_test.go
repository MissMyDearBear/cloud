package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"service/internal/model"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert" // 需要运行: go get github.com/stretchr/testify
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// 设置测试环境：内存数据库和路由
func setupTestRouter() (*gin.Engine, *AuthHandler) {
	gin.SetMode(gin.TestMode)
	// 使用内存数据库，测试完即销毁，不污染本地文件
	db, _ := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	db.AutoMigrate(&model.User{})
	
	h := NewAuthHandler(db)
	r := gin.Default()
	return r, h
}

func TestRegisterAndLogin(t *testing.T) {
	r, h := setupTestRouter()
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)

	// 定义测试数据
	userPayload := map[string]string{
		"username": "testuser",
		"password": "password123",
	}
	body, _ := json.Marshal(userPayload)

	// --- 1. 测试注册 ---
	t.Run("Test Registration", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "注册成功")
	})

	// --- 2. 测试重复注册 (应该失败) ---
	t.Run("Test Duplicate Registration", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusConflict, w.Code)
	})

	// --- 3. 测试登录 ---
	t.Run("Test Login", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		// 解析响应，确保拿到了 token
		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)
		assert.NotNil(t, resp["token"])
	})
}