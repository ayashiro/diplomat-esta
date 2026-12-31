package census

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

const sharedStringsPath = "xl/sharedStrings.xml"

// row maps a column letter to the cell text.
type row map[string]string

// richText holds cell text. Phonetic guides (rPh) are deliberately not mapped,
// because they would otherwise be appended to the Japanese names.
type richText struct {
	Text string `xml:"t"`
	Runs []struct {
		Text string `xml:"t"`
	} `xml:"r"`
}

func (t richText) String() string {
	var b strings.Builder
	b.WriteString(t.Text)
	for _, run := range t.Runs {
		b.WriteString(run.Text)
	}
	return b.String()
}

type sharedStrings struct {
	Items []richText `xml:"si"`
}

type worksheet struct {
	Rows []struct {
		Cells []struct {
			Ref   string `xml:"r,attr"`
			Type  string `xml:"t,attr"`
			Value string `xml:"v"`
		} `xml:"c"`
	} `xml:"sheetData>row"`
}

func decodePart(archive *zip.Reader, name string, target any) error {
	file, err := archive.Open(name)
	if err != nil {
		return fmt.Errorf("open workbook part: %w", err)
	}
	// The part is only read, so a close failure cannot lose data.
	defer file.Close()
	if err := xml.NewDecoder(file).Decode(target); err != nil {
		return fmt.Errorf("decode %s: %w", name, err)
	}
	return nil
}

func readRows(archive *zip.Reader, sheetPath string) ([]row, error) {
	var shared sharedStrings
	if err := decodePart(archive, sharedStringsPath, &shared); err != nil {
		return nil, err
	}
	var sheet worksheet
	if err := decodePart(archive, sheetPath, &sheet); err != nil {
		return nil, err
	}
	rows := make([]row, 0, len(sheet.Rows))
	for _, sheetRow := range sheet.Rows {
		cells := make(row, len(sheetRow.Cells))
		for _, cell := range sheetRow.Cells {
			value := cell.Value
			if cell.Type == "s" {
				index, err := strconv.Atoi(value)
				if err != nil || index < 0 || index >= len(shared.Items) {
					return nil, fmt.Errorf("cell %s: invalid shared string index %q", cell.Ref, value)
				}
				value = shared.Items[index].String()
			}
			cells[strings.TrimRight(cell.Ref, "0123456789")] = strings.TrimSpace(value)
		}
		rows = append(rows, cells)
	}
	return rows, nil
}
