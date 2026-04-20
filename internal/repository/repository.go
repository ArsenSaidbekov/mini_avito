package repository

// testRepository — конкретная реализация TestRepository.
// Сейчас просто возвращает строку; в ЛР2+ здесь появится подключение к БД.
type testRepository struct{}

// NewTestRepository — конструктор. Возвращает интерфейс, скрывая реализацию.
func NewTestRepository() TestRepository {
	return &testRepository{}
}

func (r *testRepository) GetTestData() (string, error) {
	return "Hello!", nil
}
