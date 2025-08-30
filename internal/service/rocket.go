package service

import (
	"context"
	"fmt"
	"github.com/saleh-ghazimoradi/gRPC/internal/domain"
	"github.com/saleh-ghazimoradi/gRPC/internal/dto"
	"github.com/saleh-ghazimoradi/gRPC/internal/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type RocketService interface {
	GetRocketById(ctx context.Context, id string) (*domain.Rocket, error)
	CreateRocket(ctx context.Context, input *dto.Rocket) (*domain.Rocket, error)
	DeleteRocket(ctx context.Context, id string) error
}

type rocketService struct {
	repository repository.RocketRepository
}

func (s *rocketService) GetRocketById(ctx context.Context, id string) (*domain.Rocket, error) {
	return s.repository.GetRocketById(ctx, id)
}

func (s *rocketService) CreateRocket(ctx context.Context, input *dto.Rocket) (*domain.Rocket, error) {
	rocket := &domain.Rocket{
		ID:      bson.NewObjectID(),
		Name:    input.Name,
		Type:    input.Type,
		Flights: input.Flights,
	}
	createdRocket, err := s.repository.CreateRocket(ctx, rocket)
	if err != nil {
		return nil, fmt.Errorf("errors creating a rocket: %w", err)
	}
	return createdRocket, nil
}

func (s *rocketService) DeleteRocket(ctx context.Context, id string) error {
	return s.repository.DeleteRocket(ctx, id)
}

func NewRocketService(repository repository.RocketRepository) RocketService {
	return &rocketService{
		repository: repository,
	}
}
