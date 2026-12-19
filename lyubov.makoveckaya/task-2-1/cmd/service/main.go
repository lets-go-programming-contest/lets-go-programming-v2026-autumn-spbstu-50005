package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const (
	minTemperature = 15
	maxTemperature = 30
	invalidTemp    = -1
	expectedParts  = 2

	maxDepartments = 1000
	maxWorkers     = 1000

	opGreaterOrEqual = ">="
	opLessOrEqual    = "<="
)

var (
	ErrInvalidPreference  = errors.New("invalid preference format")
	ErrUnknownOperator    = errors.New("unknown operator")
	ErrInvalidInteger     = errors.New("invalid integer")
	ErrInvalidTemperature = errors.New("invalid temperature value")
	ErrOutOfRange         = errors.New("temperature out of range")
	ErrOutOfBounds        = errors.New("value out of allowed bounds")
)

type Preference struct {
	Operand string
	Degree  int
}

type TemperatureRange struct {
	low  int
	high int
}

func NewTemperatureRange() *TemperatureRange {
	return &TemperatureRange{
		low:  minTemperature,
		high: maxTemperature,
	}
}

func (tr *TemperatureRange) Update(pref Preference) error {
	switch pref.Operand {
	case opGreaterOrEqual:
		if err := validateRange(pref.Degree, minTemperature, maxTemperature); err != nil {
			return err
		}

		tr.low = max(tr.low, pref.Degree)
	case opLessOrEqual:
		if err := validateRange(pref.Degree, minTemperature, maxTemperature); err != nil {
			return err
		}

		tr.high = min(tr.high, pref.Degree)
	default:
		return fmt.Errorf("%w: %q", ErrUnknownOperator, pref.Operand)
	}

	return nil
}

func (tr *TemperatureRange) Optimal() int {
	if tr.low > tr.high {
		return invalidTemp
	}

	return tr.low
}

type inputReader struct {
	scanner *bufio.Scanner
}

func newInputReader(r io.Reader) *inputReader {
	return &inputReader{scanner: bufio.NewScanner(r)}
}

func (reader *inputReader) nextLine() (string, error) {
	if !reader.scanner.Scan() {
		if err := reader.scanner.Err(); err != nil {
			return "", fmt.Errorf("scan input: %w", err)
		}

		return "", io.EOF
	}

	return strings.TrimSpace(reader.scanner.Text()), nil
}

func (reader *inputReader) readInt() (int, error) {
	line, err := reader.nextLine()
	if err != nil {
		return 0, err
	}

	n, err := strconv.Atoi(line)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrInvalidInteger, line)
	}

	return n, nil
}

func (reader *inputReader) readPreference() (Preference, error) {
	line, err := reader.nextLine()
	if err != nil {
		return Preference{}, err
	}

	parts := strings.Fields(line)
	if len(parts) != expectedParts {
		return Preference{}, fmt.Errorf("%w: %q", ErrInvalidPreference, line)
	}

	operand := parts[0]
	if operand != opGreaterOrEqual && operand != opLessOrEqual {
		return Preference{}, fmt.Errorf("%w: %q", ErrUnknownOperator, operand)
	}

	degree, err := strconv.Atoi(parts[1])
	if err != nil {
		return Preference{}, fmt.Errorf("%w: %q", ErrInvalidTemperature, parts[1])
	}

	return Preference{Operand: operand, Degree: degree}, nil
}

func validateRange(value, minVal, maxVal int) error {
	if value < minVal || value > maxVal {
		return fmt.Errorf("%w: %d (expected %d..%d)", ErrOutOfRange, value, minVal, maxVal)
	}

	return nil
}

func processDepartment(reader *inputReader, out io.Writer) error {
	workers, err := reader.readInt()
	if err != nil {
		return fmt.Errorf("read workers count: %w", err)
	}

	if err := validateRange(workers, 1, maxWorkers); err != nil {
		return fmt.Errorf("workers count: %w", err)
	}

	tempRange := NewTemperatureRange()

	for workerIdx := range workers {
		pref, err := reader.readPreference()
		if err != nil {
			return fmt.Errorf("worker %d preference: %w", workerIdx+1, err)
		}

		if err := tempRange.Update(pref); err != nil {
			return fmt.Errorf("worker %d update range: %w", workerIdx+1, err)
		}

		if _, err := fmt.Fprintln(out, tempRange.Optimal()); err != nil {
			return fmt.Errorf("write optimal temperature: %w", err)
		}
	}

	return nil
}

func run(in io.Reader, out io.Writer) error {
	reader := newInputReader(in)

	departments, err := reader.readInt()
	if err != nil {
		return fmt.Errorf("read departments count: %w", err)
	}

	if err := validateRange(departments, 1, maxDepartments); err != nil {
		return fmt.Errorf("departments count: %w", err)
	}

	for deptIdx := range departments {
		if err := processDepartment(reader, out); err != nil {
			return fmt.Errorf("department %d: %w", deptIdx+1, err)
		}
	}

	return nil
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
