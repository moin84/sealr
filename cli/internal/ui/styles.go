// Package ui holds terminal styling, prompts and formatting helpers.
package ui

import "github.com/charmbracelet/lipgloss"

var (
	Err   = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
	OK    = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	Warn  = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	Dim   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	Key   = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)
	Add   = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	Del   = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	Title = lipgloss.NewStyle().Bold(true)
)

// Check is the success mark printed before confirmations.
func Check() string { return OK.Render("✓") }
