package repository

import "context"

type TestRepository struct{}

func NewTestRepository() *TestRepository {
	return &TestRepository{}
}

func (r *TestRepository) GetTestData(ctx context.Context) (string, error) {
	return "Hello!", nil
}
