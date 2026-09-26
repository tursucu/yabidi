package money

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		in       string
		currency string
		minor    int64
		str      string
		wantErr  bool
	}{
		{"1748.46", "TRY", 174846, "1748.46", false},
		{"85", "TRY", 8500, "85.00", false},
		{"85.5", "TRY", 8550, "85.50", false},
		{"-640", "TRY", -64000, "-640.00", false},
		{"0.10", "TRY", 10, "0.10", false},
		{"1500.000", "TRY", 150000, "1500.00", false},
		{"1500", "JPY", 1500, "1500", false},
		{"1.234", "KWD", 1234, "1.234", false},
		{"1.005", "TRY", 0, "", true},
		{"1,748.46", "TRY", 0, "", true},
		{"1e3", "TRY", 0, "", true},
		{"", "TRY", 0, "", true},
		{".5", "TRY", 0, "", true},
		{"5.", "TRY", 0, "", true},
		{"12", "try", 0, "", true},
		{"99999999999999999", "TRY", 0, "", true},
	}
	for _, c := range cases {
		a, err := Parse(c.in, c.currency)
		if c.wantErr {
			if err == nil {
				t.Errorf("Parse(%q) hata bekleniyordu, %v döndü", c.in, a)
			}
			continue
		}
		if err != nil {
			t.Errorf("Parse(%q): %v", c.in, err)
			continue
		}
		if a.Minor != c.minor || a.String() != c.str {
			t.Errorf("Parse(%q) = %d %q, beklenen %d %q", c.in, a.Minor, a.String(), c.minor, c.str)
		}
	}
}

func TestParseLoose(t *testing.T) {
	cases := []struct {
		in       string
		minor    int64
		decimals bool
	}{
		{"1748.46", 174846, true},
		{"1.748,46", 174846, true},
		{"1,748.46", 174846, true},
		{"1748,46", 174846, true},
		{"1.500", 150000, false},
		{"42.500.000", 4250000000, false},
		{"+42500", 4250000, false},
		{"-640.50", -64050, true},
		{"−640", -64000, false},
	}
	for _, c := range cases {
		a, dec, err := ParseLoose(c.in, "TRY")
		if err != nil {
			t.Errorf("ParseLoose(%q): %v", c.in, err)
			continue
		}
		if a.Minor != c.minor || dec != c.decimals {
			t.Errorf("ParseLoose(%q) = %d %v, beklenen %d %v", c.in, a.Minor, dec, c.minor, c.decimals)
		}
	}
	if _, _, err := ParseLoose("abc", "TRY"); err == nil {
		t.Error("abc için hata bekleniyordu")
	}
}

func TestFormat(t *testing.T) {
	a, _ := Parse("1748.46", "TRY")
	if got := Format(a, "tr-TR", true, false); got != "1.748,46 ₺" {
		t.Errorf("tr: %q", got)
	}
	if got := Format(a, "en-US", true, false); got != "₺1,748.46" {
		t.Errorf("en: %q", got)
	}
	b, _ := Parse("42500", "TRY")
	if got := Format(b, "tr-TR", false, true); got != "+42.500 ₺" {
		t.Errorf("signed: %q", got)
	}
	c, _ := Parse("-640.50", "USD")
	if got := Format(c, "tr-TR", true, false); got != "−640,50 $" {
		t.Errorf("negatif: %q", got)
	}
	d, _ := Parse("999.50", "TRY")
	if got := Format(d, "tr-TR", false, false); got != "1.000 ₺" {
		t.Errorf("yuvarlama: %q", got)
	}
}
