package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"cbt-be/internal/auth"
	"cbt-be/internal/domain"
)

type MySQLStore struct {
	db *sql.DB
}

func NewMySQLStore(db *sql.DB) *MySQLStore {
	return &MySQLStore{db: db}
}

func (s *MySQLStore) Authenticate(identifier, password string) (domain.AuthUser, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var user domain.User
	var role string
	err := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.username, u.name, u.email, r.code, u.password_hash, u.is_active, u.created_at
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE u.username = ? OR u.email = ?
		LIMIT 1
	`, identifier, identifier).Scan(
		&user.ID,
		&user.Username,
		&user.Name,
		&user.Email,
		&role,
		&user.PasswordHash,
		&user.IsActive,
		&user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.AuthUser{}, ErrUserNotFound
	}
	if err != nil {
		return domain.AuthUser{}, err
	}
	user.Role = domain.Role(role)
	if !user.IsActive {
		return domain.AuthUser{}, ErrInactiveUser
	}
	if !auth.VerifyPassword(password, user.PasswordHash) {
		return domain.AuthUser{}, ErrInvalidCredentials
	}
	return user.AuthUser(), nil
}

func (s *MySQLStore) Users() []domain.AuthUser {
	rows, err := s.db.Query(`
		SELECT u.id, u.username, u.name, u.email, r.code
		FROM users u
		JOIN roles r ON r.id = u.role_id
		ORDER BY u.name
	`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var users []domain.AuthUser
	for rows.Next() {
		var user domain.AuthUser
		var role string
		if err := rows.Scan(&user.ID, &user.Username, &user.Name, &user.Email, &role); err != nil {
			return nil
		}
		user.Role = domain.Role(role)
		users = append(users, user)
	}
	return users
}

func (s *MySQLStore) Subjects() []domain.Subject {
	rows, err := s.db.Query(`SELECT id, code, name FROM subjects ORDER BY name`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var subjects []domain.Subject
	for rows.Next() {
		var subject domain.Subject
		if err := rows.Scan(&subject.ID, &subject.Code, &subject.Name); err != nil {
			return nil
		}
		subjects = append(subjects, subject)
	}
	return subjects
}

func (s *MySQLStore) CreateSubject(subject domain.Subject) (domain.Subject, error) {
	if subject.Code == "" || subject.Name == "" {
		return domain.Subject{}, ErrInvalidReference
	}
	result, err := s.db.Exec(`INSERT INTO subjects (code, name) VALUES (?, ?)`, subject.Code, subject.Name)
	if isDuplicate(err) {
		return domain.Subject{}, ErrDuplicate
	}
	if err != nil {
		return domain.Subject{}, err
	}
	subject.ID, _ = result.LastInsertId()
	return subject, nil
}

func (s *MySQLStore) UpdateSubject(id int64, subject domain.Subject) (domain.Subject, error) {
	result, err := s.db.Exec(`UPDATE subjects SET code = ?, name = ? WHERE id = ?`, subject.Code, subject.Name, id)
	if isDuplicate(err) {
		return domain.Subject{}, ErrDuplicate
	}
	if err != nil {
		return domain.Subject{}, err
	}
	return subjectWithRowsAffected(id, subject, result)
}

func (s *MySQLStore) DeleteSubject(id int64) error {
	result, err := s.db.Exec(`DELETE FROM subjects WHERE id = ?`, id)
	return deleteResult(result, err)
}

func (s *MySQLStore) Teachers() []domain.Teacher {
	rows, err := s.db.Query(`
		SELECT t.id, u.name, u.email, u.created_at
		FROM teachers t
		JOIN users u ON u.id = t.user_id
		ORDER BY u.name
	`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var teachers []domain.Teacher
	for rows.Next() {
		var teacher domain.Teacher
		if err := rows.Scan(&teacher.ID, &teacher.Name, &teacher.Email, &teacher.CreatedAt); err != nil {
			return nil
		}
		teacher.SubjectIDs = s.teacherSubjectIDs(teacher.ID)
		teachers = append(teachers, teacher)
	}
	return teachers
}

func (s *MySQLStore) CreateTeacher(teacher domain.Teacher) (domain.Teacher, error) {
	if teacher.Name == "" || teacher.Email == "" || !s.subjectsExist(teacher.SubjectIDs) {
		return domain.Teacher{}, ErrInvalidReference
	}
	tx, err := s.db.Begin()
	if err != nil {
		return domain.Teacher{}, err
	}
	defer tx.Rollback()

	userID, err := s.createUser(tx, teacher.Name, teacher.Email, domain.RoleGuru)
	if err != nil {
		return domain.Teacher{}, err
	}
	result, err := tx.Exec(`INSERT INTO teachers (user_id) VALUES (?)`, userID)
	if err != nil {
		return domain.Teacher{}, err
	}
	teacher.ID, _ = result.LastInsertId()
	if err := replaceTeacherSubjectsTx(tx, teacher.ID, teacher.SubjectIDs); err != nil {
		return domain.Teacher{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Teacher{}, err
	}
	teacher.CreatedAt = time.Now()
	return teacher, nil
}

func (s *MySQLStore) UpdateTeacher(id int64, teacher domain.Teacher) (domain.Teacher, error) {
	if teacher.Name == "" || teacher.Email == "" || !s.subjectsExist(teacher.SubjectIDs) {
		return domain.Teacher{}, ErrInvalidReference
	}
	tx, err := s.db.Begin()
	if err != nil {
		return domain.Teacher{}, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
		UPDATE users u
		JOIN teachers t ON t.user_id = u.id
		SET u.name = ?, u.email = ?
		WHERE t.id = ?
	`, teacher.Name, teacher.Email, id)
	if isDuplicate(err) {
		return domain.Teacher{}, ErrDuplicate
	}
	if err != nil {
		return domain.Teacher{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return domain.Teacher{}, ErrNotFound
	}
	if err := replaceTeacherSubjectsTx(tx, id, teacher.SubjectIDs); err != nil {
		return domain.Teacher{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Teacher{}, err
	}
	teacher.ID = id
	return teacher, nil
}

func (s *MySQLStore) SetTeacherSubjects(id int64, subjectIDs []int64) (domain.Teacher, error) {
	if !s.teacherExists(id) {
		return domain.Teacher{}, ErrNotFound
	}
	if !s.subjectsExist(subjectIDs) {
		return domain.Teacher{}, ErrInvalidReference
	}
	tx, err := s.db.Begin()
	if err != nil {
		return domain.Teacher{}, err
	}
	defer tx.Rollback()
	if err := replaceTeacherSubjectsTx(tx, id, subjectIDs); err != nil {
		return domain.Teacher{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Teacher{}, err
	}
	for _, teacher := range s.Teachers() {
		if teacher.ID == id {
			return teacher, nil
		}
	}
	return domain.Teacher{}, ErrNotFound
}

func (s *MySQLStore) DeleteTeacher(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var userID int64
	if err := tx.QueryRow(`SELECT user_id FROM teachers WHERE id = ?`, id).Scan(&userID); errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM teacher_subjects WHERE teacher_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM teachers WHERE id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM users WHERE id = ?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) Classes() []domain.ClassRoom {
	rows, err := s.db.Query(`SELECT id, name, level FROM classes ORDER BY level, name`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var classes []domain.ClassRoom
	for rows.Next() {
		var classRoom domain.ClassRoom
		if err := rows.Scan(&classRoom.ID, &classRoom.Name, &classRoom.Level); err != nil {
			return nil
		}
		classes = append(classes, classRoom)
	}
	return classes
}

func (s *MySQLStore) CreateClass(classRoom domain.ClassRoom) (domain.ClassRoom, error) {
	if classRoom.Name == "" || classRoom.Level == "" {
		return domain.ClassRoom{}, ErrInvalidReference
	}
	result, err := s.db.Exec(`INSERT INTO classes (school_id, name, level) VALUES (1, ?, ?)`, classRoom.Name, classRoom.Level)
	if err != nil {
		return domain.ClassRoom{}, err
	}
	classRoom.ID, _ = result.LastInsertId()
	return classRoom, nil
}

func (s *MySQLStore) UpdateClass(id int64, classRoom domain.ClassRoom) (domain.ClassRoom, error) {
	result, err := s.db.Exec(`UPDATE classes SET name = ?, level = ? WHERE id = ?`, classRoom.Name, classRoom.Level, id)
	if err != nil {
		return domain.ClassRoom{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return domain.ClassRoom{}, ErrNotFound
	}
	classRoom.ID = id
	return classRoom, nil
}

func (s *MySQLStore) DeleteClass(id int64) error {
	result, err := s.db.Exec(`DELETE FROM classes WHERE id = ?`, id)
	return deleteResult(result, err)
}

func (s *MySQLStore) Students() []domain.Student {
	rows, err := s.db.Query(`
		SELECT st.id, u.name, st.nis, st.class_id
		FROM students st
		JOIN users u ON u.id = st.user_id
		ORDER BY u.name
	`)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var students []domain.Student
	for rows.Next() {
		var student domain.Student
		if err := rows.Scan(&student.ID, &student.Name, &student.NIS, &student.ClassID); err != nil {
			return nil
		}
		students = append(students, student)
	}
	return students
}

func (s *MySQLStore) CreateStudent(student domain.Student) (domain.Student, error) {
	if student.Name == "" || student.NIS == "" || !s.classExists(student.ClassID) {
		return domain.Student{}, ErrInvalidReference
	}
	tx, err := s.db.Begin()
	if err != nil {
		return domain.Student{}, err
	}
	defer tx.Rollback()

	userID, err := s.createUser(tx, student.Name, student.NIS+"@student.local", domain.RoleSiswa)
	if err != nil {
		return domain.Student{}, err
	}
	result, err := tx.Exec(`INSERT INTO students (user_id, class_id, nis) VALUES (?, ?, ?)`, userID, student.ClassID, student.NIS)
	if isDuplicate(err) {
		return domain.Student{}, ErrDuplicate
	}
	if err != nil {
		return domain.Student{}, err
	}
	student.ID, _ = result.LastInsertId()
	return student, tx.Commit()
}

func (s *MySQLStore) UpdateStudent(id int64, student domain.Student) (domain.Student, error) {
	if student.Name == "" || student.NIS == "" || !s.classExists(student.ClassID) {
		return domain.Student{}, ErrInvalidReference
	}
	tx, err := s.db.Begin()
	if err != nil {
		return domain.Student{}, err
	}
	defer tx.Rollback()

	result, err := tx.Exec(`
		UPDATE users u
		JOIN students st ON st.user_id = u.id
		SET u.name = ?, u.email = ?
		WHERE st.id = ?
	`, student.Name, student.NIS+"@student.local", id)
	if isDuplicate(err) {
		return domain.Student{}, ErrDuplicate
	}
	if err != nil {
		return domain.Student{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return domain.Student{}, ErrNotFound
	}
	if _, err := tx.Exec(`UPDATE students SET nis = ?, class_id = ? WHERE id = ?`, student.NIS, student.ClassID, id); err != nil {
		return domain.Student{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Student{}, err
	}
	student.ID = id
	return student, nil
}

func (s *MySQLStore) DeleteStudent(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var userID int64
	if err := tx.QueryRow(`SELECT user_id FROM students WHERE id = ?`, id).Scan(&userID); errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM students WHERE id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM users WHERE id = ?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *MySQLStore) teacherSubjectIDs(teacherID int64) []int64 {
	rows, err := s.db.Query(`SELECT subject_id FROM teacher_subjects WHERE teacher_id = ? ORDER BY subject_id`, teacherID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil
		}
		ids = append(ids, id)
	}
	return ids
}

func (s *MySQLStore) createUser(tx *sql.Tx, name, email string, role domain.Role) (int64, error) {
	username := uniqueUsername(email)
	passwordHash := auth.HashPassword("password123", username+"-seed")
	result, err := tx.Exec(`
		INSERT INTO users (school_id, role_id, username, name, email, password_hash, is_active)
		SELECT 1, id, ?, ?, ?, ?, TRUE FROM roles WHERE code = ?
	`, username, name, email, passwordHash, string(role))
	if isDuplicate(err) {
		return 0, ErrDuplicate
	}
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func replaceTeacherSubjectsTx(tx *sql.Tx, teacherID int64, subjectIDs []int64) error {
	if _, err := tx.Exec(`DELETE FROM teacher_subjects WHERE teacher_id = ?`, teacherID); err != nil {
		return err
	}
	for _, subjectID := range dedupeIDs(subjectIDs) {
		if _, err := tx.Exec(`INSERT INTO teacher_subjects (teacher_id, subject_id) VALUES (?, ?)`, teacherID, subjectID); err != nil {
			return err
		}
	}
	return nil
}

func (s *MySQLStore) subjectsExist(ids []int64) bool {
	for _, id := range dedupeIDs(ids) {
		var exists bool
		if err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM subjects WHERE id = ?)`, id).Scan(&exists); err != nil || !exists {
			return false
		}
	}
	return true
}

func (s *MySQLStore) teacherExists(id int64) bool {
	var exists bool
	return s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM teachers WHERE id = ?)`, id).Scan(&exists) == nil && exists
}

func (s *MySQLStore) classExists(id int64) bool {
	var exists bool
	return s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM classes WHERE id = ?)`, id).Scan(&exists) == nil && exists
}

func subjectWithRowsAffected(id int64, subject domain.Subject, result sql.Result) (domain.Subject, error) {
	if affected, _ := result.RowsAffected(); affected == 0 {
		return domain.Subject{}, ErrNotFound
	}
	subject.ID = id
	return subject, nil
}

func deleteResult(result sql.Result, err error) error {
	if isForeignKeyError(err) {
		return ErrInvalidReference
	}
	if err != nil {
		return err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return ErrNotFound
	}
	return nil
}

func isDuplicate(err error) bool {
	return err != nil && stringsContains(err.Error(), "Duplicate entry")
}

func isForeignKeyError(err error) bool {
	return err != nil && stringsContains(err.Error(), "foreign key constraint")
}

func uniqueUsername(email string) string {
	username, _, ok := stringsCut(email, "@")
	if !ok || username == "" {
		return email
	}
	return username
}

func stringsContains(value, needle string) bool {
	return len(needle) == 0 || (len(value) >= len(needle) && contains(value, needle))
}

func stringsCut(value, sep string) (string, string, bool) {
	for i := 0; i+len(sep) <= len(value); i++ {
		if value[i:i+len(sep)] == sep {
			return value[:i], value[i+len(sep):], true
		}
	}
	return value, "", false
}

func contains(value, needle string) bool {
	for i := 0; i+len(needle) <= len(value); i++ {
		if value[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
