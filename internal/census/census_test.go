package census

import (
	"archive/zip"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const realWorkbook = "../../downloads/japanese-foreign-country.xlsx"

func groupRow() row { return row{"E": "長期滞在者", "G": "永住者"} }

func headerRow() row {
	r := row{"D": "邦人数", "E": "男", "F": "女", "G": "男", "H": "女"}
	for _, age := range ageColumns {
		r[age.column] = age.header
	}
	return r
}

// dataRow returns a consistent row of 10 people, with changes applied on top.
func dataRow(changes row) row {
	r := row{"D": "10", "E": "1", "F": "2", "G": "3", "H": "4"}
	for _, age := range ageColumns {
		r[age.column] = "0"
	}
	r["I"] = "10"
	maps.Copy(r, changes)
	return r
}

func TestLoadRealWorkbook(t *testing.T) {
	got, err := Load(realWorkbook)
	if err != nil {
		t.Fatal(err)
	}
	if got.AsOf != "令和8年（2026年）10月１日現在" || got.World.Total != 1254775 {
		t.Errorf("AsOf = %q, World.Total = %d", got.AsOf, got.World.Total)
	}
	countries := 0
	for _, region := range got.Regions {
		countries += len(region.Countries)
	}
	if len(got.Regions) != 9 || countries != 213 {
		t.Errorf("got %d regions and %d countries, want 9 and 213", len(got.Regions), countries)
	}
	india := got.Regions[0].Countries[0]
	if got.Regions[0].Name != "アジア" || india.Name != "インド" || india.Total != 9477 {
		t.Errorf("first country = %s/%s %d", got.Regions[0].Name, india.Name, india.Total)
	}
	if want := (GenderCount{"女性", 2799, 308}); india.Genders[1] != want {
		t.Errorf("India female = %+v, want %+v", india.Genders[1], want)
	}
	if want := (AgeCount{"40～49歳", 2627}); india.Ages[4] != want {
		t.Errorf("India 40s = %+v, want %+v", india.Ages[4], want)
	}
}

func TestParse(t *testing.T) {
	got, err := parse([]row{
		groupRow(), headerRow(),
		dataRow(row{"A": "総計"}),
		dataRow(row{"A": "Ⅰ　アジア"}),
		dataRow(row{"B": "インド"}),
		dataRow(row{"A": "Ⅰ　アジア", "B": "インド", "C": "在インド大使館"}),
		{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Regions) != 1 || len(got.Regions[0].Countries) != 1 || got.World.Name != worldName {
		t.Errorf("unexpected result: %+v", got)
	}
}

func TestParseErrors(t *testing.T) {
	world, region := dataRow(row{"A": "総計"}), dataRow(row{"A": "Ⅰ　アジア"})
	badHeader := headerRow()
	badHeader["I"] = "unexpected"
	tests := []struct {
		name string
		rows []row
		want string
	}{
		{"empty", nil, "no data rows"},
		{"group header", []row{{}, headerRow(), world}, "group header"},
		{"header", []row{groupRow(), badHeader, world}, "column I: header"},
		{"not a number", []row{groupRow(), headerRow(), dataRow(row{"A": "総計", "D": "x"})}, "column D"},
		{"negative", []row{groupRow(), headerRow(), dataRow(row{"A": "総計", "D": "-1"})}, "negative"},
		{"inconsistent total", []row{groupRow(), headerRow(), dataRow(row{"A": "総計", "D": "11"})}, "ages add up to 10"},
		{"no region", []row{groupRow(), headerRow(), world, dataRow(row{"B": "インド"})}, "before any region"},
		{"missing country", []row{groupRow(), headerRow(), world, region}, "countries add up to 0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parse(tt.rows)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func writeWorkbook(t *testing.T, parts map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "book.xlsx")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	archive := zip.NewWriter(file)
	for name, content := range parts {
		part, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func sheetXML(rows ...row) string {
	var b strings.Builder
	b.WriteString("<worksheet><sheetData>")
	for i, r := range rows {
		b.WriteString("<row>")
		for column, value := range r {
			fmt.Fprintf(&b, `<c r="%s%d"><v>%s</v></c>`, column, i+1, value)
		}
		b.WriteString("</row>")
	}
	b.WriteString("</sheetData></worksheet>")
	return b.String()
}

func TestLoadErrors(t *testing.T) {
	const noStrings = "<sst></sst>"
	valid := sheetXML(groupRow(), headerRow(), dataRow(row{"A": "総計"}), dataRow(row{"A": "Ⅰ　アジア"}), dataRow(row{"B": "インド"}))
	tests := []struct {
		name  string
		parts map[string]string
		want  string
	}{
		{"no strings", map[string]string{}, "read cover sheet"},
		{"bad xml", map[string]string{sharedStringsPath: "<sst>"}, "decode xl/sharedStrings.xml"},
		{"no data sheet", map[string]string{sharedStringsPath: noStrings, coverSheetPath: sheetXML()}, "read data sheet"},
		{"no rows", map[string]string{sharedStringsPath: noStrings, coverSheetPath: sheetXML(), dataSheetPath: sheetXML()}, "parse data sheet"},
		{"no date", map[string]string{sharedStringsPath: noStrings, coverSheetPath: sheetXML(), dataSheetPath: valid}, "survey date"},
		{"bad string index", map[string]string{sharedStringsPath: noStrings, coverSheetPath: `<worksheet><sheetData><row><c r="A1" t="s"><v>5</v></c></row></sheetData></worksheet>`}, "shared string index"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeWorkbook(t, tt.parts))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
	t.Run("missing file", func(t *testing.T) {
		if _, err := Load(filepath.Join(t.TempDir(), "none.xlsx")); err == nil {
			t.Error("want an error")
		}
	})
}

func TestRichTextIgnoresPhoneticGuide(t *testing.T) {
	path := writeWorkbook(t, map[string]string{
		sharedStringsPath: `<sst><si><r><t>邦人</t></r><r><t>数</t></r><rPh><t>ホウジンスウ</t></rPh></si></sst>`,
		coverSheetPath:    `<worksheet><sheetData><row><c r="A1" t="s"><v>0</v></c></row></sheetData></worksheet>`,
	})
	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	rows, err := readRows(&archive.Reader, coverSheetPath)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0]["A"] != "邦人数" {
		t.Errorf("text = %q", rows[0]["A"])
	}
}
