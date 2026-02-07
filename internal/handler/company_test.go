package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"XMGolangExercise/internal/handler"
	"XMGolangExercise/internal/model"
	"XMGolangExercise/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockService struct {
	mock.Mock
}

func (m *MockService) Create(ctx context.Context, company *model.Company) error {
	args := m.Called(ctx, company)
	return args.Error(0)
}

func (m *MockService) Get(ctx context.Context, id uuid.UUID) (*model.Company, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Company), args.Error(1)
}

func (m *MockService) Patch(ctx context.Context, id uuid.UUID, patch *model.CompanyPatch) (*model.Company, error) {
	args := m.Called(ctx, id, patch)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Company), args.Error(1)
}

func (m *MockService) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestCompanyHandler_Get(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testID := uuid.New()
	testCompany := &model.Company{
		ID:              testID,
		Name:            "Test Company",
		EmployeesAmount: 100,
		Registered:      true,
		Type:            model.Corporations,
	}

	mockService := new(MockService)
	mockService.On("Get", mock.Anything, testID).Return(testCompany, nil)

	log, _ := logger.NewZapLogger("test")
	h := handler.NewCompanyHandler(mockService, log)

	router := gin.New()
	router.GET("/companies/:id", h.Get)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/companies/"+testID.String(), nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response model.Company
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, testCompany.ID, response.ID)
	assert.Equal(t, testCompany.Name, response.Name)

	mockService.AssertExpectations(t)
}

func TestCompanyHandler_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testID := uuid.New()
	testCompany := &model.Company{
		ID:              testID,
		Name:            "New Company",
		EmployeesAmount: 50,
		Registered:      false,
		Type:            model.NonProfit,
	}

	mockService := new(MockService)
	mockService.On("Create", mock.Anything, mock.AnythingOfType("*model.Company")).Return(nil)

	log, _ := logger.NewZapLogger("test")
	h := handler.NewCompanyHandler(mockService, log)

	router := gin.New()
	router.POST("/companies", h.Create)

	body, _ := json.Marshal(testCompany)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/companies", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockService.AssertExpectations(t)
}
