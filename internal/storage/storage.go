package storage

type Storage interface {
	CreateaStudent(name string, email string, age int) (int64, error)
}