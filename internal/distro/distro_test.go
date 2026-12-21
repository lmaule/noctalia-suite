package distro

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		name, in string
		want     Family
	}{
		{"arch", "ID=arch\nPRETTY_NAME=\"Arch Linux\"\n", Arch},
		{"cachyos", "ID=cachyos\nID_LIKE=arch\n", Arch},
		{"endeavouros", "ID=endeavouros\nID_LIKE=arch\n", Arch},
		{"fedora", "ID=fedora\nVERSION_ID=43\n", Fedora},
		{"nobara", "ID=nobara\nID_LIKE=\"rhel centos fedora\"\n", Fedora},
		{"debian", "ID=debian\n", Unknown},
		{"ubuntu", "ID=ubuntu\nID_LIKE=debian\n", Unknown},
		{"empty", "", Unknown},
	}
	for _, c := range cases {
		if got := Parse(c.in).Family; got != c.want {
			t.Errorf("%s: got %s want %s", c.name, got, c.want)
		}
	}
}
