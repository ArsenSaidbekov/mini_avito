package service

import (
	"context"
	"fmt"
)

type DataBaseRepositoryInterface interface {
	PostDBTest(ctx context.Context, message string) error
	GetAllMessages(ctx context.Context) ([]string, error)
}

type DatabaseServiceInterface interface {
	PostDBTest(ctx context.Context, message string) error
	GetAllMessages(ctx context.Context) ([]string, error)
}

type dataBaseService struct {
	repo DataBaseRepositoryInterface
}

func NewDataBaseService(repo DataBaseRepositoryInterface) DatabaseServiceInterface {
	return &dataBaseService{repo: repo}
}

func (s *dataBaseService) PostDBTest(ctx context.Context, message string) error {
	if len(message) == 0 || len(message) > 1000 {
		return fmt.Errorf("Inapropriate length of message (1 <= message <= 1000)")
	}
	return s.repo.PostDBTest(ctx, message)
}

func (s *dataBaseService) GetAllMessages(ctx context.Context) ([]string, error) {
	return s.repo.GetAllMessages(ctx)
}