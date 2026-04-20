package service

// TestService — интерфейс бизнес-слоя.
// Handler знает только этот контракт.
type TestService interface {
	GetTest() (string, error)
}
