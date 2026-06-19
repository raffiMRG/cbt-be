package reports

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
	"time"

	"cbt-be/internal/domain"
)

func sampleReport(count int) domain.ScoreReport {
	report := domain.ScoreReport{SchoolName: "SMK NUSA BANGSA", Title: "Laporan Nilai Ujian", GeneratedAt: time.Date(2026, 6, 18, 10, 0, 0, 0, time.Local)}
	for index := 0; index < count; index++ {
		report.Rows = append(report.Rows, domain.ScoreReportRow{ExamTitle: "Ujian Matematika", SubjectName: "Matematika", ClassName: "IX-A", TeacherName: "Budi", StudentName: "Siswa", StudentNIS: "2026001", ObjectiveScore: 80, EssayScore: 90, FinalScore: 84, IsFinal: true, Passed: true, PassingScore: 75, DurationSeconds: 3600})
	}
	report.Violations = []domain.ScoreReportViolation{{ExamTitle: "Ujian Matematika", StudentName: "Siswa", StudentNIS: "2026001", Type: "focus_lost", Message: "Fokus hilang", CreatedAt: report.GeneratedAt}}
	report.Answers = []domain.ScoreReportAnswer{{ExamTitle: "Ujian Matematika", StudentName: "Siswa", StudentNIS: "2026001", Type: "essay", Question: "Jelaskan", Answer: "Jawaban"}}
	return report
}

func TestXLSXContainsRequiredSheets(t *testing.T) {
	data, err := XLSX(sampleReport(300))
	if err != nil {
		t.Fatal(err)
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("invalid xlsx zip: %v", err)
	}
	var workbook string
	for _, file := range reader.File {
		if file.Name == "xl/workbook.xml" {
			r, _ := file.Open()
			content, _ := io.ReadAll(r)
			_ = r.Close()
			workbook = string(content)
		}
	}
	for _, name := range []string{"Rekap Nilai", "Detail Pelanggaran", "Detail Jawaban"} {
		if !strings.Contains(workbook, name) {
			t.Fatalf("sheet %q missing", name)
		}
	}
}

func TestPDFHasMultiplePagesForLargeReport(t *testing.T) {
	data, err := PDF(sampleReport(60))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-1.4")) {
		t.Fatal("invalid pdf header")
	}
	if bytes.Count(data, []byte("/Type /Page ")) < 3 {
		t.Fatal("expected at least three pages")
	}
	if !bytes.HasSuffix(data, []byte("%%EOF")) {
		t.Fatal("invalid pdf trailer")
	}
}
