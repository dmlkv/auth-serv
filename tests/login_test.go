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

func TestLoginHandler_Success(t *testing.T) {
	mockSvc := mocks.NewUserService(t)

	mockSvc.On("ValidateCredentials", "admin", "secret").Return(true, nil)
	mockSvc.On("GenerateToken", "admin").Return("mocked.jwt.token", nil)

	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.SetBasicAuth("admin", "secret")
	rec := httptest.NewRecorder()

	handler.NewLoginHandler(mockSvc).Handle(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "Bearer mocked.jwt.token", rec.Header().Get("Authorization"))
}

func TestLoginHandler_InvalidCredentials(t *testing.T) {
	mockSvc := mocks.NewUserService(t)
	mockSvc.On("ValidateCredentials", "admin", "wrong").
		Return(false, service.ErrInvalidCredentials)

	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.SetBasicAuth("admin", "wrong")
	rec := httptest.NewRecorder()

	handler.NewLoginHandler(mockSvc).Handle(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestLoginHandler_NoAuthHeader(t *testing.T) {
	mockSvc := mocks.NewUserService(t)

	req := httptest.NewRequest(http.MethodPost, "/login", nil)

	rec := httptest.NewRecorder()

	handler.NewLoginHandler(mockSvc).Handle(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}