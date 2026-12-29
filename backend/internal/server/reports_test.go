package server

import (
	"testing"
	"time"

	"ebku/internal/store"
)

func TestFormatNIP(t *testing.T) {
	cases := map[string]string{
		"":                       "",
		"  196904112000121001 ":  "NIP 196904112000121001",
		"NIP 198205152009022004": "NIP 198205152009022004",
	}
	for in, want := range cases {
		if got := formatNIP(in); got != want {
			t.Errorf("formatNIP(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSigDataNIPAndTitle(t *testing.T) {
	s := &Server{ReportCity: "Jakarta"}
	b := &store.Bantuan{
		NamaSekolah:      "SMK Negeri 26 Jakarta",
		KepalaSekolah:    "Darminto, M.Par",
		NIPKepalaSekolah: "196904112000121001",
		Bendahara:        "Bendahara Sekolah",
		NIPBendahara:     "198205152009022004",
	}
	sig := s.sigData(b, time.Date(2026, 12, 29, 0, 0, 0, 0, time.Local))
	if sig.HeadLeft != "Kepala Sekolah SMK Negeri 26 Jakarta" {
		t.Errorf("HeadLeft = %q", sig.HeadLeft)
	}
	if sig.NipLeft != "NIP 196904112000121001" {
		t.Errorf("NipLeft = %q", sig.NipLeft)
	}
	if sig.NipRight != "NIP 198205152009022004" {
		t.Errorf("NipRight = %q", sig.NipRight)
	}
}
