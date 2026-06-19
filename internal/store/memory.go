package store

import (
	"errors"
	"sync"
	"time"

	"cbt-be/internal/auth"
	"cbt-be/internal/domain"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInactiveUser       = errors.New("inactive user")
	ErrDuplicate          = errors.New("duplicate data")
	ErrNotFound           = errors.New("data not found")
	ErrInvalidReference   = errors.New("invalid reference")
	ErrForbidden          = errors.New("forbidden")
	ErrExamNotOpen        = errors.New("exam is not open")
	ErrInvalidExamToken   = errors.New("invalid exam token")
	ErrSessionClosed      = errors.New("exam session is closed")
	ErrExamHasNoQuestions = errors.New("exam has no questions")
)

type MemoryStore struct {
	mu                  sync.RWMutex
	users               []domain.User
	subjects            []domain.Subject
	teachers            []domain.Teacher
	classes             []domain.ClassRoom
	students            []domain.Student
	questions           []domain.Question
	exams               []domain.Exam
	sessions            []domain.MonitoringSession
	violations          []domain.Violation
	snapshots           []domain.ProctoringSnapshot
	exports             []domain.ExportHistory
	streams             map[int64]domain.ProctoringStream
	streamEvents        []domain.ProctoringStreamEvent
	studentExamSessions []domain.ExamSession
	studentExamAnswers  map[int64]map[int64]domain.StudentAnswer
}

func NewMemoryStore() *MemoryStore {
	now := time.Now()
	return &MemoryStore{
		users: []domain.User{
			{ID: 1, Username: "admin", Name: "Admin CBT", Email: "admin@example.test", Role: domain.RoleAdmin, PasswordHash: auth.HashPassword("admin123", "admin-seed"), IsActive: true, CreatedAt: now},
			{ID: 2, Username: "guru", Name: "Budi Santoso", Email: "budi@example.test", Role: domain.RoleGuru, PasswordHash: auth.HashPassword("guru123", "guru-seed"), IsActive: true, CreatedAt: now},
			{ID: 3, Username: "siswa", Name: "Andi Pratama", Email: "andi@example.test", Role: domain.RoleSiswa, PasswordHash: auth.HashPassword("siswa123", "siswa-seed"), IsActive: true, CreatedAt: now},
			{ID: 4, Username: "kepsek", Name: "Kepala Sekolah", Email: "kepsek@example.test", Role: domain.RoleKepsek, PasswordHash: auth.HashPassword("kepsek123", "kepsek-seed"), IsActive: true, CreatedAt: now},
		},
		subjects: []domain.Subject{
			{ID: 1, Code: "MTK", Name: "Matematika"},
			{ID: 2, Code: "BIN", Name: "Bahasa Indonesia"},
			{ID: 3, Code: "IPA", Name: "Ilmu Pengetahuan Alam"},
		},
		teachers: []domain.Teacher{
			{ID: 1, Name: "Budi Santoso", Email: "budi@example.test", SubjectIDs: []int64{1}, CreatedAt: now},
			{ID: 2, Name: "Sari Lestari", Email: "sari@example.test", SubjectIDs: []int64{2, 3}, CreatedAt: now},
		},
		classes: []domain.ClassRoom{
			{ID: 1, Name: "IX-A", Level: "9"},
			{ID: 2, Name: "IX-B", Level: "9"},
		},
		students: []domain.Student{
			{ID: 1, Name: "Andi Pratama", NIS: "2026001", ClassID: 1},
			{ID: 2, Name: "Dewi Anggraini", NIS: "2026002", ClassID: 1},
			{ID: 3, Name: "Raka Wijaya", NIS: "2026003", ClassID: 2},
		},
		questions: []domain.Question{
			{ID: 1, SubjectID: 1, Type: domain.QuestionMultipleChoice, Text: "Hasil dari 12 x 8 adalah ...", Options: []string{"86", "96", "108", "128"}, Answer: "96", CreatedBy: 1},
			{ID: 2, SubjectID: 2, Type: domain.QuestionEssay, Text: "Jelaskan unsur utama dalam teks eksposisi.", Answer: "", CreatedBy: 2},
		},
		exams: []domain.Exam{
			{
				ID: 1, Title: "Ujian Matematika Bab 1", SubjectID: 1, ClassID: 1,
				CreatorTeacherID: 1, ProctorIDs: []int64{1, 2}, DurationMinutes: 90,
				PassingScore: 75, MaxAttempts: 1, ViolationLimit: 3, Token: "MTK-IXA",
				StartsAt: now.Add(1 * time.Hour), EndsAt: now.Add(3 * time.Hour),
				Status: domain.ExamScheduled,
			},
		},
		sessions: []domain.MonitoringSession{
			{ID: 1, ExamID: 1, StudentID: 1, Status: domain.ParticipantWorking, AnsweredCount: 12, ViolationCount: 1, WarningCount: 1, LastSeenAt: timePointer(now)},
			{ID: 2, ExamID: 1, StudentID: 2, Status: domain.ParticipantOnline, AnsweredCount: 3, ViolationCount: 0, WarningCount: 0, LastSeenAt: timePointer(now.Add(-30 * time.Second))},
		},
		violations: []domain.Violation{
			{ID: 1, SessionID: 1, Type: "app_background", Message: "Aplikasi ujian keluar ke background", CreatedAt: now.Add(-10 * time.Minute)},
		},
		studentExamAnswers: make(map[int64]map[int64]domain.StudentAnswer),
		streams:            make(map[int64]domain.ProctoringStream),
	}
}

func (s *MemoryStore) Authenticate(identifier, password string) (domain.AuthUser, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, user := range s.users {
		if user.Username != identifier && user.Email != identifier {
			continue
		}
		if !user.IsActive {
			return domain.AuthUser{}, ErrInactiveUser
		}
		if !auth.VerifyPassword(password, user.PasswordHash) {
			return domain.AuthUser{}, ErrInvalidCredentials
		}
		return user.AuthUser(), nil
	}
	return domain.AuthUser{}, ErrUserNotFound
}

func (s *MemoryStore) Users() []domain.AuthUser {
	s.mu.RLock()
	defer s.mu.RUnlock()
	users := make([]domain.AuthUser, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user.AuthUser())
	}
	return users
}

func (s *MemoryStore) Subjects() []domain.Subject {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Subject(nil), s.subjects...)
}

func (s *MemoryStore) CreateSubject(subject domain.Subject) (domain.Subject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if subject.Code == "" || subject.Name == "" {
		return domain.Subject{}, ErrInvalidReference
	}
	for _, existing := range s.subjects {
		if existing.Code == subject.Code {
			return domain.Subject{}, ErrDuplicate
		}
	}
	subject.ID = nextSubjectID(s.subjects)
	s.subjects = append(s.subjects, subject)
	return subject, nil
}

func (s *MemoryStore) UpdateSubject(id int64, subject domain.Subject) (domain.Subject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.subjects {
		if existing.ID != id && existing.Code == subject.Code {
			return domain.Subject{}, ErrDuplicate
		}
	}
	for index := range s.subjects {
		if s.subjects[index].ID == id {
			s.subjects[index].Code = subject.Code
			s.subjects[index].Name = subject.Name
			return s.subjects[index], nil
		}
	}
	return domain.Subject{}, ErrNotFound
}

func (s *MemoryStore) DeleteSubject(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, question := range s.questions {
		if question.SubjectID == id {
			return ErrInvalidReference
		}
	}
	for _, exam := range s.exams {
		if exam.SubjectID == id {
			return ErrInvalidReference
		}
	}
	for index, subject := range s.subjects {
		if subject.ID == id {
			s.subjects = append(s.subjects[:index], s.subjects[index+1:]...)
			for teacherIndex := range s.teachers {
				s.teachers[teacherIndex].SubjectIDs = removeID(s.teachers[teacherIndex].SubjectIDs, id)
			}
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryStore) Teachers() []domain.Teacher {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Teacher(nil), s.teachers...)
}

func (s *MemoryStore) CreateTeacher(teacher domain.Teacher) (domain.Teacher, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if teacher.Name == "" || teacher.Email == "" {
		return domain.Teacher{}, ErrInvalidReference
	}
	for _, existing := range s.teachers {
		if existing.Email == teacher.Email {
			return domain.Teacher{}, ErrDuplicate
		}
	}
	if !s.subjectsExist(teacher.SubjectIDs) {
		return domain.Teacher{}, ErrInvalidReference
	}
	teacher.ID = nextTeacherID(s.teachers)
	teacher.CreatedAt = time.Now()
	s.teachers = append(s.teachers, teacher)
	return teacher, nil
}

func (s *MemoryStore) UpdateTeacher(id int64, teacher domain.Teacher) (domain.Teacher, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.teachers {
		if existing.ID != id && existing.Email == teacher.Email {
			return domain.Teacher{}, ErrDuplicate
		}
	}
	if !s.subjectsExist(teacher.SubjectIDs) {
		return domain.Teacher{}, ErrInvalidReference
	}
	for index := range s.teachers {
		if s.teachers[index].ID == id {
			s.teachers[index].Name = teacher.Name
			s.teachers[index].Email = teacher.Email
			s.teachers[index].SubjectIDs = dedupeIDs(teacher.SubjectIDs)
			return s.teachers[index], nil
		}
	}
	return domain.Teacher{}, ErrNotFound
}

func (s *MemoryStore) SetTeacherSubjects(id int64, subjectIDs []int64) (domain.Teacher, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.subjectsExist(subjectIDs) {
		return domain.Teacher{}, ErrInvalidReference
	}
	for index := range s.teachers {
		if s.teachers[index].ID == id {
			s.teachers[index].SubjectIDs = dedupeIDs(subjectIDs)
			return s.teachers[index], nil
		}
	}
	return domain.Teacher{}, ErrNotFound
}

func (s *MemoryStore) DeleteTeacher(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exam := range s.exams {
		if exam.CreatorTeacherID == id || containsID(exam.ProctorIDs, id) {
			return ErrInvalidReference
		}
	}
	for index, teacher := range s.teachers {
		if teacher.ID == id {
			s.teachers = append(s.teachers[:index], s.teachers[index+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryStore) Classes() []domain.ClassRoom {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.ClassRoom(nil), s.classes...)
}

func (s *MemoryStore) CreateClass(classRoom domain.ClassRoom) (domain.ClassRoom, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if classRoom.Name == "" || classRoom.Level == "" {
		return domain.ClassRoom{}, ErrInvalidReference
	}
	classRoom.ID = nextClassID(s.classes)
	s.classes = append(s.classes, classRoom)
	return classRoom, nil
}

func (s *MemoryStore) UpdateClass(id int64, classRoom domain.ClassRoom) (domain.ClassRoom, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for index := range s.classes {
		if s.classes[index].ID == id {
			s.classes[index].Name = classRoom.Name
			s.classes[index].Level = classRoom.Level
			return s.classes[index], nil
		}
	}
	return domain.ClassRoom{}, ErrNotFound
}

func (s *MemoryStore) DeleteClass(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, student := range s.students {
		if student.ClassID == id {
			return ErrInvalidReference
		}
	}
	for _, exam := range s.exams {
		if exam.ClassID == id {
			return ErrInvalidReference
		}
	}
	for index, classRoom := range s.classes {
		if classRoom.ID == id {
			s.classes = append(s.classes[:index], s.classes[index+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryStore) Students() []domain.Student {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Student(nil), s.students...)
}

func (s *MemoryStore) CreateStudent(student domain.Student) (domain.Student, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if student.Name == "" || student.NIS == "" || !s.classExists(student.ClassID) {
		return domain.Student{}, ErrInvalidReference
	}
	for _, existing := range s.students {
		if existing.NIS == student.NIS {
			return domain.Student{}, ErrDuplicate
		}
	}
	student.ID = nextStudentID(s.students)
	s.students = append(s.students, student)
	return student, nil
}

func (s *MemoryStore) UpdateStudent(id int64, student domain.Student) (domain.Student, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if student.Name == "" || student.NIS == "" || !s.classExists(student.ClassID) {
		return domain.Student{}, ErrInvalidReference
	}
	for _, existing := range s.students {
		if existing.ID != id && existing.NIS == student.NIS {
			return domain.Student{}, ErrDuplicate
		}
	}
	for index := range s.students {
		if s.students[index].ID == id {
			s.students[index].Name = student.Name
			s.students[index].NIS = student.NIS
			s.students[index].ClassID = student.ClassID
			return s.students[index], nil
		}
	}
	return domain.Student{}, ErrNotFound
}

func (s *MemoryStore) DeleteStudent(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, session := range s.sessions {
		if session.StudentID == id {
			return ErrInvalidReference
		}
	}
	for index, student := range s.students {
		if student.ID == id {
			s.students = append(s.students[:index], s.students[index+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryStore) Questions(userID int64, role domain.Role) ([]domain.Question, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if role == domain.RoleAdmin {
		return append([]domain.Question(nil), s.questions...), nil
	}
	teacher, ok := s.teacherForUser(userID)
	if role != domain.RoleGuru || !ok {
		return nil, ErrForbidden
	}
	questions := make([]domain.Question, 0)
	for _, question := range s.questions {
		if containsID(teacher.SubjectIDs, question.SubjectID) {
			questions = append(questions, question)
		}
	}
	return questions, nil
}

func (s *MemoryStore) CreateQuestion(userID int64, role domain.Role, question domain.Question) (domain.Question, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	teacherID, err := s.authorizeQuestionSubject(userID, role, question.SubjectID)
	if err != nil {
		return domain.Question{}, err
	}
	if role == domain.RoleGuru {
		question.CreatedBy = teacherID
	}
	if question.SubjectID <= 0 || question.Text == "" || question.Type == "" || question.CreatedBy <= 0 {
		return domain.Question{}, ErrInvalidReference
	}
	if !s.subjectsExist([]int64{question.SubjectID}) {
		return domain.Question{}, ErrInvalidReference
	}
	if question.Type == domain.QuestionMultipleChoice && (len(question.Options) == 0 && len(question.OptionDetails) == 0) {
		return domain.Question{}, ErrInvalidReference
	}
	question.ID = nextQuestionID(s.questions)
	s.questions = append(s.questions, question)
	return question, nil
}

func (s *MemoryStore) UpdateQuestion(userID int64, role domain.Role, id int64, question domain.Question) (domain.Question, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var existing domain.Question
	found := false
	for _, candidate := range s.questions {
		if candidate.ID == id {
			existing = candidate
			found = true
			break
		}
	}
	if !found {
		return domain.Question{}, ErrNotFound
	}
	if _, err := s.authorizeQuestionSubject(userID, role, existing.SubjectID); err != nil {
		return domain.Question{}, err
	}
	teacherID, err := s.authorizeQuestionSubject(userID, role, question.SubjectID)
	if err != nil {
		return domain.Question{}, err
	}
	if role == domain.RoleGuru {
		question.CreatedBy = existing.CreatedBy
		_ = teacherID
	}
	if question.SubjectID <= 0 || question.Text == "" || question.Type == "" || question.CreatedBy <= 0 {
		return domain.Question{}, ErrInvalidReference
	}
	if !s.subjectsExist([]int64{question.SubjectID}) {
		return domain.Question{}, ErrInvalidReference
	}
	for index := range s.questions {
		if s.questions[index].ID == id {
			question.ID = id
			s.questions[index] = question
			return question, nil
		}
	}
	return domain.Question{}, ErrNotFound
}

func (s *MemoryStore) DeleteQuestion(userID int64, role domain.Role, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, question := range s.questions {
		if question.ID == id {
			if _, err := s.authorizeQuestionSubject(userID, role, question.SubjectID); err != nil {
				return err
			}
			break
		}
	}
	for index, question := range s.questions {
		if question.ID == id {
			s.questions = append(s.questions[:index], s.questions[index+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryStore) ImportQuestions(userID int64, role domain.Role, questions []domain.Question) (domain.QuestionImportResult, error) {
	result := domain.QuestionImportResult{}
	for _, question := range questions {
		if _, err := s.CreateQuestion(userID, role, question); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, err.Error())
			continue
		}
		result.Imported++
	}
	return result, nil
}

func (s *MemoryStore) Exams() []domain.Exam {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Exam(nil), s.exams...)
}

func (s *MemoryStore) CreateExam(exam domain.Exam) (domain.Exam, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if exam.Title == "" || exam.SubjectID <= 0 || exam.ClassID <= 0 || exam.CreatorTeacherID <= 0 || exam.DurationMinutes <= 0 || exam.Token == "" || !exam.EndsAt.After(exam.StartsAt) {
		return domain.Exam{}, ErrInvalidReference
	}
	if !s.subjectsExist([]int64{exam.SubjectID}) || !s.classExists(exam.ClassID) {
		return domain.Exam{}, ErrInvalidReference
	}
	exam.ID = nextExamID(s.exams)
	if exam.ViolationLimit <= 0 {
		exam.ViolationLimit = 3
	}
	if exam.Status == "" {
		exam.Status = domain.ExamScheduled
	}
	s.exams = append(s.exams, exam)
	return exam, nil
}

func (s *MemoryStore) UpdateExam(id int64, exam domain.Exam) (domain.Exam, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for index := range s.exams {
		if s.exams[index].ID == id {
			exam.ID = id
			s.exams[index] = exam
			return exam, nil
		}
	}
	return domain.Exam{}, ErrNotFound
}

func (s *MemoryStore) DeleteExam(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for index, exam := range s.exams {
		if exam.ID == id {
			s.exams = append(s.exams[:index], s.exams[index+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryStore) MonitoringExams(userID int64) ([]domain.MonitoringExam, error) {
	return []domain.MonitoringExam{}, nil
}
func (s *MemoryStore) MonitoringSessions(userID, examID int64, now time.Time) ([]domain.MonitoringSession, error) {
	return []domain.MonitoringSession{}, nil
}
func (s *MemoryStore) SendMonitoringWarning(userID, sessionID int64, message string, now time.Time) error {
	return ErrInvalidReference
}
func (s *MemoryStore) UnlockMonitoringSession(userID, sessionID int64, now time.Time) error {
	return ErrInvalidReference
}
func (s *MemoryStore) ForceSubmitMonitoringSession(userID, sessionID int64, now time.Time) error {
	return ErrInvalidReference
}
func (s *MemoryStore) FlagMonitoringSession(userID, sessionID int64, flagged bool, now time.Time) error {
	return ErrInvalidReference
}
func (s *MemoryStore) MonitoringViolations(userID, sessionID int64) ([]domain.Violation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if userID != 2 {
		return nil, ErrForbidden
	}
	var result []domain.Violation
	for index := len(s.violations) - 1; index >= 0; index-- {
		if s.violations[index].SessionID == sessionID {
			result = append(result, s.violations[index])
		}
	}
	return result, nil
}

func (s *MemoryStore) teacherForUser(userID int64) (domain.Teacher, bool) {
	var email string
	for _, user := range s.users {
		if user.ID == userID {
			email = user.Email
			break
		}
	}
	for _, teacher := range s.teachers {
		if teacher.Email == email {
			return teacher, true
		}
	}
	return domain.Teacher{}, false
}

func (s *MemoryStore) authorizeQuestionSubject(userID int64, role domain.Role, subjectID int64) (int64, error) {
	if role == domain.RoleAdmin {
		return 0, nil
	}
	if role != domain.RoleGuru {
		return 0, ErrForbidden
	}
	teacher, ok := s.teacherForUser(userID)
	if !ok || !containsID(teacher.SubjectIDs, subjectID) {
		return 0, ErrForbidden
	}
	return teacher.ID, nil
}

func (s *MemoryStore) subjectsExist(ids []int64) bool {
	for _, id := range dedupeIDs(ids) {
		found := false
		for _, subject := range s.subjects {
			if subject.ID == id {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func (s *MemoryStore) classExists(id int64) bool {
	for _, classRoom := range s.classes {
		if classRoom.ID == id {
			return true
		}
	}
	return false
}

func nextSubjectID(subjects []domain.Subject) int64 {
	var maxID int64
	for _, subject := range subjects {
		if subject.ID > maxID {
			maxID = subject.ID
		}
	}
	return maxID + 1
}

func nextTeacherID(teachers []domain.Teacher) int64 {
	var maxID int64
	for _, teacher := range teachers {
		if teacher.ID > maxID {
			maxID = teacher.ID
		}
	}
	return maxID + 1
}

func nextClassID(classes []domain.ClassRoom) int64 {
	var maxID int64
	for _, classRoom := range classes {
		if classRoom.ID > maxID {
			maxID = classRoom.ID
		}
	}
	return maxID + 1
}

func nextStudentID(students []domain.Student) int64 {
	var maxID int64
	for _, student := range students {
		if student.ID > maxID {
			maxID = student.ID
		}
	}
	return maxID + 1
}

func nextQuestionID(questions []domain.Question) int64 {
	var maxID int64
	for _, question := range questions {
		if question.ID > maxID {
			maxID = question.ID
		}
	}
	return maxID + 1
}

func nextExamID(exams []domain.Exam) int64 {
	var maxID int64
	for _, exam := range exams {
		if exam.ID > maxID {
			maxID = exam.ID
		}
	}
	return maxID + 1
}

func dedupeIDs(ids []int64) []int64 {
	seen := map[int64]struct{}{}
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

func removeID(ids []int64, id int64) []int64 {
	result := ids[:0]
	for _, value := range ids {
		if value != id {
			result = append(result, value)
		}
	}
	return result
}

func containsID(ids []int64, id int64) bool {
	for _, value := range ids {
		if value == id {
			return true
		}
	}
	return false
}

func timePointer(value time.Time) *time.Time { return &value }
