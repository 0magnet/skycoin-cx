package syspackages

// PackageHostStateAccessCode says whether a built-in package touches host state, see
// docs/Libraries.md.
type PackageHostStateAccessCode uint8

// Package kinds.
const (
	PackageHostStateAccessCodePackageUnknown PackageHostStateAccessCode = iota
	// PackageHostStateAccessCodeUsed reaches host state: the network, files, the GPU and
	// windows, audio, processes, the terminal, the clock, the environment or
	// the shell. Only these issue the host commands of docs/Sandbox.md.
	PackageHostStateAccessCodeUsed
	// PackageHostStateAccessCodeUnused is a computation inside the program, such as text,
	// encoding, hashing, parsing or reading the program itself.
	PackageHostStateAccessCodeUnused
)

// PackageHostStateAccessCodeReadFof returns the kind of the built-in package packageName, without
// SysPrefix, and PackageHostStateAccessCodePackageUnknown when packageName is not built in.
func PackageHostStateAccessCodeReadFof(packageName PackageName) PackageHostStateAccessCode {
	for _, class := range PackageClassTable {
		if class.PackageClassName == packageName {
			return class.PackageClassHostStateAccessCode
		}
	}
	return PackageHostStateAccessCodePackageUnknown
}
