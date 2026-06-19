package store

import (
	"time"

	"cbt-be/internal/domain"
)

type Repository interface {
	Authenticate(identifier, password string) (domain.AuthUser, error)
	Users() []domain.AuthUser

	Subjects() []domain.Subject
	CreateSubject(subject domain.Subject) (domain.Subject, error)
	UpdateSubject(id int64, subject domain.Subject) (domain.Subject, error)
	DeleteSubject(id int64) error

	Teachers() []domain.Teacher
	CreateTeacher(teacher domain.Teacher) (domain.Teacher, error)
	UpdateTeacher(id int64, teacher domain.Teacher) (domain.Teacher, error)
	SetTeacherSubjects(id int64, subjectIDs []int64) (domain.Teacher, error)
	DeleteTeacher(id int64) error

	Classes() []domain.ClassRoom
	CreateClass(classRoom domain.ClassRoom) (domain.ClassRoom, error)
	UpdateClass(id int64, classRoom domain.ClassRoom) (domain.ClassRoom, error)
	DeleteClass(id int64) error

	Students() []domain.Student
	CreateStudent(student domain.Student) (domain.Student, error)
	UpdateStudent(id int64, student domain.Student) (domain.Student, error)
	DeleteStudent(id int64) error

	Questions(userID int64, role domain.Role) ([]domain.Question, error)
	CreateQuestion(userID int64, role domain.Role, question domain.Question) (domain.Question, error)
	UpdateQuestion(userID int64, role domain.Role, id int64, question domain.Question) (domain.Question, error)
	DeleteQuestion(userID int64, role domain.Role, id int64) error
	ImportQuestions(userID int64, role domain.Role, questions []domain.Question) (domain.QuestionImportResult, error)

	Exams() []domain.Exam
	CreateExam(exam domain.Exam) (domain.Exam, error)
	UpdateExam(id int64, exam domain.Exam) (domain.Exam, error)
	DeleteExam(id int64) error

	StudentExams(userID int64, now time.Time) ([]domain.StudentExam, error)
	StartExam(userID, examID int64, token string, now time.Time) (domain.ExamSession, error)
	SessionQuestions(userID, sessionID int64, now time.Time) ([]domain.SessionQuestion, error)
	SessionStatus(userID, sessionID int64, now time.Time) (domain.ExamSession, error)
	SaveAnswer(userID, sessionID int64, answer domain.StudentAnswer, now time.Time) (domain.StudentAnswer, error)
	MarkAnswerDoubtful(userID, sessionID, questionID int64, doubtful bool, now time.Time) (domain.StudentAnswer, error)
	SubmitSession(userID, sessionID int64, now time.Time) (domain.ExamSession, error)
	CreateViolation(userID, sessionID int64, violation domain.Violation, now time.Time) (domain.Violation, error)
	CreateSnapshot(userID, sessionID int64, snapshot domain.ProctoringSnapshot, now time.Time) (domain.ProctoringSnapshot, error)

	EssayReviews(userID int64, role domain.Role, examID int64) ([]domain.EssayReview, domain.EssayReviewSummary, error)
	CreateEssayReview(userID int64, role domain.Role, input domain.EssayReviewInput, now time.Time) (domain.EssayReview, error)
	UpdateEssayReview(userID int64, role domain.Role, reviewID int64, input domain.EssayReviewInput, now time.Time) (domain.EssayReview, error)
	ExamScores(userID int64, role domain.Role, examID int64) ([]domain.ExamScore, error)
	ScoreReport(userID int64, role domain.Role, referenceType string, referenceID int64, now time.Time) (domain.ScoreReport, error)
	RecordExport(history domain.ExportHistory) error
	ExportHistory(userID int64, role domain.Role) ([]domain.ExportHistory, error)

	MonitoringExams(userID int64) ([]domain.MonitoringExam, error)
	MonitoringSessions(userID, examID int64, now time.Time) ([]domain.MonitoringSession, error)
	SendMonitoringWarning(userID, sessionID int64, message string, now time.Time) error
	UnlockMonitoringSession(userID, sessionID int64, now time.Time) error
	ForceSubmitMonitoringSession(userID, sessionID int64, now time.Time) error
	FlagMonitoringSession(userID, sessionID int64, flagged bool, now time.Time) error
	MonitoringViolations(userID, sessionID int64) ([]domain.Violation, error)
	MonitoringSnapshots(userID, sessionID int64) ([]domain.ProctoringSnapshot, error)
	StudentStreamAccess(userID, sessionID int64) (domain.StreamAccess, error)
	ProctorStreamAccess(userID, sessionID int64) (domain.StreamAccess, error)
	SetStreamStatus(access domain.StreamAccess, stream domain.ProctoringStream, event string, payload map[string]any, now time.Time) (domain.ProctoringStream, error)
	MonitoringStream(userID, sessionID int64) (domain.ProctoringStream, error)
	MonitoringExamStreams(userID, examID int64) ([]domain.ProctoringStream, error)
	MonitoringStreamEvents(userID, sessionID int64) ([]domain.ProctoringStreamEvent, error)
}
