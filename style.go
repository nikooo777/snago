package main

import "github.com/charmbracelet/lipgloss"

var (
	methodStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))
	urlStyle       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	timestampStyle = lipgloss.NewStyle().Faint(true)
	headerKeyStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
	bodyStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	fileStyle      = lipgloss.NewStyle().Faint(true)
	labelStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	valueStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("13"))
)
