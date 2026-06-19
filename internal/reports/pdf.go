package reports

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"cbt-be/internal/domain"
)

func PDF(report domain.ScoreReport) ([]byte, error) {
	const rowsPerPage = 22
	pageCount := (len(report.Rows) + rowsPerPage - 1) / rowsPerPage
	if pageCount == 0 {
		pageCount = 1
	}
	objects := make([][]byte, 0, 3+pageCount*2)
	objects = append(objects, nil) // catalog
	objects = append(objects, nil) // pages
	objects = append(objects, []byte(`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>`))
	pageIDs := make([]int, pageCount)
	for page := 0; page < pageCount; page++ {
		contentID := len(objects) + 1
		start := page * rowsPerPage
		end := start + rowsPerPage
		if end > len(report.Rows) {
			end = len(report.Rows)
		}
		stream := pdfPage(report, report.Rows[start:end], page+1, pageCount)
		objects = append(objects, []byte(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream)))
		pageID := len(objects) + 1
		objects = append(objects, []byte(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 842 595] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>", contentID)))
		pageIDs[page] = pageID
	}
	var kids strings.Builder
	for _, id := range pageIDs {
		kids.WriteString(fmt.Sprintf("%d 0 R ", id))
	}
	objects[0] = []byte(`<< /Type /Catalog /Pages 2 0 R >>`)
	objects[1] = []byte(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids.String(), pageCount))

	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")
	offsets := make([]int, len(objects)+1)
	for index, object := range objects {
		offsets[index+1] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", index+1, object)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for index := 1; index <= len(objects); index++ {
		fmt.Fprintf(&out, "%010d 00000 n \n", offsets[index])
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF", len(objects)+1, xref)
	return out.Bytes(), nil
}

func pdfPage(report domain.ScoreReport, rows []domain.ScoreReportRow, page, pages int) string {
	var b strings.Builder
	pdfText(&b, 28, 568, 15, report.SchoolName)
	pdfText(&b, 28, 548, 13, report.Title)
	pdfText(&b, 28, 531, 8, "Dibuat: "+report.GeneratedAt.Format("02 Jan 2006 15:04")+fmt.Sprintf(" | Halaman %d/%d", page, pages))
	headers := []string{"No", "Nama siswa / NIS", "Ujian", "Mapel", "Kelas", "PG", "Essay", "Akhir", "Status", "Pelanggaran", "Warning", "Durasi"}
	x := []float64{28, 50, 170, 300, 365, 410, 445, 482, 522, 592, 672, 735}
	for i, header := range headers {
		pdfText(&b, x[i], 507, 7, header)
	}
	b.WriteString("0.2 w 28 501 m 814 501 l S\n")
	for index, item := range rows {
		y := float64(482 - index*20)
		final := "-"
		status := "Belum final"
		if item.IsFinal {
			final = formatScore(item.FinalScore)
			if item.Passed {
				status = "Lulus"
			} else {
				status = "Tidak lulus"
			}
		}
		values := []string{
			strconv.Itoa((page-1)*22 + index + 1), truncate(item.StudentName+" / "+item.StudentNIS, 28), truncate(item.ExamTitle, 27), truncate(item.SubjectName, 13), truncate(item.ClassName, 9),
			formatScore(item.ObjectiveScore), formatScore(item.EssayScore), final, status, strconv.Itoa(item.ViolationCount), strconv.Itoa(item.WarningCount), durationText(item.DurationSeconds),
		}
		for i, value := range values {
			pdfText(&b, x[i], y, 7, value)
		}
		b.WriteString(fmt.Sprintf("0.1 w 28 %.0f m 814 %.0f l S\n", y-5, y-5))
	}
	return b.String()
}

func pdfText(b *strings.Builder, x, y float64, size int, text string) {
	fmt.Fprintf(b, "BT /F1 %d Tf %.1f %.1f Td (%s) Tj ET\n", size, x, y, pdfEscape(text))
}

func pdfEscape(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch r {
		case '\\', '(', ')':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n', '\r', '\t':
			b.WriteByte(' ')
		default:
			if r >= 32 && r <= 126 {
				b.WriteRune(r)
			} else if r >= 160 && r <= 255 {
				b.WriteRune(r)
			} else {
				b.WriteByte('?')
			}
		}
	}
	return b.String()
}

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit-1]) + "..."
}
