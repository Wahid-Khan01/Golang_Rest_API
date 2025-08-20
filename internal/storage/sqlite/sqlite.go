package sqlite

// This same file with commented explanation is present in explanation/sqlitego

import (
	"database/sql"
	"fmt"

	"github.com/Wahid-Khan01/Golang_Rest_API/internal/config"
	"github.com/Wahid-Khan01/Golang_Rest_API/internal/types"
	_ "modernc.org/sqlite"
)

type Sqlite struct {
	Db *sql.DB
}

func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {

	stmt, err := s.Db.Prepare("INSERT INTO students (name, email, age) VALUES (?, ?, ?)")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(name, email, age)
	if err != nil {
		return 0, err
	}

	lastid, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return lastid, nil
}

func (s *Sqlite) GetStudentByID(id int64) (types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT * FROM students WHERE id = ? LIMIT 1")
	if err != nil {
		return types.Student{}, err
	}
	defer stmt.Close()
	var student types.Student

	err = stmt.QueryRow(id).Scan(&student.Id, &student.Name, &student.Email, &student.Age)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("no students found with id: %s", fmt.Sprint(id))
		}
		return types.Student{}, fmt.Errorf("query error: %w", err)
	}
	return student, nil
}

func NewTable(cfg *config.Config) (*Sqlite, error) {
	db, err := sql.Open("sqlite", cfg.StoragePath)
	// yeh pehla parameter sqlite3 le raha hai or yeh ek driver hai or isko install karna padta hai hamey agar ham postgres use kar rahe hote toh postgres likhe sqlite3 k bajaye
	// or dusra parameter jo hai woh hai k hama kaha pe store karna chah rahe hai data ko toh hamne config me yaml ka already set kar chuke hai storage/storeage.db
	// Yeh dono chiz return karta hai ek db or ek error

	//driver installing := go get modernc.org/sqlite
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT,
	email TEXT,
	age INTEGER
	)`) //yeh dono chiz return karta hai ek sql query ka result or dusra error but ham result ko use nahi karengey isiliye colon hata diye hai or sirf equal sign rakhe hai and underscore ka use kar rahe hai
	if err != nil {
		return nil, err
	}

	return &Sqlite{
		Db: db,
	}, nil
	// Yeh function do chiz return karta hai na ek sqlite struct hai and dusra error hai or ha golang me ham multiple return kar sakte hai
}

func (s *Sqlite) GetStudentsList() ([]types.Student, error) {
	stmt, err := s.Db.Prepare("SELECT * FROM students")
	if err != nil {
		return nil, err
	}
	defer stmt.Close()
	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []types.Student

	for rows.Next() {
		var student types.Student
		err = rows.Scan(&student.Id, &student.Name, &student.Email, &student.Age)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}
	return students, nil

}

func (s *Sqlite) UpdateStudentsByID(id int64, name string, email string, age int) (types.Student, error) {
	stmt, err := s.Db.Prepare("UPDATE students SET name = ?, email = ?, age = ? WHERE id = ?")
	if err != nil {
		return types.Student{}, err
	}

	defer stmt.Close()

	res, err := stmt.Exec(name, email, age, id)
	if err != nil {
		return types.Student{}, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return types.Student{}, err
	}
	if rowsAffected == 0 {
		return types.Student{}, fmt.Errorf("no Student found with a given id")
	}

	var updated_student types.Student
	err = s.Db.QueryRow("SELECT * FROM students WHERE id = ?", id).Scan(&updated_student.Id, &updated_student.Name, &updated_student.Email, &updated_student.Age)
	if err != nil {
		return types.Student{}, err
	}

	return updated_student, nil

}


func (s *Sqlite) DeleteStudentsByID(id int64) string {
	stmt, err := s.Db.Prepare("DELETE FROM students WHERE id = ?")
	if err != nil {
		return fmt.Sprintf("No student with given id: %d", id)
	}

	defer stmt.Close()
	res, err := stmt.Exec(id)
	if err != nil {
		return fmt.Sprintf("Failed to execute delete query", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Sprintf("Failed to fetch rows affected", err)
	}
	if rowsAffected == 0 {
		return fmt.Sprintf("0 rows affected", err)
	}

	deletesuccessfull := fmt.Sprintf("deleted the student's data with id: %d", id)
	return deletesuccessfull
}

func (s *Sqlite) ClearAllStudents() (int64, error) {
	stmt, err := s.Db.Prepare("DELETE FROM students")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	res, err := stmt.Exec()
	if err != nil {
		return 0, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}
