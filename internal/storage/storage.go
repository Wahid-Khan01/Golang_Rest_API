package storage

import "github.com/Wahid-Khan01/Golang_Rest_API/internal/types"

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudentByID(id int64) (types.Student, error)
	GetStudentsList()([]types.Student, error)
	UpdateStudentsByID(id int64, name string, email string, age int) (types.Student, error)
	DeleteStudentsByID(id int64) string
	ClearAllStudents() (int64, error)
}
// This same file with commented explanation is present in explanation/storagego