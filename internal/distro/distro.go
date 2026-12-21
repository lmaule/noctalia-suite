// Package distro detects the Linux distribution from /etc/os-release.
package distro

import (
	"bufio"
	"os"
	"strings"
)

// Family is the package-manager family a distro belongs to.
type Family string

const (
	Arch    Family = "arch"
	Fedora  Family = "fedora"
	Unknown Family = "unknown"
)

// Info describes the detected system.
type Info struct {
	ID        string
	IDLike    []string
	Name      string
	VersionID string
	Family    Family
}

// Parse reads os-release content and classifies the distro.
func Parse(content string) Info {
	kv := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		kv[k] = strings.Trim(v, `"'`)
	}
	info := Info{
		ID:        strings.ToLower(kv["ID"]),
		IDLike:    strings.Fields(strings.ToLower(kv["ID_LIKE"])),
		Name:      kv["PRETTY_NAME"],
		VersionID: kv["VERSION_ID"],
		Family:    Unknown,
	}
	if info.Name == "" {
		info.Name = kv["NAME"]
	}
	for _, id := range append([]string{info.ID}, info.IDLike...) {
		switch id {
		case "arch":
			info.Family = Arch
		case "fedora":
			info.Family = Fedora
		}
		if info.Family != Unknown {
			break
		}
	}
	return info
}

// Detect reads /etc/os-release (falling back to /usr/lib/os-release).
func Detect() (Info, error) {
	b, err := os.ReadFile("/etc/os-release")
	if err != nil {
		b, err = os.ReadFile("/usr/lib/os-release")
		if err != nil {
			return Info{Family: Unknown}, err
		}
	}
	return Parse(string(b)), nil
}
