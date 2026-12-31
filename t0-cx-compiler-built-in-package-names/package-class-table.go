package syspackages

// PackageClassTable classifies every name of DefaultPackages, in name
// order. Read only.
var PackageClassTable = [...]PackageClass{
	{"al", PackageHostStateAccessCodeUsed, nil, []PackageModuleDirectoryName{"t2-cx-built-in-package-graphics-and-sound-opcodes"}, nil, []PackageImportPathText{"sys/audio"}},
	{"cipher", PackageHostStateAccessCodeUnused, []PackageLibraryName{"cipher"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-cipher-opcodes", "t0-cx-runtime-cipher-hash-states-in-use"}, nil, []PackageImportPathText{"cipher"}},
	{"compiler", PackageHostStateAccessCodeUnused, []PackageLibraryName{"compiler"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-compiler-opcodes"}, nil, []PackageImportPathText{"compiler"}},
	{"cx", PackageHostStateAccessCodeUnused, nil, nil, nil, []PackageImportPathText{"cx"}},
	{"cx_host_abi", PackageHostStateAccessCodeUsed, []PackageLibraryName{"cx-host-abi"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-cx-host-abi-opcodes", "t2-cx-operating-system-access-abi-command-executor", "t0-cx-runtime-abi-between-program-and-host"}, nil, []PackageImportPathText{"sys/host"}},
	{"cx_host_abi_llm_asynchronous", PackageHostStateAccessCodeUsed, []PackageLibraryName{"cx-host-abi-llm-asynchronous"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-cx-host-abi-opcodes", "t3-cx-terminal-program-cx-command-line", "t0-cx-runtime-abi-between-program-and-host"}, nil, []PackageImportPathText{"sys/llm"}},
	{"cx_host_abi_llm_context", PackageHostStateAccessCodeUsed, []PackageLibraryName{"cx-host-abi-llm-context"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-cx-host-abi-opcodes", "t3-cx-terminal-program-cx-command-line", "t0-cx-runtime-abi-between-program-and-host"}, nil, []PackageImportPathText{"sys/llm"}},
	{"cxir", PackageHostStateAccessCodeUnused, []PackageLibraryName{"cxir"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-cxir-opcodes"}, nil, []PackageImportPathText{"cxir"}},
	{"cxshell", PackageHostStateAccessCodeUsed, []PackageLibraryName{"cxshell"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-shell-script-runner", "t2-cx-built-in-package-registration-of-all-packages"}, []PackageHostCommandGroupName{"shell"}, []PackageImportPathText{"sys/shell"}},
	{"gl", PackageHostStateAccessCodeUsed, []PackageLibraryName{"graphics"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-graphics-and-sound-opcodes"}, []PackageHostCommandGroupName{"graphics"}, []PackageImportPathText{"sys/gpu"}},
	{"glfw", PackageHostStateAccessCodeUsed, nil, []PackageModuleDirectoryName{"t2-cx-built-in-package-graphics-and-sound-opcodes"}, []PackageHostCommandGroupName{"graphics", "input"}, []PackageImportPathText{"sys/window"}},
	{"gltext", PackageHostStateAccessCodeUsed, nil, []PackageModuleDirectoryName{"t2-cx-built-in-package-graphics-and-sound-opcodes"}, []PackageHostCommandGroupName{"graphics"}, []PackageImportPathText{"sys/gputext"}},
	{"meta", PackageHostStateAccessCodeUnused, []PackageLibraryName{"meta"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-meta-opcodes"}, nil, []PackageImportPathText{"meta"}},
	{"net", PackageHostStateAccessCodeUsed, []PackageLibraryName{"net"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-net-opcodes", "t1-cx-runtime-program-network-sockets"}, []PackageHostCommandGroupName{"net"}, []PackageImportPathText{"sys/net"}},
	{"os", PackageHostStateAccessCodeUsed, []PackageLibraryName{"file", "terminal"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-registration-of-minimum-packages", "t2-cx-built-in-package-os-file-and-osproc-opcodes", "t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system", "t1-cx-runtime-file-command-executor", "t3-cx-terminal-program-cx-command-line", "t0-cx-runtime-program-terminal"}, []PackageHostCommandGroupName{"file", "terminal"}, []PackageImportPathText{"sys/fs", "sys/term", "sys/proc"}},
	{"osproc", PackageHostStateAccessCodeUsed, []PackageLibraryName{"osproc"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-os-file-and-osproc-opcodes"}, []PackageHostCommandGroupName{"program", "environment"}, []PackageImportPathText{"sys/proc", "sys/env"}},
	{"reflect", PackageHostStateAccessCodeUnused, []PackageLibraryName{"reflect"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-reflect-opcodes", "t1-cx-compiler-type-table-for-reflection"}, nil, []PackageImportPathText{"reflect"}},
	{"regexp", PackageHostStateAccessCodeUnused, nil, []PackageModuleDirectoryName{"t2-cx-built-in-package-regexp-opcodes"}, nil, []PackageImportPathText{"regexp"}},
	{"serialize", PackageHostStateAccessCodeUnused, []PackageLibraryName{"serialize"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-serialize-opcodes"}, nil, []PackageImportPathText{"serialize"}},
	{"string", PackageHostStateAccessCodeUnused, nil, nil, nil, []PackageImportPathText{"string"}},
	{"time", PackageHostStateAccessCodeUsed, []PackageLibraryName{"clock"}, []PackageModuleDirectoryName{"t2-cx-built-in-package-registration-of-minimum-packages"}, []PackageHostCommandGroupName{"clock"}, []PackageImportPathText{"sys/time"}},
}
