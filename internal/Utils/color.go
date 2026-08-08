package utils

import (
	"strconv"
	"strings"
)

const hexTable = "0123456789ABCDEF"

func RgbaToHex(rgba string) string {
	// Clean string: strip "rgba(", ")", and spaces
	rgba = strings.TrimPrefix(rgba, "rgba(")
	rgba = strings.TrimSuffix(rgba, ")")
	rgba = strings.ReplaceAll(rgba, " ", "")

	parts := strings.Split(rgba, ",")
	if len(parts) < 4 {
		return ""
	}

	// Parse R, G, B (0-255)
	r, _ := strconv.Atoi(parts[0])
	g, _ := strconv.Atoi(parts[1])
	b, _ := strconv.Atoi(parts[2])

	// Parse Alpha (handles float 0.0-1.0 or integer 0-255)
	var a int
	if strings.Contains(parts[3], ".") || parts[3] == "0" || parts[3] == "1" {
		alphaFloat, _ := strconv.ParseFloat(parts[3], 64)
		if alphaFloat <= 1.0 {
			a = int(alphaFloat * 255.0)
		} else {
			a = int(alphaFloat)
		}
	} else {
		a, _ = strconv.Atoi(parts[3])
	}

	// Clamp values to [0, 255]
	r = clamp(r)
	g = clamp(g)
	b = clamp(b)
	a = clamp(a)

	// Format to #RRGGBBAA without fmt
	var buf [9]byte
	buf[0] = '#'
	buf[1] = hexTable[r>>4]
	buf[2] = hexTable[r&0x0F]
	buf[3] = hexTable[g>>4]
	buf[4] = hexTable[g&0x0F]
	buf[5] = hexTable[b>>4]
	buf[6] = hexTable[b&0x0F]
	buf[7] = hexTable[a>>4]
	buf[8] = hexTable[a&0x0F]

	return string(buf[:])
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func IntToHex(r int, g int, b int, a int) string {
	r = clamp(r)
	g = clamp(g)
	b = clamp(b)
	a = clamp(a)

	var buf [9]byte
	buf[0] = '#'
	buf[1] = hexTable[r>>4]
	buf[2] = hexTable[r&0x0F]
	buf[3] = hexTable[g>>4]
	buf[4] = hexTable[g&0x0F]
	buf[5] = hexTable[b>>4]
	buf[6] = hexTable[b&0x0F]
	buf[7] = hexTable[a>>4]
	buf[8] = hexTable[a&0x0F]

	return string(buf[:])
}
