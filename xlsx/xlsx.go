// Package xlsx reads the cell values of a spreadsheet, using the values cached
// for formulas.
package xlsx

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"path"
	"strconv"
	"strings"
)

// Sheet maps a row number and column letters to the cell's text.
type Sheet struct {
	Name string
	Rows map[int]map[string]string
}

func (s Sheet) Cell(row int, column string) string { return s.Rows[row][column] }

// Number reads a numeric cell; ok is false for text, errors and blanks.
func (s Sheet) Number(row int, column string) (float64, bool) {
	n, err := strconv.ParseFloat(s.Cell(row, column), 64)
	return n, err == nil
}

type richText struct {
	T    []string `xml:"t"`
	Runs []string `xml:"r>t"`
}

// Open returns the sheets of the workbook in order.
func Open(file string) ([]Sheet, error) {
	z, err := zip.OpenReader(file)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	read := func(name string, into any) error {
		f, err := z.Open(name)
		if err != nil {
			return fmt.Errorf("xlsx: %s: %w", name, err)
		}
		defer f.Close()
		return xml.NewDecoder(f).Decode(into)
	}

	var workbook struct {
		Sheets []struct {
			Name string `xml:"name,attr"`
			ID   string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	var rels struct {
		Items []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	var shared struct {
		Items []richText `xml:"si"`
	}
	if err := read("xl/workbook.xml", &workbook); err != nil {
		return nil, err
	}
	if err := read("xl/_rels/workbook.xml.rels", &rels); err != nil {
		return nil, err
	}
	// A workbook without text has no shared strings.
	_ = read("xl/sharedStrings.xml", &shared)

	targets := map[string]string{}
	for _, r := range rels.Items {
		target := strings.TrimPrefix(r.Target, "/")
		if !strings.HasPrefix(target, "xl/") {
			target = path.Join("xl", target)
		}
		targets[r.ID] = target
	}
	var out []Sheet
	for _, s := range workbook.Sheets {
		var data struct {
			Cells []struct {
				Ref   string `xml:"r,attr"`
				Type  string `xml:"t,attr"`
				Value string `xml:"v"`
			} `xml:"sheetData>row>c"`
		}
		if err := read(targets[s.ID], &data); err != nil {
			return nil, err
		}
		sheet := Sheet{Name: s.Name, Rows: map[int]map[string]string{}}
		for _, c := range data.Cells {
			value := c.Value
			if c.Type == "s" {
				i, err := strconv.Atoi(value)
				if err != nil || i >= len(shared.Items) {
					continue
				}
				value = strings.Join(append(shared.Items[i].T, shared.Items[i].Runs...), "")
			}
			if value == "" || c.Type == "e" {
				continue
			}
			column := strings.TrimRight(c.Ref, "0123456789")
			row, _ := strconv.Atoi(c.Ref[len(column):])
			if sheet.Rows[row] == nil {
				sheet.Rows[row] = map[string]string{}
			}
			sheet.Rows[row][column] = value
		}
		out = append(out, sheet)
	}
	return out, nil
}
