package domain

import "time"

type ScoreReportRow struct {
	ExamID          int64     `json:"exam_id"`
	ExamTitle       string    `json:"exam_title"`
	SubjectName     string    `json:"subject_name"`
	ClassName       string    `json:"class_name"`
	TeacherName     string    `json:"teacher_name"`
	StartsAt        time.Time `json:"starts_at"`
	EndsAt          time.Time `json:"ends_at"`
	PassingScore    int       `json:"passing_score"`
	SessionID       int64     `json:"session_id"`
	StudentID       int64     `json:"student_id"`
	StudentName     string    `json:"student_name"`
	StudentNIS      string    `json:"student_nis"`
	ObjectiveScore  float64   `json:"objective_score"`
	EssayScore      float64   `json:"essay_score"`
	FinalScore      float64   `json:"final_score"`
	IsFinal         bool      `json:"is_final"`
	Passed          bool      `json:"passed"`
	ViolationCount  int       `json:"violation_count"`
	WarningCount    int       `json:"warning_count"`
	DurationSeconds int64     `json:"duration_seconds"`
}

type ScoreReportViolation struct {
	ExamTitle   string    `json:"exam_title"`
	StudentName string    `json:"student_name"`
	StudentNIS  string    `json:"student_nis"`
	Type        string    `json:"type"`
	Message     string    `json:"message"`
	CreatedAt   time.Time `json:"created_at"`
}

type ScoreReportAnswer struct {
	ExamTitle   string `json:"exam_title"`
	StudentName string `json:"student_name"`
	StudentNIS  string `json:"student_nis"`
	Question    string `json:"question"`
	Type        string `json:"type"`
	Answer      string `json:"answer"`
	IsDoubtful  bool   `json:"is_doubtful"`
}

type ScoreReport struct {
	SchoolName  string                 `json:"school_name"`
	Title       string                 `json:"title"`
	Rows        []ScoreReportRow       `json:"rows"`
	Violations  []ScoreReportViolation `json:"violations"`
	Answers     []ScoreReportAnswer    `json:"answers"`
	GeneratedAt time.Time              `json:"generated_at"`
}

type ExportHistory struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	ReportType    string    `json:"report_type"`
	ReferenceType string    `json:"reference_type"`
	ReferenceID   int64     `json:"reference_id"`
	Format        string    `json:"format"`
	FileName      string    `json:"file_name"`
	RowCount      int       `json:"row_count"`
	CreatedAt     time.Time `json:"created_at"`
}
