package store

import (
	"strings"
	"time"

	"cbt-be/internal/domain"
)

func (s *MemoryStore) StudentExams(userID int64, now time.Time) ([]domain.StudentExam, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	studentID, ok := s.memoryStudentID(userID)
	if !ok {
		return nil, ErrForbidden
	}
	var result []domain.StudentExam
	for _, exam := range s.exams {
		if exam.ClassID != s.students[studentID-1].ClassID {
			continue
		}
		item := domain.StudentExam{ID: exam.ID, Title: exam.Title, DurationMinutes: exam.DurationMinutes, StartsAt: exam.StartsAt, EndsAt: exam.EndsAt, Status: exam.Status, CanStart: !now.Before(exam.StartsAt) && now.Before(exam.EndsAt), ServerTime: now}
		for _, subject := range s.subjects {
			if subject.ID == exam.SubjectID {
				item.Subject = subject.Name
			}
		}
		for _, session := range s.studentExamSessions {
			if session.ExamID == exam.ID && session.StudentID == studentID {
				id := session.ID
				item.SessionID = &id
				item.SessionStatus = session.Status
				item.CanStart = item.CanStart && session.Status == "active"
			}
		}
		result = append(result, item)
	}
	return result, nil
}

func (s *MemoryStore) StartExam(userID, examID int64, token string, now time.Time) (domain.ExamSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	studentID, ok := s.memoryStudentID(userID)
	if !ok {
		return domain.ExamSession{}, ErrForbidden
	}
	for i := range s.studentExamSessions {
		session := &s.studentExamSessions[i]
		if session.ExamID == examID && session.StudentID == studentID && session.Status == "active" {
			return s.memorySessionStatus(session, now), nil
		}
	}
	for _, exam := range s.exams {
		if exam.ID != examID || exam.ClassID != s.students[studentID-1].ClassID {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(token), exam.Token) {
			return domain.ExamSession{}, ErrInvalidExamToken
		}
		if now.Before(exam.StartsAt) || !now.Before(exam.EndsAt) {
			return domain.ExamSession{}, ErrExamNotOpen
		}
		questionCount := 0
		for _, question := range s.questions {
			if question.SubjectID == exam.SubjectID {
				questionCount++
			}
		}
		if questionCount == 0 {
			return domain.ExamSession{}, ErrExamHasNoQuestions
		}
		attempts := 0
		for _, session := range s.studentExamSessions {
			if session.ExamID == examID && session.StudentID == studentID {
				attempts++
			}
		}
		if attempts >= exam.MaxAttempts {
			return domain.ExamSession{}, ErrSessionClosed
		}
		expiresAt := now.Add(time.Duration(exam.DurationMinutes) * time.Minute)
		if expiresAt.After(exam.EndsAt) {
			expiresAt = exam.EndsAt
		}
		s.studentExamSessions = append(s.studentExamSessions, domain.ExamSession{ID: s.nextMemorySessionID(), ExamID: exam.ID, ExamTitle: exam.Title, StudentID: studentID, Status: "active", StartedAt: now, ExpiresAt: expiresAt})
		return s.memorySessionStatus(&s.studentExamSessions[len(s.studentExamSessions)-1], now), nil
	}
	return domain.ExamSession{}, ErrForbidden
}

func (s *MemoryStore) SessionQuestions(userID, sessionID int64, now time.Time) ([]domain.SessionQuestion, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, err := s.memoryOwnedSession(userID, sessionID)
	if err != nil {
		return nil, err
	}
	if s.memorySessionStatus(session, now).Status != "active" {
		return nil, ErrSessionClosed
	}
	var result []domain.SessionQuestion
	for _, question := range s.questions {
		if !s.memoryQuestionBelongsToExam(session.ExamID, question.ID) {
			continue
		}
		item := domain.SessionQuestion{ID: question.ID, Number: len(result) + 1, Type: question.Type, Text: question.Text}
		for index, text := range question.Options {
			item.Options = append(item.Options, domain.QuestionOption{Label: string(rune('A' + index)), Text: text})
		}
		if saved, ok := s.studentExamAnswers[sessionID][question.ID]; ok {
			item.Answer = saved.Answer
			item.IsDoubtful = saved.IsDoubtful
		}
		result = append(result, item)
	}
	return result, nil
}

func (s *MemoryStore) SessionStatus(userID, sessionID int64, now time.Time) (domain.ExamSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, err := s.memoryOwnedSession(userID, sessionID)
	if err != nil {
		return domain.ExamSession{}, err
	}
	return s.memorySessionStatus(session, now), nil
}

func (s *MemoryStore) SaveAnswer(userID, sessionID int64, answer domain.StudentAnswer, now time.Time) (domain.StudentAnswer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, err := s.memoryOwnedSession(userID, sessionID)
	if err != nil {
		return domain.StudentAnswer{}, err
	}
	if s.memorySessionStatus(session, now).Status != "active" {
		return domain.StudentAnswer{}, ErrSessionClosed
	}
	if !s.memoryQuestionBelongsToExam(session.ExamID, answer.QuestionID) {
		return domain.StudentAnswer{}, ErrInvalidReference
	}
	answer.Answer = strings.TrimSpace(answer.Answer)
	if s.studentExamAnswers[sessionID] == nil {
		s.studentExamAnswers[sessionID] = make(map[int64]domain.StudentAnswer)
	}
	s.studentExamAnswers[sessionID][answer.QuestionID] = answer
	return answer, nil
}

func (s *MemoryStore) MarkAnswerDoubtful(userID, sessionID, questionID int64, doubtful bool, now time.Time) (domain.StudentAnswer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, err := s.memoryOwnedSession(userID, sessionID)
	if err != nil {
		return domain.StudentAnswer{}, err
	}
	if s.memorySessionStatus(session, now).Status != "active" {
		return domain.StudentAnswer{}, ErrSessionClosed
	}
	if !s.memoryQuestionBelongsToExam(session.ExamID, questionID) {
		return domain.StudentAnswer{}, ErrInvalidReference
	}
	if s.studentExamAnswers[sessionID] == nil {
		s.studentExamAnswers[sessionID] = make(map[int64]domain.StudentAnswer)
	}
	answer := s.studentExamAnswers[sessionID][questionID]
	answer.QuestionID = questionID
	answer.IsDoubtful = doubtful
	s.studentExamAnswers[sessionID][questionID] = answer
	return answer, nil
}

func (s *MemoryStore) SubmitSession(userID, sessionID int64, now time.Time) (domain.ExamSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, err := s.memoryOwnedSession(userID, sessionID)
	if err != nil {
		return domain.ExamSession{}, err
	}
	if s.memorySessionStatus(session, now).Status != "active" {
		return domain.ExamSession{}, ErrSessionClosed
	}
	session.Status = "submitted"
	session.SubmittedAt = &now
	return s.memorySessionStatus(session, now), nil
}

func (s *MemoryStore) memoryStudentID(userID int64) (int64, bool) {
	if userID == 3 {
		return 1, true
	}
	return 0, false
}
func (s *MemoryStore) memoryOwnedSession(userID, sessionID int64) (*domain.ExamSession, error) {
	studentID, ok := s.memoryStudentID(userID)
	if !ok {
		return nil, ErrForbidden
	}
	for i := range s.studentExamSessions {
		if s.studentExamSessions[i].ID == sessionID && s.studentExamSessions[i].StudentID == studentID {
			return &s.studentExamSessions[i], nil
		}
	}
	return nil, ErrForbidden
}
func (s *MemoryStore) memorySessionStatus(session *domain.ExamSession, now time.Time) domain.ExamSession {
	if session.Status == "active" && !now.Before(session.ExpiresAt) {
		session.Status = "expired"
		session.SubmittedAt = &now
	}
	session.ServerTime = now
	session.RemainingSeconds = 0
	session.AnsweredCount = 0
	session.QuestionCount = 0
	if session.Status == "active" {
		session.RemainingSeconds = max(0, int64(session.ExpiresAt.Sub(now).Seconds()))
	}
	for _, answer := range s.studentExamAnswers[session.ID] {
		if answer.Answer != "" {
			session.AnsweredCount++
		}
	}
	for _, question := range s.questions {
		if s.memoryQuestionBelongsToExam(session.ExamID, question.ID) {
			session.QuestionCount++
		}
	}
	return *session
}
func (s *MemoryStore) memoryQuestionBelongsToExam(examID, questionID int64) bool {
	var subjectID int64
	for _, exam := range s.exams {
		if exam.ID == examID {
			subjectID = exam.SubjectID
		}
	}
	for _, question := range s.questions {
		if question.ID == questionID && question.SubjectID == subjectID {
			return true
		}
	}
	return false
}

func (s *MemoryStore) EssayReviews(userID int64, role domain.Role, examID int64) ([]domain.EssayReview, domain.EssayReviewSummary, error) {
	return []domain.EssayReview{}, domain.EssayReviewSummary{ExamID: examID}, nil
}
func (s *MemoryStore) CreateEssayReview(userID int64, role domain.Role, input domain.EssayReviewInput, now time.Time) (domain.EssayReview, error) {
	return domain.EssayReview{}, ErrInvalidReference
}
func (s *MemoryStore) UpdateEssayReview(userID int64, role domain.Role, reviewID int64, input domain.EssayReviewInput, now time.Time) (domain.EssayReview, error) {
	return domain.EssayReview{}, ErrInvalidReference
}

func (s *MemoryStore) ExamScores(userID int64, role domain.Role, examID int64) ([]domain.ExamScore, error) {
	return []domain.ExamScore{}, nil
}

func (s *MemoryStore) nextMemorySessionID() int64 {
	var maxID int64
	for _, session := range s.sessions {
		if session.ID > maxID {
			maxID = session.ID
		}
	}
	for _, session := range s.studentExamSessions {
		if session.ID > maxID {
			maxID = session.ID
		}
	}
	return maxID + 1
}
