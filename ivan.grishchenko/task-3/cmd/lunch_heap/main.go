package main

import (
	"encoding/json"
	"encoding/xml"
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

func singleBCR(charset string, input io.Reader) (io.Reader, error) {
	if strings.EqualFold(charset, "utf-8") || strings.EqualFold(charset, "utf8") {
		return input, nil
	}
	if !strings.EqualFold(charset, "windows-1251") && !strings.EqualFold(charset, "cp1251") {
		return nil, fmt.Errorf("неподдерживаемая кодировка: %s", charset)
	}

	raw, err := io.ReadAll(input)
	if err != nil {
		return nil, err
	}

	runes := make([]rune, len(raw))
	for i, b := range raw {
		switch {
		case b < 0x80:
			runes[i] = rune(b)
		case b >= 0xC0 && b <= 0xEF:
			// А–п -> U+0410..U+043F
			runes[i] = rune(0x0410 + int(b-0xC0))
		case b >= 0xF0:
			// р–я -> U+0440..U+044F
			runes[i] = rune(0x0440 + int(b-0xF0))
		case b == 0xA8:
			runes[i] = 'Ё'
		case b == 0xB8:
			runes[i] = 'ё'
		case b == 0xB9:
			runes[i] = '№'
		default:
			runes[i] = rune(b)
		}
	}

	return strings.NewReader(string(runes)), nil
}

func main() {
	cfgPath := flag.String("config", "config.yaml", "путь до файла конфигурации")
	flag.Parse()

	cfgBytes, err := os.ReadFile(*cfgPath)
	if err != nil {
		panic(err)
	}

	var cfg Config
	if err := yaml.Unmarshal(cfgBytes, &cfg); err != nil {
		panic(err)
	}

	if cfg.InputFile == "" || cfg.OutputFile == "" {
		panic("в конфигурации должны быть указаны input-file и output-file")
	}

	xmlFile, err := os.Open(cfg.InputFile)
	if err != nil {
		panic(err)
	}
	defer xmlFile.Close()

	var valCurs ValCurs
	decoder := xml.NewDecoder(xmlFile)
	decoder.CharsetReader = singleBCR
	if err := decoder.Decode(&valCurs); err != nil {
		panic(err)
	}

	result := make([]OutputCurrency, 0, len(valCurs.Valutes))
	for _, v := range valCurs.Valutes {
		var numCode int
		trimmedNum := strings.TrimSpace(v.NumCode)
		if trimmedNum != "" {
			numCode, err = strconv.Atoi(trimmedNum)
			if err != nil {
				panic(err)
			}
		}

		normalizedVal := strings.ReplaceAll(strings.TrimSpace(v.Value), ",", ".")
		valFloat, err := strconv.ParseFloat(normalizedVal, 64)
		if err != nil {
			panic(err)
		}

		result = append(result, OutputCurrency{
			NumCode:  numCode,
			CharCode: strings.TrimSpace(v.CharCode),
			Value:    valFloat,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Value > result[j].Value
	})

	outDir := filepath.Dir(cfg.OutputFile)
	if outDir != "" && outDir != "." {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			panic(err)
		}
	}

	jsonBytes, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		panic(err)
	}
	jsonBytes = append(jsonBytes, '\n')

	if err := os.WriteFile(cfg.OutputFile, jsonBytes, 0o644); err != nil {
		panic(err)
	}
}
