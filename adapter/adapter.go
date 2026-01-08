package adapter

import "fmt"

type OldPrinter interface {
	PrintDocument(text string) string
}

type DotMatrixPrinter struct{}

func (p *DotMatrixPrinter) PrintDocument(text string) string {
	return fmt.Sprintf("Старая печать: %s", text)
}

type ModernPrinter interface {
	Print(text string) string
}

type LaserPrinter struct{}

func (p *LaserPrinter) Print(text string) string {
	return fmt.Sprintf("Современная печать: %s", text)
}

type PrinterAdapter struct {
	OldPrinter OldPrinter
}

func (a *PrinterAdapter) Print(text string) string {
	if a.OldPrinter != nil {
		return a.OldPrinter.PrintDocument(text)
	}
	return text
}
