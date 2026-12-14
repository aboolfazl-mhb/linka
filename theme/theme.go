// Package theme sets the dark canvas and color profile before Bubble Tea probes the terminal.
package theme

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"os"
)

func init() {
	lipgloss.SetHasDarkBackground(true)
	if _, noColor := os.LookupEnv("NO_COLOR"); !noColor && os.Getenv("TERM") != "dumb" {
		if os.Getenv("COLORTERM") == "truecolor" || os.Getenv("COLORTERM") == "24bit" {
			lipgloss.SetColorProfile(termenv.TrueColor)
		} else {
			lipgloss.SetColorProfile(termenv.ANSI256)
		}
	}
}
