package address

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

const (
	Prefix   = "GW"
	MinWidth = 6
)

var (
	ErrEmptyAddress   = errors.New("address is empty")
	ErrInvalidAddress = errors.New("address must contain exactly two coordinates")
	ErrOutOfBounds    = errors.New("address is outside the world")
)

type Tile struct {
	Column int `json:"column"`
	Row    int `json:"row"`
}

func Format(tile Tile) string {
	return fmt.Sprintf("%s-%0*d-%0*d", Prefix, MinWidth, tile.Column, MinWidth, tile.Row)
}

func Parse(raw string) (Tile, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Tile{}, ErrEmptyAddress
	}

	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return !unicode.IsDigit(r)
	})
	coordinates := make([]int, 0, 2)
	for _, part := range parts {
		if part == "" {
			continue
		}

		value, err := strconv.Atoi(part)
		if err != nil {
			return Tile{}, ErrInvalidAddress
		}
		coordinates = append(coordinates, value)
	}

	if len(coordinates) != 2 {
		return Tile{}, ErrInvalidAddress
	}

	return Tile{Column: coordinates[0], Row: coordinates[1]}, nil
}

func Validate(tile Tile, columns int, rows int) error {
	if columns <= 0 || rows <= 0 {
		return fmt.Errorf("invalid world bounds %dx%d", columns, rows)
	}
	if tile.Column < 0 || tile.Column >= columns || tile.Row < 0 || tile.Row >= rows {
		return ErrOutOfBounds
	}
	return nil
}

func Clamp(tile Tile, columns int, rows int) Tile {
	if columns <= 0 || rows <= 0 {
		return Tile{}
	}

	return Tile{
		Column: max(0, min(columns-1, tile.Column)),
		Row:    max(0, min(rows-1, tile.Row)),
	}
}
