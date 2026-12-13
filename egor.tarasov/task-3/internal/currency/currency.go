package currency

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

const partsCount = 2

var ErrNoCurrencies = errors.New("no currencies in file")

type Rate float64

type Currency struct {
	NumCode  int    `json:"num_code"  xml:"NumCode"`
	CharCode string `json:"char_code" xml:"CharCode"`
	Value    Rate   `json:"value"     xml:"Value"`
}

type valCurs struct {
	Valutes []Currency `xml:"Valute"`
}

func ReadXML(path string) ([]Currency, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open input file: %w", err)
	}

	defer func() {
		_ = file.Close()
	}()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charsetReader

	var data valCurs

	err = decoder.Decode(&data)
	if err != nil {
		return nil, fmt.Errorf("decode xml: %w", err)
	}

	if len(data.Valutes) == 0 {
		return nil, ErrNoCurrencies
	}

	sort.Slice(data.Valutes, func(i, j int) bool {
		return data.Valutes[i].Value > data.Valutes[j].Value
	})

	return data.Valutes, nil
}

func charsetReader(label string, input io.Reader) (io.Reader, error) {
	if strings.ToLower(label) == "windows-1251" {
		return charmap.Windows1251.NewDecoder().Reader(input), nil
	}

	return input, nil
}

func (r *Rate) UnmarshalText(text []byte) error {
	str := string(text)

	parts := strings.Split(str, ",")
	if len(parts) == partsCount {
		str = parts[0] + "." + parts[1]
	}

	value, err := strconv.ParseFloat(str, 64)
	if err != nil {
		return fmt.Errorf("parse float: %w", err)
	}

	*r = Rate(value)

	return nil
}
