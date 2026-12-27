package server

import "testing"

func TestBapMoneyTemplateFuncs(t *testing.T) {
	fm := funcMap()
	bapMoney, ok := fm["bapMoney"].(func(int64) string)
	if !ok {
		t.Fatal("bapMoney tidak ada di funcMap")
	}
	if got := bapMoney(0); got != "Rp -" {
		t.Fatalf("bapMoney(0) = %q, want %q", got, "Rp -")
	}
	if got := bapMoney(-22); got != "Rp -" {
		t.Fatalf("bapMoney(-22) = %q, want %q", got, "Rp -")
	}
	if got := bapMoney(41600000); got != "Rp 416.000" {
		t.Fatalf("bapMoney(41600000) = %q, want %q", got, "Rp 416.000")
	}
	bapAmount, ok := fm["bapAmount"].(func(int64) string)
	if !ok {
		t.Fatal("bapAmount tidak ada di funcMap")
	}
	if got := bapAmount(0); got != "-" {
		t.Fatalf("bapAmount(0) = %q, want %q", got, "-")
	}
}
