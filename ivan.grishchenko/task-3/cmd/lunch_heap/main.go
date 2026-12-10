package main

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	asciiMaxByte         byte        = 0x80
	cp1251CyrStart       byte        = 0xC0
	cp1251LowerStart     byte        = 0xF0
	cp1251UpperYoByte    byte        = 0xA8
	cp1251LowerYoByte    byte        = 0xB8
	cp1251NumSignByte    byte        = 0xB9
	unicodeCyrUpperStart int         = 0x0410
	unicodeCyrLowerStart int         = 0x0440
	floatBitSize         int         = 64
	dirPerm              os.FileMode = 0o750
	filePerm             os.FileMode = 0o600
)

var (
	errUnsupportedCharset = errors.New("unsupported charset")
	errMissingConfigPaths = errors.New("input-file and output-file must be set")
)

type Config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

type ValCurs struct {
	Valutes []Valute `xml:"Valute"`
}

type Valute struct {
	NumCode  string `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    string `xml:"Value"`
}

type OutputCurrency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func decodeCP1251Byte(rawByte byte) rune {
	switch {
	case rawByte < asciiMaxByte:
		return rune(rawByte)
	case rawByte >= cp1251CyrStart && rawByte < cp1251LowerStart:
		return rune(unicodeCyrUpperStart + int(rawByte-cp1251CyrStart))
	case rawByte >= cp1251LowerStart:
		return rune(unicodeCyrLowerStart + int(rawByte-cp1251LowerStart))
	case rawByte == cp1251UpperYoByte:
		return 'Ё'
	case rawByte == cp1251LowerYoByte:
		return 'ё'
	case rawByte == cp1251NumSignByte:
		return '№'
	default:
		return rune(rawByte)
	}
}

func singleBCR(charset string, input io.Reader) (io.Reader, error) {
	if strings.EqualFold(charset, "utf-8") || strings.EqualFold(charset, "utf8") {
		return input, nil
	}

	if !strings.EqualFold(charset, "windows-1251") && !strings.EqualFold(charset, "cp1251") {
		return nil, fmt.Errorf("%w: %s", errUnsupportedCharset, charset)
	}

	raw, err := io.ReadAll(input)
	if err != nil {
		return nil, fmt.Errorf("read charset input: %w", err)
	}

	runes := make([]rune, len(raw))
	for idx, rawByte := range raw {
		runes[idx] = decodeCP1251Byte(rawByte)
	}

	return strings.NewReader(string(runes)), nil
}

func loadConfig(path string) (Config, error) {
	var cfg Config

	cfgBytes, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}

	if err := yaml.Unmarshal(cfgBytes, &cfg); err != nil {
		return cfg, fmt.Errorf("parse yaml config: %w", err)
	}

	if cfg.InputFile == "" || cfg.OutputFile == "" {
		return cfg, errMissingConfigPaths
	}

	return cfg, nil
}

func parseValCurs(path string) (valCurs ValCurs, err error) {
	xmlFile, err := os.Open(path)
	if err != nil {
		return valCurs, fmt.Errorf("open xml file: %w", err)
	}

	defer func() {
		if closeErr := xmlFile.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close xml file: %w", closeErr)
		}
	}()

	decoder := xml.NewDecoder(xmlFile)
	decoder.CharsetReader = singleBCR

	if err := decoder.Decode(&valCurs); err != nil {
		return valCurs, fmt.Errorf("decode xml: %w", err)
	}

	return valCurs, nil
}

func parseValute(item Valute) (OutputCurrency, error) {
	var numCode int

	trimmedNum := strings.TrimSpace(item.NumCode)
	if trimmedNum != "" {
		parsedNum, err := strconv.Atoi(trimmedNum)
		if err != nil {
			return OutputCurrency{}, fmt.Errorf("parse num_code %q: %w", trimmedNum, err)
		}

		numCode = parsedNum
	}

	normalizedVal := strings.ReplaceAll(strings.TrimSpace(item.Value), ",", ".")
	valFloat, err := strconv.ParseFloat(normalizedVal, floatBitSize)
	if err != nil {
		return OutputCurrency{}, fmt.Errorf("parse value %q: %w", normalizedVal, err)
	}

	return OutputCurrency{
		NumCode:  numCode,
		CharCode: strings.TrimSpace(item.CharCode),
		Value:    valFloat,
	}, nil
}

func convertCurrencies(valutes []Valute) ([]OutputCurrency, error) {
	result := make([]OutputCurrency, 0, len(valutes))

	for _, item := range valutes {
		currency, err := parseValute(item)
		if err != nil {
			return nil, err
		}

		result = append(result, currency)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Value > result[j].Value
	})

	return result, nil
}

func writeJSONOutput(path string, currencies []OutputCurrency) error {
	outDir := filepath.Dir(path)
	if outDir != "" && outDir != "." {
		if err := os.MkdirAll(outDir, dirPerm); err != nil {
			return fmt.Errorf("create output dir: %w", err)
		}
	}

	jsonBytes, err := json.MarshalIndent(currencies, "", "    ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}

	jsonBytes = append(jsonBytes, '\n')

	if err := os.WriteFile(path, jsonBytes, filePerm); err != nil {
		return fmt.Errorf("write output file: %w", err)
	}

	return nil
}

func run() error {
	cfgPath := flag.String("config", "config.yaml", "путь до файла конфигурации")
	flag.Parse()

	cfg, err := loadConfig(*cfgPath)
	if err != nil {
		return err
	}

	valCurs, err := parseValCurs(cfg.InputFile)
	if err != nil {
		return err
	}

	result, err := convertCurrencies(valCurs.Valutes)
	if err != nil {
		return err
	}

	if err := writeJSONOutput(cfg.OutputFile, result); err != nil {
		return err
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		panic(err)
	}
}
