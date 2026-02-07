package storage
import "github.com/swastik2828/student-api/internal/types"

type Storage interface {
	CreateaStudent(name string, email string, age int) (int64, error)
	GetStudentById(id int64) (types.Student, error)
	GetStudents () ([]types.Student, error)
}