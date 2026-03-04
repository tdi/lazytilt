package gui

import (
	"fmt"
	"strings"
)

const (
	colorReset   = "\033[0m"
	colorRed     = "\033[31m"
	colorGreen   = "\033[32m"
	colorYellow  = "\033[33m"
	colorBlue    = "\033[34m"
	colorMagenta = "\033[35m"
	colorCyan    = "\033[36m"
	colorWhite   = "\033[37m"
	colorGray    = "\033[90m"
	colorBold    = "\033[1m"
	colorDim     = "\033[2m"

	colorBgBlue = "\033[44m"
	colorBgCyan = "\033[46m"
)

func green(s string) string   { return colorGreen + s + colorReset }
func red(s string) string     { return colorRed + s + colorReset }
func yellow(s string) string  { return colorYellow + s + colorReset }
func cyan(s string) string    { return colorCyan + s + colorReset }
func blue(s string) string    { return colorBlue + s + colorReset }
func magenta(s string) string { return colorMagenta + s + colorReset }
func gray(s string) string    { return colorGray + s + colorReset }
func bold(s string) string    { return colorBold + s + colorReset }
func dim(s string) string     { return colorDim + s + colorReset }

func selectedLine(s string) string {
	return colorBgBlue + colorWhite + s + colorReset
}

func statusIcon(status string) string {
	switch status {
	case "ok":
		return green("●")
	case "pending":
		return yellow("◐")
	case "error":
		return red("✗")
	case "not_applicable":
		return gray("○")
	case "disabled":
		return gray("⊘")
	default:
		return gray("?")
	}
}

func statusColor(status string) string {
	switch status {
	case "ok":
		return colorGreen
	case "pending":
		return colorYellow
	case "error":
		return colorRed
	default:
		return colorWhite
	}
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s[:width]
	}
	return fmt.Sprintf("%-*s", width, s)
}

func truncate(s string, width int) string {
	if len(s) <= width {
		return s
	}
	if width <= 3 {
		return s[:width]
	}
	return s[:width-3] + "..."
}

// fuzzyMatch checks if all characters in pattern appear in s in order (case-insensitive).
func fuzzyMatch(s, pattern string) bool {
	s = strings.ToLower(s)
	pattern = strings.ToLower(pattern)
	pi := 0
	for i := 0; i < len(s) && pi < len(pattern); i++ {
		if s[i] == pattern[pi] {
			pi++
		}
	}
	return pi == len(pattern)
}
