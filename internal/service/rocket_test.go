package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/saleh-ghazimoradi/gRPC/internal/domain"
	"github.com/saleh-ghazimoradi/gRPC/internal/dto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/v2/bson"
	"testing"
)

type MockRocketRepository struct {
	mock.Mock
}

func (m *MockRocketRepository) GetRocketById(ctx context.Context, id string) (*domain.Rocket, error) {
	args := m.Called(ctx, id)
	rocket := args.Get(0)
	if rocket == nil {
		return nil, args.Error(1)
	}
	return rocket.(*domain.Rocket), args.Error(1)
}

func (m *MockRocketRepository) CreateRocket(ctx context.Context, rocket *domain.Rocket) (*domain.Rocket, error) {
	args := m.Called(ctx, rocket)
	rocketResult := args.Get(0)
	if rocketResult == nil {
		return nil, args.Error(1)
	}
	return rocketResult.(*domain.Rocket), args.Error(1)
}

func (m *MockRocketRepository) DeleteRocket(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestRocketService_GetRocketById(t *testing.T) {
	mockRepo := &MockRocketRepository{}
	service := NewRocketService(mockRepo)
	ctx := context.Background()
	rocketID := "507f1f77bcf86cd799439011"
	oid, _ := bson.ObjectIDFromHex(rocketID)

	expectedRocket := &domain.Rocket{
		ID:      oid,
		Name:    "Falcon 9",
		Type:    "Reusable",
		Flights: 10,
	}

	t.Run("successful get rocket by ID", func(t *testing.T) {
		mockRepo.On("GetRocketById", ctx, rocketID).Return(expectedRocket, nil).Once()

		result, err := service.GetRocketById(ctx, rocketID)

		assert.NoError(t, err)
		assert.Equal(t, expectedRocket, result)
		mockRepo.AssertExpectations(t)
	})

	t.Run("rocket not found", func(t *testing.T) {
		mockRepo.On("GetRocketById", ctx, rocketID).Return(nil, nil).Once()

		result, err := service.GetRocketById(ctx, rocketID)

		assert.NoError(t, err)
		assert.Nil(t, result)
		mockRepo.AssertExpectations(t)
	})

	t.Run("repository error", func(t *testing.T) {
		expectedErr := fmt.Errorf("get rocket by id: %w", errors.New("database error"))
		mockRepo.On("GetRocketById", ctx, rocketID).Return(nil, expectedErr).Once()

		result, err := service.GetRocketById(ctx, rocketID)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, expectedErr, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestRocketService_CreateRocket(t *testing.T) {
	mockRepo := &MockRocketRepository{}
	service := NewRocketService(mockRepo)
	ctx := context.Background()

	input := &dto.Rocket{
		Name:    "Starship",
		Type:    "Heavy",
		Flights: 5,
	}

	expectedRocket := &domain.Rocket{
		ID:      bson.NewObjectID(), // Mocked ID
		Name:    input.Name,
		Type:    input.Type,
		Flights: input.Flights,
	}

	t.Run("successful create rocket", func(t *testing.T) {
		mockRepo.On("CreateRocket", ctx, mock.MatchedBy(func(rocket *domain.Rocket) bool {
			assert.Equal(t, input.Name, rocket.Name)
			assert.Equal(t, input.Type, rocket.Type)
			assert.Equal(t, input.Flights, rocket.Flights)
			assert.NotEmpty(t, rocket.ID)
			return true
		})).Return(expectedRocket, nil).Once()

		result, err := service.CreateRocket(ctx, input)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, expectedRocket.Name, result.Name)
		assert.Equal(t, expectedRocket.Type, result.Type)
		assert.Equal(t, expectedRocket.Flights, result.Flights)
		assert.NotEmpty(t, result.ID)
		mockRepo.AssertExpectations(t)
	})

	t.Run("repository error on create", func(t *testing.T) {
		innerErr := errors.New("database error")
		expectedErr := fmt.Errorf("create rocket: %w", innerErr)
		mockRepo.On("CreateRocket", ctx, mock.MatchedBy(func(rocket *domain.Rocket) bool {
			assert.Equal(t, input.Name, rocket.Name)
			assert.Equal(t, input.Type, rocket.Type)
			assert.Equal(t, input.Flights, rocket.Flights)
			assert.NotEmpty(t, rocket.ID)
			return true
		})).Return(nil, expectedErr).Once()

		result, err := service.CreateRocket(ctx, input)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "errors creating a rocket")
		assert.ErrorIs(t, err, innerErr)
		mockRepo.AssertExpectations(t)
	})
}

func TestRocketService_DeleteRocket(t *testing.T) {
	mockRepo := &MockRocketRepository{}
	service := NewRocketService(mockRepo)
	ctx := context.Background()
	rocketID := "507f1f77bcf86cd799439011"

	t.Run("successful delete rocket", func(t *testing.T) {
		mockRepo.On("DeleteRocket", ctx, rocketID).Return(nil).Once()

		err := service.DeleteRocket(ctx, rocketID)

		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("repository error on delete", func(t *testing.T) {
		innerErr := errors.New("database error")
		expectedErr := fmt.Errorf("delete rocket: %w", innerErr)
		mockRepo.On("DeleteRocket", ctx, rocketID).Return(expectedErr).Once()

		err := service.DeleteRocket(ctx, rocketID)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "delete rocket")
		assert.ErrorIs(t, err, innerErr)
		mockRepo.AssertExpectations(t)
	})
}
