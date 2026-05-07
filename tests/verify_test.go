package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dmlkv/auth-serv/internal/handler"
	"github.com/dmlkv/auth-serv/internal/mocks"
	"github.com/dmlkv/auth-serv/internal/service"
	"github.com/stretchr/testify/assert"
)

func TestVerifyHandler_Success(t *testing.T) {
	mockSvc := mocks.NewUserService(t)
	mockSvc.On("RefreshToken", "valid.token").Return("new.jwt.token", nil)

	req := httptest.NewRequest(http.MethodPost, "/verify", nil)
	req.Header.Set("Authorization", "Bearer valid.token")
	rec := httptest.NewRecorder()

	handler.NewVerifyHandler(mockSvc).Handle(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "Bearer new.jwt.token", rec.Header().Get("Authorization"))
}

func TestVerifyHandler_InvalidToken(t *testing.T) {
	mockSvc := mocks.NewUserService(t)
	mockSvc.On("RefreshToken", "expired.token").Return("", service.ErrInvalidToken)

	req := httptest.NewRequest(http.MethodPost, "/verify", nil)
	req.Header.Set("Authorization", "Bearer expired.token")
	rec := httptest.NewRecorder()

	handler.NewVerifyHandler(mockSvc).Handle(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestVerifyHandler_NoHeader(t *testing.T) {
	mockSvc := mocks.NewUserService(t)

	req := httptest.NewRequest(http.MethodPost, "/verify", nil)
	rec := httptest.NewRecorder()

	handler.NewVerifyHandler(mockSvc).Handle(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}