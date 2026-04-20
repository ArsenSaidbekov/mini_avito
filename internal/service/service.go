package service

import "mini_avito/internal/repository"

// testService — реализация TestService.
// Зависит от репозитория через интерфейс, а не через конкретный тип.
type testService struct {
	repo repository.TestRepository
}

// NewTestService — конструктор. Принимает интерфейс репозитория (dependency injection).
func NewTestService(repo repository.TestRepository) TestService {
	return &testService{repo: repo}
}

func (s *testService) GetTest() (string, error) {
	// Здесь в будущих ЛР будет бизнес-логика (валидация, преобразование данных и т.д.)
	return s.repo.GetTestData()
}
