// Package census reads the Japanese Ministry of Foreign Affairs survey of
// Japanese nationals living overseas.
package census

import (
	"archive/zip"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	coverSheetPath = "xl/worksheets/sheet1.xml"
	dataSheetPath  = "xl/worksheets/sheet2.xml"

	regionColumn  = "A"
	countryColumn = "B"
	missionColumn = "C"
	totalColumn   = "D"

	worldLabel = "総計"
	worldName  = "世界全体"
	asOfSuffix = "現在"
)

// AgeCount is the number of people in one age group.
type AgeCount struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// GenderCount is the number of people of one gender, split by residency.
type GenderCount struct {
	Label     string `json:"label"`
	LongTerm  int    `json:"longTerm"`
	Permanent int    `json:"permanent"`
}

// Area holds the figures for the world, or for one country or territory.
// The survey publishes age and gender separately, never cross-tabulated.
type Area struct {
	Name    string        `json:"name"`
	Total   int           `json:"total"`
	Ages    []AgeCount    `json:"ages"`
	Genders []GenderCount `json:"genders"`
}

// Region groups countries in the order the survey lists them.
type Region struct {
	Name      string `json:"name"`
	Countries []Area `json:"countries"`
}

// Census is the complete survey.
type Census struct {
	AsOf    string   `json:"asOf"`
	World   Area     `json:"world"`
	Regions []Region `json:"regions"`
}

type ageColumn struct{ column, header string }

var ageColumns = []ageColumn{
	{"I", "0～9歳"},
	{"J", "10～19歳"},
	{"K", "20～29歳"},
	{"L", "30～39歳"},
	{"M", "40～49歳"},
	{"N", "50～59歳"},
	{"O", "60～69歳"},
	{"P", "70～79歳"},
	{"Q", "80～89歳"},
	{"R", "90～99歳"},
	{"S", "100歳以上"},
	{"T", "生年月日未登録"},
}

// Load reads and validates the survey workbook at path.
func Load(path string) (*Census, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("open workbook %q: %w", path, err)
	}
	// The workbook is only read, so a close failure cannot lose data.
	defer archive.Close()

	cover, err := readRows(&archive.Reader, coverSheetPath)
	if err != nil {
		return nil, fmt.Errorf("read cover sheet: %w", err)
	}
	data, err := readRows(&archive.Reader, dataSheetPath)
	if err != nil {
		return nil, fmt.Errorf("read data sheet: %w", err)
	}
	result, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse data sheet: %w", err)
	}
	if result.AsOf, err = findAsOf(cover); err != nil {
		return nil, err
	}
	return result, nil
}

func findAsOf(rows []row) (string, error) {
	for _, r := range rows {
		if strings.HasSuffix(r["A"], asOfSuffix) {
			return r["A"], nil
		}
	}
	return "", errors.New("survey date not found on cover sheet")
}

func parse(rows []row) (*Census, error) {
	const headerRows = 2
	if len(rows) <= headerRows {
		return nil, errors.New("no data rows")
	}
	if err := checkHeaders(rows[0], rows[1]); err != nil {
		return nil, err
	}

	result := &Census{Regions: []Region{}}
	countriesTotal := 0
	for _, r := range rows[headerRows:] {
		// Rows with a mission are the breakdown of the country row above them.
		if r[missionColumn] != "" {
			continue
		}
		name := r[countryColumn]
		if name == "" {
			name = r[regionColumn]
		}
		if name == "" {
			continue
		}
		area, err := parseArea(name, r)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		switch {
		case name == worldLabel:
			area.Name = worldName
			result.World = area
		case r[countryColumn] == "":
			result.Regions = append(result.Regions, Region{Name: regionName(name), Countries: []Area{}})
		case len(result.Regions) == 0:
			return nil, fmt.Errorf("%s: country listed before any region", name)
		default:
			region := &result.Regions[len(result.Regions)-1]
			region.Countries = append(region.Countries, area)
			countriesTotal += area.Total
		}
	}
	if countriesTotal != result.World.Total {
		return nil, fmt.Errorf("countries add up to %d, want world total %d", countriesTotal, result.World.Total)
	}
	return result, nil
}

func checkHeaders(groups, headers row) error {
	for column, want := range map[string]string{"E": "長期滞在者", "G": "永住者"} {
		if groups[column] != want {
			return fmt.Errorf("column %s: group header is %q, want %q", column, groups[column], want)
		}
	}
	expected := map[string]string{totalColumn: "邦人数", "E": "男", "F": "女", "G": "男", "H": "女"}
	for _, age := range ageColumns {
		expected[age.column] = age.header
	}
	for column, want := range expected {
		if headers[column] != want {
			return fmt.Errorf("column %s: header is %q, want %q", column, headers[column], want)
		}
	}
	return nil
}

// regionName drops the numbering, for example "Ⅰ　アジア" becomes "アジア".
func regionName(label string) string {
	fields := strings.Fields(label)
	return fields[len(fields)-1]
}

func parseArea(name string, r row) (Area, error) {
	counts := make(map[string]int)
	columns := []string{totalColumn, "E", "F", "G", "H"}
	for _, age := range ageColumns {
		columns = append(columns, age.column)
	}
	for _, column := range columns {
		count, err := strconv.Atoi(r[column])
		if err != nil {
			return Area{}, fmt.Errorf("column %s: %w", column, err)
		}
		if count < 0 {
			return Area{}, fmt.Errorf("column %s: negative count %d", column, count)
		}
		counts[column] = count
	}

	area := Area{
		Name:  name,
		Total: counts[totalColumn],
		Genders: []GenderCount{
			{Label: "男性", LongTerm: counts["E"], Permanent: counts["G"]},
			{Label: "女性", LongTerm: counts["F"], Permanent: counts["H"]},
		},
	}
	ageTotal := 0
	for _, age := range ageColumns {
		area.Ages = append(area.Ages, AgeCount{Label: age.header, Count: counts[age.column]})
		ageTotal += counts[age.column]
	}
	genderTotal := counts["E"] + counts["F"] + counts["G"] + counts["H"]
	if ageTotal != area.Total || genderTotal != area.Total {
		return Area{}, fmt.Errorf("total is %d, but ages add up to %d and genders to %d", area.Total, ageTotal, genderTotal)
	}
	return area, nil
}
