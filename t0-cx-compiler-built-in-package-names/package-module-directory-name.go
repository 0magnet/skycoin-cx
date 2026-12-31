package syspackages

// PackageModuleDirectoryName is a package directory of this module, such
// as t2-cx-built-in-package-cipher-opcodes.
type PackageModuleDirectoryName string

// PackageHostCommandLayer is the package that runs host commands. No
// utility package may import it.
const PackageHostCommandLayer PackageModuleDirectoryName = "t0-cx-runtime-commands-program-sends-to-host"
