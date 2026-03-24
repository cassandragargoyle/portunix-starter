/*
 *  This file is part of CassandraGargoyle Community Project
 *  Licensed under the MIT License - see LICENSE file for details
 */
package ui

import "fmt"

// Printer handles formatted output for the CLI
type Printer struct{}

// NewPrinter creates a new Printer instance
func NewPrinter() *Printer {
	return &Printer{}
}

// Header prints a section header
func (p *Printer) Header(text string) {
	fmt.Printf("\n  %s\n\n", text)
}

// Section prints a section divider with title
func (p *Printer) Section(text string) {
	fmt.Printf("\n  %s\n", text)
}

// Success prints a success message with checkmark
func (p *Printer) Success(format string, args ...any) {
	fmt.Printf("  + %s\n", fmt.Sprintf(format, args...))
}

// Info prints an informational message
func (p *Printer) Info(format string, args ...any) {
	fmt.Printf("  %s\n", fmt.Sprintf(format, args...))
}

// Warn prints a warning message
func (p *Printer) Warn(format string, args ...any) {
	fmt.Printf("  ! %s\n", fmt.Sprintf(format, args...))
}

// Error prints an error message
func (p *Printer) Error(format string, args ...any) {
	fmt.Printf("  x %s\n", fmt.Sprintf(format, args...))
}
