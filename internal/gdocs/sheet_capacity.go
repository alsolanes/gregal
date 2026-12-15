package gdocs

import (
	"errors"
	"fmt"

	"github.com/xuri/excelize/v2"
)

// excelize stores consecutive rows and consecutive cells up to the last
// column in each row. Count the footprint it will actually materialise
// instead of either counting records or charging a full rectangular area.
const maxExcelSlots = 1200000

type sheetCapacity struct {
	columns map[int]int
	rows    int
	cells   int
	last    string
}

func (s *sheetCapacity) note(col, row int, coord string) error {
	if col < 0 || row < 1 || col > 16384 || row > 1048576 {
		return errors.New("invalid worksheet dimensions")
	}
	if s.columns == nil {
		s.columns = make(map[int]int)
	}
	if col > s.columns[row] {
		s.cells += col - s.columns[row]
		s.columns[row] = col
	}
	if row > s.rows {
		s.rows = row
		s.last = coord
	}
	return nil
}

func (s *sheetCapacity) take(remaining *int) error {
	*remaining -= s.cells + s.rows
	if *remaining < 0 {
		return errors.New("workbook would allocate too many empty rows or columns, move data closer to A1")
	}
	return nil
}

func capacityOf(b Block, visual bool, remaining *int) (string, error) {
	var space sheetCapacity
	cell := func(key string) error {
		c, r, e := excelize.CellNameToCoordinates(key)
		if e != nil {
			return e
		}
		return space.note(c, r, key)
	}
	for key := range b.Cells {
		if e := cell(key); e != nil {
			return "", e
		}
	}
	if visual {
		for key := range b.Formats {
			if e := cell(key); e != nil {
				return "", e
			}
		}
	}
	if e := space.take(remaining); e != nil {
		return "", fmt.Errorf("sheet %q: %w", b.Name, e)
	}
	return space.last, nil
}
