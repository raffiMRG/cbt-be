package reports

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	"cbt-be/internal/domain"
)

type cell struct {
	value string
	num   bool
	style int
}

func XLSX(report domain.ScoreReport) ([]byte, error) {
	sheets := []struct {
		name string
		rows [][]cell
	}{
		{"Rekap Nilai", scoreRows(report)},
	}
	if len(report.Violations) > 0 {
		sheets = append(sheets, struct {
			name string
			rows [][]cell
		}{"Detail Pelanggaran", violationRows(report)})
	}
	if len(report.Answers) > 0 {
		sheets = append(sheets, struct {
			name string
			rows [][]cell
		}{"Detail Jawaban", answerRows(report)})
	}

	var output bytes.Buffer
	zw := zip.NewWriter(&output)
	files := map[string]string{
		"[Content_Types].xml":        contentTypes(len(sheets)),
		"_rels/.rels":                `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml":            workbookXML(sheets),
		"xl/_rels/workbook.xml.rels": workbookRels(len(sheets)),
		"xl/styles.xml":              stylesXML,
	}
	for index, sheet := range sheets {
		files[fmt.Sprintf("xl/worksheets/sheet%d.xml", index+1)] = sheetXML(sheet.rows)
	}
	for name, content := range files {
		writer, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := writer.Write([]byte(content)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func scoreRows(report domain.ScoreReport) [][]cell {
	rows := [][]cell{
		{{report.SchoolName, false, 2}}, {{report.Title, false, 2}}, {{"Dibuat", false, 1}, {report.GeneratedAt.Format("02 Jan 2006 15:04"), false, 0}}, {},
		{{"No", false, 1}, {"Ujian", false, 1}, {"Mata Pelajaran", false, 1}, {"Kelas", false, 1}, {"Guru", false, 1}, {"Jadwal", false, 1}, {"Nama Siswa", false, 1}, {"NIS", false, 1}, {"PG", false, 1}, {"Essay", false, 1}, {"Nilai Akhir", false, 1}, {"Status Nilai", false, 1}, {"Kelulusan", false, 1}, {"Pelanggaran", false, 1}, {"Warning", false, 1}, {"Durasi", false, 1}},
	}
	for index, item := range report.Rows {
		final := "-"
		if item.IsFinal {
			final = formatScore(item.FinalScore)
		}
		passed := "Belum final"
		if item.IsFinal && item.Passed {
			passed = "Lulus"
		} else if item.IsFinal {
			passed = "Tidak lulus"
		}
		rows = append(rows, []cell{
			{strconv.Itoa(index + 1), true, 0}, {item.ExamTitle, false, 0}, {item.SubjectName, false, 0}, {item.ClassName, false, 0}, {item.TeacherName, false, 0},
			{item.StartsAt.Format("02 Jan 2006 15:04") + " - " + item.EndsAt.Format("15:04"), false, 0}, {item.StudentName, false, 0}, {item.StudentNIS, false, 0},
			{formatScore(item.ObjectiveScore), true, 0}, {formatScore(item.EssayScore), true, 0}, {final, item.IsFinal, 0}, {map[bool]string{true: "Final", false: "Menunggu koreksi"}[item.IsFinal], false, 0},
			{passed, false, 0}, {strconv.Itoa(item.ViolationCount), true, 0}, {strconv.Itoa(item.WarningCount), true, 0}, {durationText(item.DurationSeconds), false, 0},
		})
	}
	return rows
}

func violationRows(report domain.ScoreReport) [][]cell {
	rows := [][]cell{{{"No", false, 1}, {"Ujian", false, 1}, {"Nama Siswa", false, 1}, {"NIS", false, 1}, {"Jenis", false, 1}, {"Keterangan", false, 1}, {"Waktu", false, 1}}}
	for index, item := range report.Violations {
		rows = append(rows, []cell{{strconv.Itoa(index + 1), true, 0}, {item.ExamTitle, false, 0}, {item.StudentName, false, 0}, {item.StudentNIS, false, 0}, {item.Type, false, 0}, {item.Message, false, 0}, {item.CreatedAt.Format("02 Jan 2006 15:04:05"), false, 0}})
	}
	return rows
}

func answerRows(report domain.ScoreReport) [][]cell {
	rows := [][]cell{{{"No", false, 1}, {"Ujian", false, 1}, {"Nama Siswa", false, 1}, {"NIS", false, 1}, {"Tipe", false, 1}, {"Soal", false, 1}, {"Jawaban", false, 1}, {"Ragu-ragu", false, 1}}}
	for index, item := range report.Answers {
		rows = append(rows, []cell{{strconv.Itoa(index + 1), true, 0}, {item.ExamTitle, false, 0}, {item.StudentName, false, 0}, {item.StudentNIS, false, 0}, {item.Type, false, 0}, {item.Question, false, 0}, {item.Answer, false, 0}, {map[bool]string{true: "Ya", false: "Tidak"}[item.IsDoubtful], false, 0}})
	}
	return rows
}

func sheetXML(rows [][]cell) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView workbookViewId="0"/></sheetViews><sheetFormatPr defaultRowHeight="15"/><sheetData>`)
	for rowIndex, row := range rows {
		b.WriteString(`<row r="` + strconv.Itoa(rowIndex+1) + `">`)
		for columnIndex, item := range row {
			ref := columnName(columnIndex+1) + strconv.Itoa(rowIndex+1)
			style := ""
			if item.style > 0 {
				style = ` s="` + strconv.Itoa(item.style) + `"`
			}
			if item.num && item.value != "-" {
				b.WriteString(`<c r="` + ref + `"` + style + `><v>` + item.value + `</v></c>`)
			} else {
				b.WriteString(`<c r="` + ref + `" t="inlineStr"` + style + `><is><t xml:space="preserve">` + xmlEscape(item.value) + `</t></is></c>`)
			}
		}
		b.WriteString(`</row>`)
	}
	b.WriteString(`</sheetData><autoFilter ref="A5:P5"/><pageMargins left="0.3" right="0.3" top="0.5" bottom="0.5" header="0.2" footer="0.2"/></worksheet>`)
	return b.String()
}

func workbookXML(sheets []struct {
	name string
	rows [][]cell
}) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`)
	for index, sheet := range sheets {
		b.WriteString(`<sheet name="` + xmlEscape(sheet.name) + `" sheetId="` + strconv.Itoa(index+1) + `" r:id="rId` + strconv.Itoa(index+1) + `"/>`)
	}
	b.WriteString(`</sheets></workbook>`)
	return b.String()
}
func workbookRels(count int) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for i := 1; i <= count; i++ {
		b.WriteString(`<Relationship Id="rId` + strconv.Itoa(i) + `" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet` + strconv.Itoa(i) + `.xml"/>`)
	}
	b.WriteString(`<Relationship Id="rId` + strconv.Itoa(count+1) + `" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`)
	return b.String()
}
func contentTypes(count int) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>`)
	for i := 1; i <= count; i++ {
		b.WriteString(`<Override PartName="/xl/worksheets/sheet` + strconv.Itoa(i) + `.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`)
	}
	b.WriteString(`</Types>`)
	return b.String()
}
func xmlEscape(value string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(value))
	return b.String()
}
func columnName(column int) string {
	name := ""
	for column > 0 {
		column--
		name = string(rune('A'+column%26)) + name
		column /= 26
	}
	return name
}
func formatScore(value float64) string { return strconv.FormatFloat(value, 'f', 2, 64) }
func durationText(seconds int64) string {
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds%3600/60, seconds%60)
}

const stylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><fonts count="3"><font><sz val="10"/><name val="Arial"/></font><font><b/><color rgb="FFFFFFFF"/><sz val="10"/><name val="Arial"/></font><font><b/><sz val="15"/><name val="Arial"/></font></fonts><fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FF0F766E"/><bgColor indexed="64"/></patternFill></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="3"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="2" borderId="0" xfId="0" applyFont="1" applyFill="1"/><xf numFmtId="0" fontId="2" fillId="0" borderId="0" xfId="0" applyFont="1"/></cellXfs></styleSheet>`
