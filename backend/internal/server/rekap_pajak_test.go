package server

import "testing"

func TestFormatNomorBukti(t *testing.T) {
	lines := []rekapSetorLine{
		{Jenis: "PPN", NTBN: "783966842842", NTPN: "8DF495BNDM2SG676"},
		{Jenis: "PPh 22", NTBN: "024910169788", NTPN: "5D14280VSM2899JL"},
	}
	want := "NTB PPN\n= 783966842842\nNTB PPh 22\n= 024910169788\n\n" +
		"NTPN PPN\n= 8DF495BNDM2SG676\nNTPN PPh 22\n= 5D14280VSM2899JL"
	if got := formatNomorBukti(lines); got != want {
		t.Fatalf("formatNomorBukti() =\n%s\nwant:\n%s", got, want)
	}

	onlyNTPN := []rekapSetorLine{{Jenis: "PPN", NTPN: "ABC"}}
	if got, want := formatNomorBukti(onlyNTPN), "NTPN PPN\n= ABC"; got != want {
		t.Fatalf("formatNomorBukti() = %q, want %q", got, want)
	}
	if got := formatNomorBukti(nil); got != "" {
		t.Fatalf("formatNomorBukti(nil) = %q, want empty", got)
	}
}
