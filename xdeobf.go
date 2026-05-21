package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func obfuscateValue(v uint16, i int) uint16 { return rol(swp(v), rot(i)) }
func obfuscate(r io.Reader, w io.Writer, format string) error {
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	if len(b)%2 != 0 {
		b = append(b, 0)
	}

	values := make([]uint16, len(b)/2)
	for i := range values {
		values[i] = uint16(b[i*2]) | uint16(b[i*2+1])<<8
	}

	switch format {
	case "csv":
		return writeCSV(values, w, true)
	case "binary":
		return writeBinary(values, w)
	case "zig":
		return writeZigArray(values, w)
	default:
		return fmt.Errorf("unknown format: %s", format)
	}
}

func deobfuscateValue(v uint16, i int) uint16 { return swp(ror(v, rot(i))) }
func deobfuscate(r io.Reader, w io.Writer, format string) error {
	var (
		values []uint16
		err    error
	)

	switch format {
	case "csv":
		values, err = readCSV(r)
	case "binary":
		values, err = readBinary(r)
	case "zig":
		values, err = readZigArray(r)
	default:
		return fmt.Errorf("unknown format: %s", format)
	}

	if err != nil {
		return err
	}

	bw := bufio.NewWriter(w)
	defer bw.Flush()

	for i, v := range values {
		dec := deobfuscateValue(v, i)
		if err := binary.Write(bw, binary.LittleEndian, dec); err != nil {
			return err
		}
	}

	return nil
}

func readCSV(r io.Reader) ([]uint16, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	s := strings.TrimSpace(string(b))
	s = strings.TrimPrefix(s, "[_]u16{")
	s = strings.TrimSuffix(s, "};")
	s = strings.TrimSuffix(s, "}")

	fields := strings.Split(s, ",")

	values := make([]uint16, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}

		v, err := strconv.ParseUint(f, 10, 16)
		if err != nil {
			return nil, err
		}

		values = append(values, uint16(v))
	}

	return values, nil
}

func writeCSV(values []uint16, w io.Writer, obfuscate bool) error {
	var b strings.Builder

	for i, v := range values {
		if obfuscate {
			v = obfuscateValue(v, i)
		}

		if i > 0 {
			b.WriteString(", ")
		}

		b.WriteString(strconv.FormatUint(uint64(v), 10))
	}

	if _, err := w.Write([]byte(b.String())); err != nil {
		return err
	}

	return nil
}

func readBinary(r io.Reader) ([]uint16, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	if len(b)%2 != 0 {
		return nil, fmt.Errorf("input length (%d) is not a multiple of 2", len(b))
	}

	count := len(b) / 2

	values := make([]uint16, count)
	for i := range values {
		values[i] = uint16(b[i*2]) | uint16(b[i*2+1])<<8
	}

	return values, nil
}

func writeBinary(values []uint16, w io.Writer) error {
	b := bufio.NewWriter(w)
	defer b.Flush()

	for i, v := range values {
		obf := obfuscateValue(v, i)
		if err := binary.Write(b, binary.LittleEndian, obf); err != nil {
			return err
		}
	}

	return nil
}

func readZigArray(r io.Reader) ([]uint16, error) { return readCSV(r) }
func writeZigArray(values []uint16, w io.Writer) error {
	var b strings.Builder
	b.WriteString("[_]u16{")

	for i, v := range values {
		obf := obfuscateValue(v, i)
		if i > 0 {
			b.WriteString(", ")
		}

		b.WriteString(strconv.FormatUint(uint64(obf), 10))
	}

	b.WriteString("};")

	if _, err := w.Write([]byte(b.String())); err != nil {
		return err
	}

	return nil
}

func swp(v uint16) uint16    { return (v >> 8) | (v << 8) }
func ror(v, r uint16) uint16 { r %= 16; return (v >> r) | (v << (16 - r)) }
func rol(v, r uint16) uint16 { r %= 16; return (v << r) | (v >> (16 - r)) }
func rot(i int) uint16 {
	b := -(i & 7)

	r := (-11 - b) % 16
	if r < 0 {
		r += 16
	}

	return uint16(r)
}
