package service

import (
	"context"
	"fmt"
)

type TestRepositoryInterface interface {
	GetTestData(ctx context.Context) (string, error)
}

type TestServiceInterface interface {
	GetTest(ctx context.Context) (string, error)
}

type TestService struct {
	repo TestRepositoryInterface
}

func NewTestService(repo TestRepositoryInterface) TestServiceInterface {
	return &TestService{repo: repo}
}

func (s *TestService) GetTest(ctx context.Context) (string, error) {
	message, err := s.repo.GetTestData(ctx)
	if err != nil {
		return "", fmt.Errorf("Error: %w", err)
	} 
	return message, nil
}
