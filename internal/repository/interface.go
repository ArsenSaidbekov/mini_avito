package repository

// TestRepository — интерфейс слоя данных.
type TestRepository interface {
	GetTestData() (string, error)
}
