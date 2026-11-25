package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"io"
	"os"
	"strconv"
)

func readWorldSeed(path string) string {
	body, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	reader, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		return ""
	}
	raw, err := io.ReadAll(reader)
	reader.Close()
	if err != nil {
		return ""
	}
	seed, ok := findSeed(raw)
	if !ok {
		return ""
	}
	return strconv.FormatInt(seed, 10)
}

func findSeed(raw []byte) (int64, bool) {
	value, _, ok := walkSeed(raw, 0, true)
	return value, ok
}

func walkSeed(raw []byte, i int, named bool) (int64, int, bool) {
	if i >= len(raw) {
		return 0, i, false
	}
	kind := raw[i]
	i++
	name := ""
	if kind != 0 && named {
		if i+2 > len(raw) {
			return 0, i, false
		}
		n := int(binary.BigEndian.Uint16(raw[i:]))
		i += 2
		if i+n > len(raw) {
			return 0, i, false
		}
		name = string(raw[i : i+n])
		i += n
	}
	switch kind {
	case 0:
		return 0, i, false
	case 1:
		return 0, i + 1, false
	case 2:
		return 0, i + 2, false
	case 3:
		return 0, i + 4, false
	case 4:
		if i+8 > len(raw) {
			return 0, i, false
		}
		value := int64(binary.BigEndian.Uint64(raw[i:]))
		if name == "seed" {
			return value, i + 8, true
		}
		return 0, i + 8, false
	case 5:
		return 0, i + 4, false
	case 6:
		return 0, i + 8, false
	case 7:
		if i+4 > len(raw) {
			return 0, i, false
		}
		n := int(binary.BigEndian.Uint32(raw[i:]))
		return 0, i + 4 + n, false
	case 8:
		if i+2 > len(raw) {
			return 0, i, false
		}
		n := int(binary.BigEndian.Uint16(raw[i:]))
		return 0, i + 2 + n, false
	case 9:
		if i+5 > len(raw) {
			return 0, i, false
		}
		element := raw[i]
		i++
		count := int(int32(binary.BigEndian.Uint32(raw[i:])))
		i += 4
		for n := 0; n < count; n++ {
			value, next, ok := walkSeed(append([]byte{element}, raw[i:]...), 0, false)
			if next < 1 {
				return 0, i, false
			}
			i += next - 1
			if ok {
				return value, i, true
			}
		}
		return 0, i, false
	case 10:
		for {
			if i >= len(raw) {
				return 0, i, false
			}
			if raw[i] == 0 {
				return 0, i + 1, false
			}
			value, next, ok := walkSeed(raw, i, true)
			i = next
			if ok {
				return value, i, true
			}
		}
	case 11:
		if i+4 > len(raw) {
			return 0, i, false
		}
		n := int(binary.BigEndian.Uint32(raw[i:]))
		return 0, i + 4 + 4*n, false
	case 12:
		if i+4 > len(raw) {
			return 0, i, false
		}
		n := int(binary.BigEndian.Uint32(raw[i:]))
		return 0, i + 4 + 8*n, false
	default:
		return 0, i, false
	}
}
