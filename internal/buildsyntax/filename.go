package buildsyntax

import "strings"

// HasPlatformSuffix reports whether suffix is a GOOS, GOARCH, or GOOS_GOARCH
// filename suffix, without the leading underscore. The lists match the Go
// command's filename matching, which also recognizes retired targets.
func HasPlatformSuffix(suffix string) bool {
	os, arch, pair := strings.Cut(suffix, "_")
	if pair {
		return knownGOOS(os) && knownGOARCH(arch)
	}
	return knownGOOS(suffix) || knownGOARCH(suffix)
}

func knownGOOS(name string) bool {
	switch name {
	case "aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos",
		"ios", "js", "linux", "nacl", "netbsd", "openbsd", "plan9", "solaris",
		"wasip1", "windows", "zos":
		return true
	default:
		return false
	}
}

func knownGOARCH(name string) bool {
	switch name {
	case "386", "amd64", "amd64p32", "arm", "armbe", "arm64", "arm64be",
		"loong64", "mips", "mipsle", "mips64", "mips64le", "mips64p32", "mips64p32le",
		"ppc", "ppc64", "ppc64le", "riscv", "riscv64", "s390", "s390x", "sparc",
		"sparc64", "wasm":
		return true
	default:
		return false
	}
}
