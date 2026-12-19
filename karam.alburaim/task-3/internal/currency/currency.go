package currency

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/htmlindex"
)

type Decimal float64

func (d *Decimal) UnmarshalText(text []byte) error {
	normalized := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")

	value, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return fmt.Errorf("invalid decimal %q: %w", text, err)
	}

	*d = Decimal(value)

	return nil
}

type Rate struct {
	NumCode  int     `json:"num_code"  xml:"NumCode"`
	CharCode string  `json:"char_code" xml:"CharCode"`
	Value    Decimal `json:"value"     xml:"Value"`
}

type valCurs struct {
	Rates []Rate `xml:"Valute"`
}

func ParseFile(path string) ([]Rate, error) {
	content, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("cannot read input file: %w", err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(content))
	decoder.CharsetReader = charsetReader

	var doc valCurs

	err = decoder.Decode(&doc)
	if err != nil {
		return nil, fmt.Errorf("cannot decode xml: %w", err)
	}

	return doc.Rates, nil
}

func SortByValueDesc(rates []Rate) {
	slices.SortStableFunc(rates, func(left, right Rate) int {
		return cmp.Compare(right.Value, left.Value)
	})
}

func charsetReader(label string, input io.Reader) (io.Reader, error) {
	encoding, err := htmlindex.Get(label)
	if err != nil {
		return nil, fmt.Errorf("unsupported charset %q: %w", label, err)
	}

	return encoding.NewDecoder().Reader(input), nil
}
