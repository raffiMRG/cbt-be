package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"cbt-be/internal/auth"
	"cbt-be/internal/config"
	"cbt-be/internal/domain"
	"cbt-be/internal/realtime"
	"cbt-be/internal/reports"
	"cbt-be/internal/store"
)

type currentUserKey struct{}

type Router struct {
	store store.Repository
	cfg   config.Config
	mux   *http.ServeMux
	hub   *realtime.Hub
}

func NewRouter(repo store.Repository, cfg config.Config) http.Handler {
	r := &Router{store: repo, cfg: cfg, mux: http.NewServeMux()}
	r.hub = realtime.NewHub(cfg.AllowedOrigin, r.handleRealtimeEvent)
	r.hub.SetDisconnectHandler(r.handleStudentStreamDisconnect)
	r.routes()
	return r.withMiddleware(r.mux)
}

func (r *Router) routes() {
	r.mux.HandleFunc("GET /api/health", r.health)
	r.mux.HandleFunc("GET /api/roles", r.roles)
	r.mux.HandleFunc("POST /api/auth/login", r.login)
	r.mux.HandleFunc("GET /api/auth/me", r.requireRoles(domain.RoleAdmin, domain.RoleGuru, domain.RoleSiswa, domain.RoleKepsek)(r.me))
	r.mux.HandleFunc("GET /api/subjects", r.requireRoles(domain.RoleAdmin, domain.RoleGuru, domain.RoleKepsek)(r.subjects))
	r.mux.HandleFunc("POST /api/subjects", r.requireRoles(domain.RoleAdmin)(r.createSubject))
	r.mux.HandleFunc("PUT /api/subjects/{id}", r.requireRoles(domain.RoleAdmin)(r.updateSubject))
	r.mux.HandleFunc("DELETE /api/subjects/{id}", r.requireRoles(domain.RoleAdmin)(r.deleteSubject))
	r.mux.HandleFunc("GET /api/teachers", r.requireRoles(domain.RoleAdmin, domain.RoleGuru, domain.RoleKepsek)(r.teachers))
	r.mux.HandleFunc("POST /api/teachers", r.requireRoles(domain.RoleAdmin)(r.createTeacher))
	r.mux.HandleFunc("PUT /api/teachers/{id}", r.requireRoles(domain.RoleAdmin)(r.updateTeacher))
	r.mux.HandleFunc("DELETE /api/teachers/{id}", r.requireRoles(domain.RoleAdmin)(r.deleteTeacher))
	r.mux.HandleFunc("POST /api/teachers/{id}/subjects", r.requireRoles(domain.RoleAdmin, domain.RoleKepsek)(r.setTeacherSubjects))
	r.mux.HandleFunc("GET /api/classes", r.requireRoles(domain.RoleAdmin, domain.RoleGuru, domain.RoleKepsek)(r.classes))
	r.mux.HandleFunc("POST /api/classes", r.requireRoles(domain.RoleAdmin)(r.createClass))
	r.mux.HandleFunc("PUT /api/classes/{id}", r.requireRoles(domain.RoleAdmin)(r.updateClass))
	r.mux.HandleFunc("DELETE /api/classes/{id}", r.requireRoles(domain.RoleAdmin)(r.deleteClass))
	r.mux.HandleFunc("GET /api/students", r.requireRoles(domain.RoleAdmin, domain.RoleGuru, domain.RoleKepsek)(r.students))
	r.mux.HandleFunc("POST /api/students", r.requireRoles(domain.RoleAdmin)(r.createStudent))
	r.mux.HandleFunc("PUT /api/students/{id}", r.requireRoles(domain.RoleAdmin)(r.updateStudent))
	r.mux.HandleFunc("DELETE /api/students/{id}", r.requireRoles(domain.RoleAdmin)(r.deleteStudent))
	r.mux.HandleFunc("GET /api/questions", r.requireRoles(domain.RoleAdmin, domain.RoleGuru)(r.questions))
	r.mux.HandleFunc("POST /api/questions", r.requireRoles(domain.RoleAdmin, domain.RoleGuru)(r.createQuestion))
	r.mux.HandleFunc("PUT /api/questions/{id}", r.requireRoles(domain.RoleAdmin, domain.RoleGuru)(r.updateQuestion))
	r.mux.HandleFunc("DELETE /api/questions/{id}", r.requireRoles(domain.RoleAdmin, domain.RoleGuru)(r.deleteQuestion))
	r.mux.HandleFunc("POST /api/questions/import", r.requireRoles(domain.RoleAdmin, domain.RoleGuru)(r.importQuestions))
	r.mux.HandleFunc("GET /api/exams", r.requireRoles(domain.RoleAdmin, domain.RoleGuru, domain.RoleKepsek)(r.exams))
	r.mux.HandleFunc("POST /api/exams", r.requireRoles(domain.RoleAdmin, domain.RoleGuru)(r.createExam))
	r.mux.HandleFunc("PUT /api/exams/{id}", r.requireRoles(domain.RoleAdmin, domain.RoleGuru)(r.updateExam))
	r.mux.HandleFunc("DELETE /api/exams/{id}", r.requireRoles(domain.RoleAdmin, domain.RoleGuru)(r.deleteExam))
	r.mux.HandleFunc("GET /api/exams/{id}/essay-reviews", r.requireRoles(domain.RoleAdmin, domain.RoleGuru)(r.essayReviews))
	r.mux.HandleFunc("GET /api/exams/{id}/scores", r.requireRoles(domain.RoleAdmin, domain.RoleGuru, domain.RoleKepsek)(r.examScores))
	r.mux.HandleFunc("GET /api/reports/exams/{id}/scores.xlsx", r.requireRoles(domain.RoleAdmin, domain.RoleGuru, domain.RoleKepsek)(r.exportExamScoresXLSX))
	r.mux.HandleFunc("GET /api/reports/exams/{id}/scores.pdf", r.requireRoles(domain.RoleAdmin, domain.RoleGuru, domain.RoleKepsek)(r.exportExamScoresPDF))
	r.mux.HandleFunc("GET /api/reports/classes/{id}/scores.xlsx", r.requireRoles(domain.RoleAdmin, domain.RoleGuru, domain.RoleKepsek)(r.exportClassScoresXLSX))
	r.mux.HandleFunc("GET /api/reports/subjects/{id}/scores.xlsx", r.requireRoles(domain.RoleAdmin, domain.RoleGuru, domain.RoleKepsek)(r.exportSubjectScoresXLSX))
	r.mux.HandleFunc("GET /api/reports/exports", r.requireRoles(domain.RoleAdmin, domain.RoleGuru, domain.RoleKepsek)(r.exportHistory))
	r.mux.HandleFunc("POST /api/essay-reviews", r.requireRoles(domain.RoleAdmin, domain.RoleGuru)(r.createEssayReview))
	r.mux.HandleFunc("PUT /api/essay-reviews/{id}", r.requireRoles(domain.RoleAdmin, domain.RoleGuru)(r.updateEssayReview))
	r.mux.HandleFunc("GET /api/student/exams", r.requireRoles(domain.RoleSiswa)(r.studentExams))
	r.mux.HandleFunc("POST /api/exams/{id}/start", r.requireRoles(domain.RoleSiswa)(r.startExam))
	r.mux.HandleFunc("GET /api/sessions/{id}/questions", r.requireRoles(domain.RoleSiswa)(r.sessionQuestions))
	r.mux.HandleFunc("GET /api/sessions/{id}", r.requireRoles(domain.RoleSiswa)(r.sessionStatus))
	r.mux.HandleFunc("POST /api/sessions/{id}/answers", r.requireRoles(domain.RoleSiswa)(r.saveAnswer))
	r.mux.HandleFunc("POST /api/sessions/{id}/mark-doubtful", r.requireRoles(domain.RoleSiswa)(r.markDoubtful))
	r.mux.HandleFunc("POST /api/sessions/{id}/submit", r.requireRoles(domain.RoleSiswa)(r.submitSession))
	r.mux.HandleFunc("POST /api/sessions/{id}/violations", r.requireRoles(domain.RoleSiswa)(r.createSessionViolation))
	r.mux.HandleFunc("POST /api/sessions/{id}/snapshots", r.requireRoles(domain.RoleSiswa)(r.createSessionSnapshot))
	r.mux.HandleFunc("GET /api/sessions/{id}/violations", r.requireRoles(domain.RoleGuru)(r.monitoringViolations))
	r.mux.HandleFunc("GET /api/sessions/{id}/snapshots", r.requireRoles(domain.RoleGuru)(r.monitoringSnapshots))
	r.mux.HandleFunc("GET /api/sessions/{id}/snapshots/{snapshotID}/file", r.requireRoles(domain.RoleGuru)(r.monitoringSnapshotFile))
	r.mux.HandleFunc("GET /api/monitoring/exams", r.requireRoles(domain.RoleGuru)(r.monitoringExams))
	r.mux.HandleFunc("GET /api/monitoring/exams/{id}/sessions", r.requireRoles(domain.RoleGuru)(r.monitoringSessions))
	r.mux.HandleFunc("POST /api/monitoring/sessions/{id}/warning", r.requireRoles(domain.RoleGuru)(r.monitoringWarning))
	r.mux.HandleFunc("POST /api/monitoring/sessions/{id}/unlock", r.requireRoles(domain.RoleGuru)(r.monitoringUnlock))
	r.mux.HandleFunc("POST /api/monitoring/sessions/{id}/force-submit", r.requireRoles(domain.RoleGuru)(r.monitoringForceSubmit))
	r.mux.HandleFunc("POST /api/monitoring/sessions/{id}/flag", r.requireRoles(domain.RoleGuru)(r.monitoringFlag))
	r.mux.HandleFunc("GET /api/monitoring/sessions/{id}/violations", r.requireRoles(domain.RoleGuru)(r.monitoringViolations))
	r.mux.HandleFunc("POST /api/sessions/{id}/stream/token", r.requireRoles(domain.RoleSiswa)(r.studentStreamToken))
	r.mux.HandleFunc("POST /api/monitoring/sessions/{id}/stream/request", r.requireRoles(domain.RoleGuru)(r.requestMonitoringStream))
	r.mux.HandleFunc("POST /api/monitoring/sessions/{id}/stream/stop", r.requireRoles(domain.RoleGuru)(r.stopMonitoringStream))
	r.mux.HandleFunc("POST /api/monitoring/sessions/{id}/stream/quality", r.requireRoles(domain.RoleGuru)(r.monitoringStreamQuality))
	r.mux.HandleFunc("GET /api/monitoring/sessions/{id}/stream", r.requireRoles(domain.RoleGuru)(r.monitoringStream))
	r.mux.HandleFunc("GET /api/monitoring/sessions/{id}/stream/events", r.requireRoles(domain.RoleGuru)(r.monitoringStreamEvents))
	r.mux.HandleFunc("GET /api/monitoring/exams/{id}/streams", r.requireRoles(domain.RoleGuru)(r.monitoringExamStreams))
	r.mux.HandleFunc("GET /api/ws", r.streamWebSocket)
}

func (r *Router) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", r.cfg.AllowedOrigin)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if req.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, req)
	})
}

func (r *Router) health(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func (r *Router) roles(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, []domain.Role{
		domain.RoleAdmin,
		domain.RoleGuru,
		domain.RoleSiswa,
		domain.RoleKepsek,
	})
}

func (r *Router) me(w http.ResponseWriter, req *http.Request) {
	claims, ok := req.Context().Value(currentUserKey{}).(auth.Claims)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user": map[string]any{
			"id":       claims.Subject,
			"username": claims.Username,
			"name":     claims.Name,
			"email":    claims.Email,
			"role":     claims.Role,
		},
	})
}

func (r *Router) subjects(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, r.store.Subjects())
}

func (r *Router) createSubject(w http.ResponseWriter, req *http.Request) {
	var input domain.Subject
	if !decodeJSON(w, req, &input) {
		return
	}
	subject, err := r.store.CreateSubject(domain.Subject{
		Code: strings.ToUpper(strings.TrimSpace(input.Code)),
		Name: strings.TrimSpace(input.Name),
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, subject)
}

func (r *Router) updateSubject(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	var input domain.Subject
	if !decodeJSON(w, req, &input) {
		return
	}
	subject, err := r.store.UpdateSubject(id, domain.Subject{
		Code: strings.ToUpper(strings.TrimSpace(input.Code)),
		Name: strings.TrimSpace(input.Name),
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, subject)
}

func (r *Router) deleteSubject(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	if err := r.store.DeleteSubject(id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (r *Router) teachers(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, r.store.Teachers())
}

func (r *Router) createTeacher(w http.ResponseWriter, req *http.Request) {
	var input domain.Teacher
	if !decodeJSON(w, req, &input) {
		return
	}
	teacher, err := r.store.CreateTeacher(domain.Teacher{
		Name:       strings.TrimSpace(input.Name),
		Email:      strings.TrimSpace(input.Email),
		SubjectIDs: input.SubjectIDs,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, teacher)
}

func (r *Router) updateTeacher(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	var input domain.Teacher
	if !decodeJSON(w, req, &input) {
		return
	}
	teacher, err := r.store.UpdateTeacher(id, domain.Teacher{
		Name:       strings.TrimSpace(input.Name),
		Email:      strings.TrimSpace(input.Email),
		SubjectIDs: input.SubjectIDs,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, teacher)
}

func (r *Router) deleteTeacher(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	if err := r.store.DeleteTeacher(id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (r *Router) setTeacherSubjects(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	var input struct {
		SubjectIDs []int64 `json:"subject_ids"`
	}
	if !decodeJSON(w, req, &input) {
		return
	}
	teacher, err := r.store.SetTeacherSubjects(id, input.SubjectIDs)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, teacher)
}

func (r *Router) classes(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, r.store.Classes())
}

func (r *Router) createClass(w http.ResponseWriter, req *http.Request) {
	var input domain.ClassRoom
	if !decodeJSON(w, req, &input) {
		return
	}
	classRoom, err := r.store.CreateClass(domain.ClassRoom{
		Name:  strings.TrimSpace(input.Name),
		Level: strings.TrimSpace(input.Level),
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, classRoom)
}

func (r *Router) updateClass(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	var input domain.ClassRoom
	if !decodeJSON(w, req, &input) {
		return
	}
	classRoom, err := r.store.UpdateClass(id, domain.ClassRoom{
		Name:  strings.TrimSpace(input.Name),
		Level: strings.TrimSpace(input.Level),
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, classRoom)
}

func (r *Router) deleteClass(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	if err := r.store.DeleteClass(id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (r *Router) students(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, r.store.Students())
}

func (r *Router) createStudent(w http.ResponseWriter, req *http.Request) {
	var input domain.Student
	if !decodeJSON(w, req, &input) {
		return
	}
	student, err := r.store.CreateStudent(domain.Student{
		Name:    strings.TrimSpace(input.Name),
		NIS:     strings.TrimSpace(input.NIS),
		ClassID: input.ClassID,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, student)
}

func (r *Router) updateStudent(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	var input domain.Student
	if !decodeJSON(w, req, &input) {
		return
	}
	student, err := r.store.UpdateStudent(id, domain.Student{
		Name:    strings.TrimSpace(input.Name),
		NIS:     strings.TrimSpace(input.NIS),
		ClassID: input.ClassID,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, student)
}

func (r *Router) deleteStudent(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	if err := r.store.DeleteStudent(id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (r *Router) questions(w http.ResponseWriter, req *http.Request) {
	claims := req.Context().Value(currentUserKey{}).(auth.Claims)
	questions, err := r.store.Questions(claims.Subject, claims.Role)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, questions)
}

func (r *Router) createQuestion(w http.ResponseWriter, req *http.Request) {
	var input domain.Question
	if !decodeJSON(w, req, &input) {
		return
	}
	claims := req.Context().Value(currentUserKey{}).(auth.Claims)
	question, err := r.store.CreateQuestion(claims.Subject, claims.Role, cleanQuestion(input))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, question)
}

func (r *Router) updateQuestion(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	var input domain.Question
	if !decodeJSON(w, req, &input) {
		return
	}
	claims := req.Context().Value(currentUserKey{}).(auth.Claims)
	question, err := r.store.UpdateQuestion(claims.Subject, claims.Role, id, cleanQuestion(input))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, question)
}

func (r *Router) deleteQuestion(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	claims := req.Context().Value(currentUserKey{}).(auth.Claims)
	if err := r.store.DeleteQuestion(claims.Subject, claims.Role, id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (r *Router) importQuestions(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Questions []domain.Question `json:"questions"`
	}
	if !decodeJSON(w, req, &input) {
		return
	}
	questions := make([]domain.Question, 0, len(input.Questions))
	for _, question := range input.Questions {
		questions = append(questions, cleanQuestion(question))
	}
	claims := req.Context().Value(currentUserKey{}).(auth.Claims)
	result, err := r.store.ImportQuestions(claims.Subject, claims.Role, questions)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (r *Router) exams(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, r.store.Exams())
}

func (r *Router) createExam(w http.ResponseWriter, req *http.Request) {
	var input domain.Exam
	if !decodeJSON(w, req, &input) {
		return
	}
	exam, err := r.store.CreateExam(cleanExam(input))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, exam)
}

func (r *Router) updateExam(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	var input domain.Exam
	if !decodeJSON(w, req, &input) {
		return
	}
	exam, err := r.store.UpdateExam(id, cleanExam(input))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, exam)
}

func (r *Router) deleteExam(w http.ResponseWriter, req *http.Request) {
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	if err := r.store.DeleteExam(id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func currentClaims(w http.ResponseWriter, req *http.Request) (auth.Claims, bool) {
	claims, ok := req.Context().Value(currentUserKey{}).(auth.Claims)
	if !ok || claims.Subject <= 0 {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return auth.Claims{}, false
	}
	return claims, true
}

func (r *Router) examScores(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	examID, ok := pathID(w, req)
	if !ok {
		return
	}
	scores, err := r.store.ExamScores(claims.Subject, claims.Role, examID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, scores)
}

func (r *Router) exportExamScoresXLSX(w http.ResponseWriter, req *http.Request) {
	r.exportScores(w, req, "exam", "xlsx")
}
func (r *Router) exportExamScoresPDF(w http.ResponseWriter, req *http.Request) {
	r.exportScores(w, req, "exam", "pdf")
}
func (r *Router) exportClassScoresXLSX(w http.ResponseWriter, req *http.Request) {
	r.exportScores(w, req, "class", "xlsx")
}
func (r *Router) exportSubjectScoresXLSX(w http.ResponseWriter, req *http.Request) {
	r.exportScores(w, req, "subject", "xlsx")
}

func (r *Router) exportScores(w http.ResponseWriter, req *http.Request, referenceType, format string) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	referenceID, ok := pathID(w, req)
	if !ok {
		return
	}
	now := time.Now()
	report, err := r.store.ScoreReport(claims.Subject, claims.Role, referenceType, referenceID, now)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var data []byte
	var contentType string
	if format == "pdf" {
		data, err = reports.PDF(report)
		contentType = "application/pdf"
	} else {
		data, err = reports.XLSX(report)
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not generate report")
		return
	}
	fileName := safeReportName(report.Title) + "." + format
	history := domain.ExportHistory{UserID: claims.Subject, ReportType: "scores", ReferenceType: referenceType, ReferenceID: referenceID, Format: format, FileName: fileName, RowCount: len(report.Rows), CreatedAt: now}
	if err := r.store.RecordExport(history); err != nil {
		writeError(w, http.StatusInternalServerError, "could not record export history")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+fileName+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (r *Router) exportHistory(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	items, err := r.store.ExportHistory(claims.Subject, claims.Role)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func safeReportName(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	lastDash := false
	for _, char := range value {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') {
			b.WriteRune(char)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	result := strings.Trim(b.String(), "-")
	if result == "" {
		return "laporan-nilai"
	}
	return result
}

func (r *Router) essayReviews(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	examID, ok := pathID(w, req)
	if !ok {
		return
	}
	items, summary, err := r.store.EssayReviews(claims.Subject, claims.Role, examID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "summary": summary})
}

func (r *Router) createEssayReview(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	var input domain.EssayReviewInput
	if !decodeJSON(w, req, &input) {
		return
	}
	input.Note = strings.TrimSpace(input.Note)
	review, err := r.store.CreateEssayReview(claims.Subject, claims.Role, input, time.Now())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, review)
}

func (r *Router) updateEssayReview(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	reviewID, ok := pathID(w, req)
	if !ok {
		return
	}
	var input domain.EssayReviewInput
	if !decodeJSON(w, req, &input) {
		return
	}
	input.Note = strings.TrimSpace(input.Note)
	review, err := r.store.UpdateEssayReview(claims.Subject, claims.Role, reviewID, input, time.Now())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, review)
}

func currentUserID(w http.ResponseWriter, req *http.Request) (int64, bool) {
	claims, ok := req.Context().Value(currentUserKey{}).(auth.Claims)
	if !ok || claims.Subject <= 0 {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return 0, false
	}
	return claims.Subject, true
}

func (r *Router) studentExams(w http.ResponseWriter, req *http.Request) {
	userID, ok := currentUserID(w, req)
	if !ok {
		return
	}
	exams, err := r.store.StudentExams(userID, time.Now())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, exams)
}

func (r *Router) startExam(w http.ResponseWriter, req *http.Request) {
	userID, ok := currentUserID(w, req)
	if !ok {
		return
	}
	examID, ok := pathID(w, req)
	if !ok {
		return
	}
	var input struct {
		Token string `json:"token"`
	}
	if !decodeJSON(w, req, &input) {
		return
	}
	session, err := r.store.StartExam(userID, examID, strings.TrimSpace(input.Token), time.Now())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, session)
}

func (r *Router) sessionQuestions(w http.ResponseWriter, req *http.Request) {
	userID, ok := currentUserID(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	questions, err := r.store.SessionQuestions(userID, sessionID, time.Now())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, questions)
}

func (r *Router) sessionStatus(w http.ResponseWriter, req *http.Request) {
	userID, ok := currentUserID(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	session, err := r.store.SessionStatus(userID, sessionID, time.Now())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, session)
}

func (r *Router) saveAnswer(w http.ResponseWriter, req *http.Request) {
	userID, ok := currentUserID(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	var input domain.StudentAnswer
	if !decodeJSON(w, req, &input) {
		return
	}
	answer, err := r.store.SaveAnswer(userID, sessionID, input, time.Now())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, answer)
}

func (r *Router) markDoubtful(w http.ResponseWriter, req *http.Request) {
	userID, ok := currentUserID(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	var input struct {
		QuestionID int64 `json:"question_id"`
		IsDoubtful bool  `json:"is_doubtful"`
	}
	if !decodeJSON(w, req, &input) {
		return
	}
	answer, err := r.store.MarkAnswerDoubtful(userID, sessionID, input.QuestionID, input.IsDoubtful, time.Now())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, answer)
}

func (r *Router) submitSession(w http.ResponseWriter, req *http.Request) {
	userID, ok := currentUserID(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	session, err := r.store.SubmitSession(userID, sessionID, time.Now())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, session)
}

func (r *Router) monitoringExams(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	exams, err := r.store.MonitoringExams(claims.Subject)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, exams)
}
func (r *Router) monitoringSessions(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	examID, ok := pathID(w, req)
	if !ok {
		return
	}
	sessions, err := r.store.MonitoringSessions(claims.Subject, examID, time.Now())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sessions)
}
func (r *Router) monitoringWarning(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	var input struct {
		Message string `json:"message"`
	}
	if !decodeJSON(w, req, &input) {
		return
	}
	if err := r.store.SendMonitoringWarning(claims.Subject, sessionID, input.Message, time.Now()); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (r *Router) monitoringUnlock(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	if err := r.store.UnlockMonitoringSession(claims.Subject, sessionID, time.Now()); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (r *Router) monitoringForceSubmit(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	if err := r.store.ForceSubmitMonitoringSession(claims.Subject, sessionID, time.Now()); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (r *Router) monitoringFlag(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	var input struct {
		Flagged bool `json:"flagged"`
	}
	if !decodeJSON(w, req, &input) {
		return
	}
	if err := r.store.FlagMonitoringSession(claims.Subject, sessionID, input.Flagged, time.Now()); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (r *Router) monitoringViolations(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	items, err := r.store.MonitoringViolations(claims.Subject, sessionID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (r *Router) createSessionViolation(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	var input domain.Violation
	if !decodeJSON(w, req, &input) {
		return
	}
	allowed := map[string]bool{
		"app_background": true, "app_minimized": true, "screen_off": true,
		"focus_lost": true, "network_lost": true, "network_restored": true, "screen_share_stopped": true,
	}
	input.Type = strings.TrimSpace(input.Type)
	if !allowed[input.Type] {
		writeError(w, http.StatusBadRequest, "unsupported violation type")
		return
	}
	if strings.TrimSpace(input.Message) == "" {
		input.Message = strings.ReplaceAll(input.Type, "_", " ")
	}
	item, err := r.store.CreateViolation(claims.Subject, sessionID, input, time.Now())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (r *Router) createSessionSnapshot(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	maxMB, err := strconv.ParseInt(r.cfg.SnapshotMaxMB, 10, 64)
	if err != nil || maxMB <= 0 {
		maxMB = 5
	}
	maxBytes := maxMB * 1024 * 1024
	req.Body = http.MaxBytesReader(w, req.Body, maxBytes+1024*1024)
	file, header, err := req.FormFile("snapshot")
	if err != nil {
		writeError(w, http.StatusBadRequest, "snapshot image is required")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil || int64(len(data)) > maxBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "snapshot exceeds size limit")
		return
	}
	contentType := http.DetectContentType(data)
	extensions := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}
	extension, valid := extensions[contentType]
	if !valid {
		writeError(w, http.StatusUnsupportedMediaType, "snapshot must be JPEG, PNG, or WebP")
		return
	}
	if err := os.MkdirAll(r.cfg.SnapshotDir, 0o750); err != nil {
		writeError(w, http.StatusInternalServerError, "could not prepare snapshot storage")
		return
	}
	randomBytes := make([]byte, 8)
	if _, err := rand.Read(randomBytes); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create snapshot name")
		return
	}
	name := strconv.FormatInt(sessionID, 10) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10) + "-" + hex.EncodeToString(randomBytes) + extension
	filePath := filepath.Join(r.cfg.SnapshotDir, name)
	if err := os.WriteFile(filePath, data, 0o640); err != nil {
		writeError(w, http.StatusInternalServerError, "could not store snapshot")
		return
	}
	item, err := r.store.CreateSnapshot(claims.Subject, sessionID, domain.ProctoringSnapshot{
		OriginalName: filepath.Base(header.Filename), ContentType: contentType,
		SizeBytes: int64(len(data)), FilePath: filePath,
	}, time.Now())
	if err != nil {
		_ = os.Remove(filePath)
		writeStoreError(w, err)
		return
	}
	item.FileURL = snapshotFileURL(item)
	writeJSON(w, http.StatusCreated, item)
}

func (r *Router) monitoringSnapshots(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	items, err := r.store.MonitoringSnapshots(claims.Subject, sessionID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	for index := range items {
		items[index].FileURL = snapshotFileURL(items[index])
	}
	writeJSON(w, http.StatusOK, items)
}

func (r *Router) monitoringSnapshotFile(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	snapshotID, err := strconv.ParseInt(req.PathValue("snapshotID"), 10, 64)
	if err != nil || snapshotID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid snapshot id")
		return
	}
	items, err := r.store.MonitoringSnapshots(claims.Subject, sessionID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	for _, item := range items {
		if item.ID != snapshotID {
			continue
		}
		root, rootErr := filepath.Abs(r.cfg.SnapshotDir)
		path, pathErr := filepath.Abs(item.FilePath)
		if rootErr != nil || pathErr != nil || (path != root && !strings.HasPrefix(path, root+string(os.PathSeparator))) {
			writeError(w, http.StatusNotFound, "snapshot file not found")
			return
		}
		w.Header().Set("Content-Type", item.ContentType)
		w.Header().Set("Cache-Control", "private, max-age=30")
		http.ServeFile(w, req, path)
		return
	}
	writeError(w, http.StatusNotFound, "snapshot not found")
}

func snapshotFileURL(item domain.ProctoringSnapshot) string {
	return "/sessions/" + strconv.FormatInt(item.SessionID, 10) + "/snapshots/" + strconv.FormatInt(item.ID, 10) + "/file"
}

func (r *Router) studentStreamToken(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	access, err := r.store.StudentStreamAccess(claims.Subject, sessionID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	response, err := r.streamToken(access, domain.RoleSiswa)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create stream token")
		return
	}
	writeJSON(w, http.StatusOK, response)
}
func (r *Router) requestMonitoringStream(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	access, err := r.store.ProctorStreamAccess(claims.Subject, sessionID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if err = r.hub.RequestViewer(sessionID, claims.Subject); err != nil {
		writeError(w, http.StatusConflict, "stream already has an active viewer")
		return
	}
	payload := map[string]any{"quality_profile": "gallery-low", "viewer_user_id": claims.Subject}
	stream := domain.ProctoringStream{Status: domain.StreamIdle, QualityProfile: "gallery-low"}
	if _, err = r.store.SetStreamStatus(access, stream, "viewer.reserved", payload, time.Now()); err != nil {
		r.hub.ReleaseViewer(sessionID, claims.Subject)
		writeStoreError(w, err)
		return
	}
	response, err := r.streamToken(access, domain.RoleGuru)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create stream token")
		return
	}
	writeJSON(w, http.StatusOK, response)
}
func (r *Router) stopMonitoringStream(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	access, err := r.store.ProctorStreamAccess(claims.Subject, sessionID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	r.hub.ReleaseViewer(sessionID, claims.Subject)
	payload := map[string]any{"reason": "proctor_stopped"}
	_, _ = r.store.SetStreamStatus(access, domain.ProctoringStream{Status: domain.StreamStopped, QualityProfile: "paused", StopReason: "proctor_stopped"}, "stream.stopped", payload, time.Now())
	raw, _ := json.Marshal(payload)
	_ = r.hub.SendStudentMessage(sessionID, realtime.Message{Type: "stream.stop", SessionID: sessionID, ExamID: access.ExamID, Payload: raw})
	w.WriteHeader(http.StatusNoContent)
}
func (r *Router) monitoringStreamQuality(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	sessionID, ok := pathID(w, req)
	if !ok {
		return
	}
	access, err := r.store.ProctorStreamAccess(claims.Subject, sessionID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var input struct {
		Profile string `json:"profile"`
	}
	if !decodeJSON(w, req, &input) {
		return
	}
	allowed := map[string]bool{"paused": true, "gallery-low": true, "gallery-alert": true, "focus": true, "degraded": true}
	if !allowed[input.Profile] {
		writeError(w, http.StatusBadRequest, "invalid quality profile")
		return
	}
	payload := map[string]any{"quality_profile": input.Profile}
	raw, _ := json.Marshal(payload)
	if err = r.hub.SendStudentMessage(sessionID, realtime.Message{Type: "stream.quality", SessionID: sessionID, ExamID: access.ExamID, Payload: raw}); err != nil {
		writeError(w, http.StatusConflict, "student stream connection is offline")
		return
	}
	writeJSON(w, http.StatusOK, payload)
}
func (r *Router) monitoringStream(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	item, err := r.store.MonitoringStream(claims.Subject, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
func (r *Router) monitoringStreamEvents(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	items, err := r.store.MonitoringStreamEvents(claims.Subject, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
func (r *Router) monitoringExamStreams(w http.ResponseWriter, req *http.Request) {
	claims, ok := currentClaims(w, req)
	if !ok {
		return
	}
	id, ok := pathID(w, req)
	if !ok {
		return
	}
	items, err := r.store.MonitoringExamStreams(claims.Subject, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}
func (r *Router) streamWebSocket(w http.ResponseWriter, req *http.Request) {
	token := req.URL.Query().Get("token")
	claims, err := auth.ParseStreamToken(token, r.cfg.JWTSecret)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid or expired stream token")
		return
	}
	r.hub.ServeHTTP(w, req, claims)
}
func (r *Router) streamToken(access domain.StreamAccess, role domain.Role) (domain.StreamTokenResponse, error) {
	expires := time.Now().Add(5 * time.Minute)
	token, err := auth.SignStreamToken(access, role, r.cfg.JWTSecret, expires)
	if err != nil {
		return domain.StreamTokenResponse{}, err
	}
	ice := []domain.ICEConfiguration{}
	if r.cfg.STUNURL != "" {
		ice = append(ice, domain.ICEConfiguration{URLs: []string{r.cfg.STUNURL}})
	}
	if r.cfg.TURNURL != "" && r.cfg.TURNSecret != "" {
		ttl, _ := strconv.ParseInt(r.cfg.TURNCredentialTTLSeconds, 10, 64)
		if ttl <= 0 {
			ttl = 3600
		}
		username := strconv.FormatInt(time.Now().Unix()+ttl, 10) + ":" + strconv.FormatInt(access.UserID, 10)
		mac := hmac.New(sha1.New, []byte(r.cfg.TURNSecret))
		_, _ = mac.Write([]byte(username))
		ice = append(ice, domain.ICEConfiguration{URLs: []string{r.cfg.TURNURL}, Username: username, Credential: base64.StdEncoding.EncodeToString(mac.Sum(nil))})
	}
	return domain.StreamTokenResponse{Token: token, WebSocketURL: r.cfg.WebSocketPublicURL, ICE: ice, ExpiresAt: expires, QualityProfile: "gallery-low"}, nil
}
func (r *Router) handleStudentStreamDisconnect(claims auth.StreamClaims) {
	access := domain.StreamAccess{UserID: claims.UserID, SessionID: claims.SessionID, ExamID: claims.ExamID}
	_, _ = r.store.SetStreamStatus(access, domain.ProctoringStream{Status: domain.StreamReconnecting, QualityProfile: "degraded", StopReason: "signaling_disconnected"}, "stream.reconnecting", map[string]any{"reason": "signaling_disconnected"}, time.Now())
}

func (r *Router) handleRealtimeEvent(claims auth.StreamClaims, msg realtime.Message) {
	access := domain.StreamAccess{UserID: claims.UserID, TeacherID: claims.TeacherID, SessionID: claims.SessionID, ExamID: claims.ExamID}
	payload := map[string]any{}
	_ = json.Unmarshal(msg.Payload, &payload)
	statusByEvent := map[string]domain.StreamStatus{"stream.permission_required": domain.StreamPermissionRequired, "stream.started": domain.StreamStarting, "stream.live": domain.StreamLive, "stream.reconnecting": domain.StreamReconnecting, "stream.stopped": domain.StreamStopped, "stream.failed": domain.StreamFailed, "stream.denied": domain.StreamDenied, "session.heartbeat": domain.StreamLive}
	status, ok := statusByEvent[msg.Type]
	if !ok {
		return
	}
	profile, _ := payload["quality_profile"].(string)
	if profile == "" {
		profile = "gallery-low"
	}
	event := msg.Type
	if msg.Type == "session.heartbeat" {
		event = ""
	}
	_, _ = r.store.SetStreamStatus(access, domain.ProctoringStream{Status: status, QualityProfile: profile, ConnectionID: msg.MessageID}, event, payload, time.Now())
}

func (r *Router) login(w http.ResponseWriter, req *http.Request) {
	var input struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	input.Username = strings.TrimSpace(input.Username)
	input.Email = strings.TrimSpace(input.Email)
	if input.Username == "" && input.Email == "" {
		writeError(w, http.StatusBadRequest, "username is required")
		return
	}
	if input.Password == "" {
		writeError(w, http.StatusBadRequest, "password is required")
		return
	}
	identifier := input.Username
	if identifier == "" {
		identifier = input.Email
	}
	user, err := r.store.Authenticate(identifier, input.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}
	token, err := auth.SignToken(user, r.cfg.JWTSecret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (r *Router) requireRoles(roles ...domain.Role) func(http.HandlerFunc) http.HandlerFunc {
	allowed := make(map[domain.Role]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, req *http.Request) {
			token := bearerToken(req.Header.Get("Authorization"))
			if token == "" {
				writeError(w, http.StatusUnauthorized, "missing bearer token")
				return
			}
			claims, err := auth.ParseToken(token, r.cfg.JWTSecret)
			if err != nil {
				writeError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			if _, ok := allowed[claims.Role]; !ok {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}
			ctx := context.WithValue(req.Context(), currentUserKey{}, claims)
			next(w, req.WithContext(ctx))
		}
	}
}

func bearerToken(header string) string {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, prefix))
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func decodeJSON(w http.ResponseWriter, req *http.Request, dst any) bool {
	if err := json.NewDecoder(req.Body).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, req *http.Request) (int64, bool) {
	value := req.PathValue("id")
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrDuplicate):
		writeError(w, http.StatusConflict, "data already exists")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "data not found")
	case errors.Is(err, store.ErrInvalidReference):
		writeError(w, http.StatusBadRequest, "invalid or referenced data")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, store.ErrInvalidExamToken):
		writeError(w, http.StatusUnauthorized, "invalid exam token")
	case errors.Is(err, store.ErrExamNotOpen):
		writeError(w, http.StatusConflict, "exam is outside its schedule")
	case errors.Is(err, store.ErrExamHasNoQuestions):
		writeError(w, http.StatusConflict, "ujian belum memiliki soal")
	case errors.Is(err, store.ErrSessionClosed):
		writeError(w, http.StatusConflict, "exam session is closed")
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func cleanQuestion(input domain.Question) domain.Question {
	input.Text = strings.TrimSpace(input.Text)
	input.Answer = strings.TrimSpace(input.Answer)
	input.Type = domain.QuestionType(strings.TrimSpace(string(input.Type)))
	for index := range input.OptionDetails {
		input.OptionDetails[index].Label = strings.ToUpper(strings.TrimSpace(input.OptionDetails[index].Label))
		input.OptionDetails[index].Text = strings.TrimSpace(input.OptionDetails[index].Text)
	}
	for index := range input.Options {
		input.Options[index] = strings.TrimSpace(input.Options[index])
	}
	return input
}

func cleanExam(input domain.Exam) domain.Exam {
	input.Title = strings.TrimSpace(input.Title)
	input.Token = strings.TrimSpace(input.Token)
	if input.ViolationLimit == 0 {
		input.ViolationLimit = 3
	}
	if input.MaxAttempts == 0 {
		input.MaxAttempts = 1
	}
	if input.Status == "" {
		input.Status = domain.ExamScheduled
	}
	return input
}
