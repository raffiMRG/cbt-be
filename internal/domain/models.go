package domain

import "time"

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleGuru   Role = "guru"
	RoleSiswa  Role = "siswa"
	RoleKepsek Role = "kepala_sekolah"
)

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Role         Role      `json:"role"`
	PasswordHash string    `json:"-"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
}

type AuthUser struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     Role   `json:"role"`
}

func (u User) AuthUser() AuthUser {
	return AuthUser{
		ID:       u.ID,
		Username: u.Username,
		Name:     u.Name,
		Email:    u.Email,
		Role:     u.Role,
	}
}

type Subject struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type Teacher struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	SubjectIDs []int64   `json:"subject_ids"`
	CreatedAt  time.Time `json:"created_at"`
}

type ClassRoom struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Level string `json:"level"`
}

type Student struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	NIS     string `json:"nis"`
	ClassID int64  `json:"class_id"`
}

type QuestionType string

const (
	QuestionMultipleChoice QuestionType = "multiple_choice"
	QuestionEssay          QuestionType = "essay"
)

type Question struct {
	ID            int64            `json:"id"`
	SubjectID     int64            `json:"subject_id"`
	Type          QuestionType     `json:"type"`
	Text          string           `json:"text"`
	Options       []string         `json:"options,omitempty"`
	OptionDetails []QuestionOption `json:"option_details,omitempty"`
	Answer        string           `json:"answer,omitempty"`
	CreatedBy     int64            `json:"created_by,omitempty"`
}

type QuestionOption struct {
	ID        int64  `json:"id,omitempty"`
	Label     string `json:"label"`
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
}

type QuestionImportResult struct {
	Imported int      `json:"imported"`
	Failed   int      `json:"failed"`
	Errors   []string `json:"errors"`
}

type ExamStatus string

const (
	ExamDraft     ExamStatus = "draft"
	ExamScheduled ExamStatus = "scheduled"
	ExamRunning   ExamStatus = "running"
	ExamFinished  ExamStatus = "finished"
)

type Exam struct {
	ID                 int64      `json:"id"`
	Title              string     `json:"title"`
	SubjectID          int64      `json:"subject_id"`
	ClassID            int64      `json:"class_id"`
	CreatorTeacherID   int64      `json:"creator_teacher_id"`
	ProctorIDs         []int64    `json:"proctor_ids"`
	ParticipantIDs     []int64    `json:"participant_ids,omitempty"`
	DurationMinutes    int        `json:"duration_minutes"`
	PassingScore       int        `json:"passing_score"`
	MaxAttempts        int        `json:"max_attempts"`
	ViolationLimit     int        `json:"violation_limit"`
	Token              string     `json:"token"`
	StartsAt           time.Time  `json:"starts_at"`
	EndsAt             time.Time  `json:"ends_at"`
	Status             ExamStatus `json:"status"`
	RandomizeQuestions bool       `json:"randomize_questions"`
	RandomizeOptions   bool       `json:"randomize_options"`
}

type StudentExam struct {
	ID              int64      `json:"id"`
	Title           string     `json:"title"`
	Subject         string     `json:"subject"`
	DurationMinutes int        `json:"duration_minutes"`
	StartsAt        time.Time  `json:"starts_at"`
	EndsAt          time.Time  `json:"ends_at"`
	Status          ExamStatus `json:"status"`
	SessionID       *int64     `json:"session_id,omitempty"`
	SessionStatus   string     `json:"session_status,omitempty"`
	CanStart        bool       `json:"can_start"`
	ServerTime      time.Time  `json:"server_time"`
}

type SessionQuestion struct {
	ID         int64            `json:"id"`
	Number     int              `json:"number"`
	Type       QuestionType     `json:"type"`
	Text       string           `json:"text"`
	Options    []QuestionOption `json:"options,omitempty"`
	Answer     string           `json:"answer,omitempty"`
	IsDoubtful bool             `json:"is_doubtful"`
	SavedAt    *time.Time       `json:"saved_at,omitempty"`
}

type ExamSession struct {
	ID               int64      `json:"id"`
	ExamID           int64      `json:"exam_id"`
	ExamTitle        string     `json:"exam_title"`
	StudentID        int64      `json:"student_id"`
	Status           string     `json:"status"`
	StartedAt        time.Time  `json:"started_at"`
	SubmittedAt      *time.Time `json:"submitted_at,omitempty"`
	ExpiresAt        time.Time  `json:"expires_at"`
	ServerTime       time.Time  `json:"server_time"`
	RemainingSeconds int64      `json:"remaining_seconds"`
	AnsweredCount    int        `json:"answered_count"`
	QuestionCount    int        `json:"question_count"`
}

type StudentAnswer struct {
	QuestionID int64  `json:"question_id"`
	Answer     string `json:"answer"`
	IsDoubtful bool   `json:"is_doubtful"`
}

type EssayReviewStatus string

const (
	EssayPending  EssayReviewStatus = "pending"
	EssayReviewed EssayReviewStatus = "reviewed"
)

type EssayReview struct {
	ID             int64             `json:"id"`
	ExamID         int64             `json:"exam_id"`
	SessionID      int64             `json:"session_id"`
	StudentID      int64             `json:"student_id"`
	StudentName    string            `json:"student_name"`
	StudentNIS     string            `json:"student_nis"`
	QuestionID     int64             `json:"question_id"`
	QuestionText   string            `json:"question_text"`
	AnswerID       int64             `json:"answer_id"`
	Answer         string            `json:"answer"`
	Score          float64           `json:"score"`
	MaxScore       float64           `json:"max_score"`
	Note           string            `json:"note"`
	Status         EssayReviewStatus `json:"status"`
	ReviewedBy     int64             `json:"reviewed_by,omitempty"`
	ReviewedAt     *time.Time        `json:"reviewed_at,omitempty"`
	ObjectiveScore float64           `json:"objective_score"`
	EssayScore     float64           `json:"essay_score"`
	FinalScore     float64           `json:"final_score"`
	ScoreFinal     bool              `json:"score_final"`
}

type EssayReviewInput struct {
	ExamID     int64   `json:"exam_id"`
	SessionID  int64   `json:"session_id"`
	QuestionID int64   `json:"question_id"`
	Score      float64 `json:"score"`
	MaxScore   float64 `json:"max_score"`
	Note       string  `json:"note"`
}

type EssayReviewSummary struct {
	ExamID   int64   `json:"exam_id"`
	Total    int     `json:"total"`
	Reviewed int     `json:"reviewed"`
	Pending  int     `json:"pending"`
	Progress float64 `json:"progress"`
}

type ExamScore struct {
	SessionID      int64   `json:"session_id"`
	ExamID         int64   `json:"exam_id"`
	StudentID      int64   `json:"student_id"`
	StudentName    string  `json:"student_name"`
	StudentNIS     string  `json:"student_nis"`
	ObjectiveScore float64 `json:"objective_score"`
	EssayScore     float64 `json:"essay_score"`
	FinalScore     float64 `json:"final_score"`
	IsFinal        bool    `json:"is_final"`
}

type ParticipantStatus string

const (
	ParticipantOnline  ParticipantStatus = "online"
	ParticipantOffline ParticipantStatus = "offline"
	ParticipantWorking ParticipantStatus = "sedang_mengerjakan"
	ParticipantLocked  ParticipantStatus = "terkunci"
	ParticipantDone    ParticipantStatus = "selesai"
)

type MonitoringExam struct {
	ID               int64     `json:"id"`
	Title            string    `json:"title"`
	Subject          string    `json:"subject"`
	ClassName        string    `json:"class_name"`
	StartsAt         time.Time `json:"starts_at"`
	EndsAt           time.Time `json:"ends_at"`
	ParticipantCount int       `json:"participant_count"`
	ActiveCount      int       `json:"active_count"`
	DoneCount        int       `json:"done_count"`
}

type MonitoringSession struct {
	ID             int64             `json:"id"`
	ExamID         int64             `json:"exam_id"`
	ExamTitle      string            `json:"exam_title"`
	StudentID      int64             `json:"student_id"`
	StudentName    string            `json:"student_name"`
	StudentNIS     string            `json:"student_nis"`
	Status         ParticipantStatus `json:"status"`
	AnsweredCount  int               `json:"answered_count"`
	QuestionCount  int               `json:"question_count"`
	Progress       float64           `json:"progress"`
	ViolationCount int               `json:"violation_count"`
	WarningCount   int               `json:"warning_count"`
	LastWarning    string            `json:"last_warning,omitempty"`
	IsFlagged      bool              `json:"is_flagged"`
	LastSeenAt     *time.Time        `json:"last_seen_at,omitempty"`
	StartedAt      *time.Time        `json:"started_at,omitempty"`
	SubmittedAt    *time.Time        `json:"submitted_at,omitempty"`
}

type Violation struct {
	ID        int64     `json:"id"`
	SessionID int64     `json:"session_id"`
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

type ProctoringSnapshot struct {
	ID           int64     `json:"id"`
	SessionID    int64     `json:"session_id"`
	OriginalName string    `json:"original_name"`
	ContentType  string    `json:"content_type"`
	SizeBytes    int64     `json:"size_bytes"`
	FilePath     string    `json:"-"`
	FileURL      string    `json:"file_url"`
	CreatedAt    time.Time `json:"created_at"`
}
