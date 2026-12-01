package currency

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

const (
	directoryPermissions = 0o755
	filePermissions      = 0o600
	floatBitSize         = 64
)

var (
	errInvalidValue = errors.New("currency value must be finite")
	errExtraXML     = errors.New("unexpected content after ValCurs")
)

type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

type exchangeRates struct {
	XMLName    xml.Name   `xml:"ValCurs"`
	Currencies []Currency `xml:"Valute"`
}

func (item *Currency) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	var entry struct {
		NumCode  int    `xml:"NumCode"`
		CharCode string `xml:"CharCode"`
		Value    string `xml:"Value"`
	}

	if err := decoder.DecodeElement(&entry, &start); err != nil {
		return fmt.Errorf("decode currency: %w", err)
	}

	text := strings.ReplaceAll(strings.TrimSpace(entry.Value), ",", ".")

	value, err := strconv.ParseFloat(text, floatBitSize)
	if err != nil {
		return fmt.Errorf("parse value %q: %w", entry.Value, err)
	}

	if math.IsNaN(value) || math.IsInf(value, 0) {
		return errInvalidValue
	}

	*item = Currency{
		NumCode:  entry.NumCode,
		CharCode: entry.CharCode,
		Value:    value,
	}

	return nil
}

func Read(path string) ([]Currency, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read XML %q: %w", path, err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charset.NewReaderLabel

	var rates exchangeRates
	rates.Currencies = make([]Currency, 0)

	if err := decoder.Decode(&rates); err != nil {
		return nil, fmt.Errorf("decode XML %q: %w", path, err)
	}

	var extra struct{}

	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return nil, fmt.Errorf("validate XML %q: %w", path, err)
		}

		return nil, errExtraXML
	}

	return rates.Currencies, nil
}

func Sort(currencies []Currency) {
	sort.SliceStable(currencies, func(left, right int) bool {
		return currencies[left].Value > currencies[right].Value
	})
}

func Write(path string, currencies []Currency) error {
	data, err := json.MarshalIndent(currencies, "", "  ")
	if err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), directoryPermissions); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	if err := os.WriteFile(path, data, filePermissions); err != nil {
		return fmt.Errorf("write JSON %q: %w", path, err)
	}

	return nil
}
