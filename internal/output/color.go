package output

import "fmt"

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorGray   = "\033[90m"
)

// colorize applies ANSI color to text if color is enabled
func colorize(text, color string, noColor bool) string {
	if noColor {
		return text
	}
	return fmt.Sprintf("%s%s%s", color, text, colorReset)
}
