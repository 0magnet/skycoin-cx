package syspackages

// PackageClassTable classifies every name of DefaultPackages, in name
// order. Read only.
var PackageClassTable = [...]PackageClass{
	{"al", PackageHostStateAccessCodeUsed, nil, []PackageModuleDirectoryName{"t5-cx-library-graphics"}, nil, []PackageImportPathText{"sys/audio"}},
	{"cipher", PackageHostStateAccessCodeUnused, []PackageLibraryName{"cipher"}, []PackageModuleDirectoryName{"t4-cx-library-cipher", "t1-cx-core-cipherstate"}, nil, []PackageImportPathText{"cipher"}},
	{"compiler", PackageHostStateAccessCodeUnused, []PackageLibraryName{"compiler"}, []PackageModuleDirectoryName{"t4-cx-library-compileropcodes"}, nil, []PackageImportPathText{"compiler"}},
	{"cx", PackageHostStateAccessCodeUnused, nil, nil, nil, []PackageImportPathText{"cx"}},
	{"cx_host_abi", PackageHostStateAccessCodeUsed, []PackageLibraryName{"cx-host-abi"}, []PackageModuleDirectoryName{"t4-cx-library-cxabiopcodes", "t2-cx-host-cxabihostoperatingsystem", "t1-cx-core-cxabi"}, nil, []PackageImportPathText{"sys/host"}},
	{"cx_host_abi_llm_asynchronous", PackageHostStateAccessCodeUsed, []PackageLibraryName{"cx-host-abi-llm-asynchronous"}, []PackageModuleDirectoryName{"t4-cx-library-cxabiopcodes", "t2-cx-host-cxabihostllmserver", "t1-cx-core-cxabi"}, nil, []PackageImportPathText{"sys/llm"}},
	{"cx_host_abi_llm_context", PackageHostStateAccessCodeUsed, []PackageLibraryName{"cx-host-abi-llm-context"}, []PackageModuleDirectoryName{"t4-cx-library-cxabiopcodes", "t2-cx-host-cxabihostllmserver", "t1-cx-core-cxabi"}, nil, []PackageImportPathText{"sys/llm"}},
	{"cxir", PackageHostStateAccessCodeUnused, []PackageLibraryName{"cxir"}, []PackageModuleDirectoryName{"t4-cx-library-cxiropcodes"}, nil, []PackageImportPathText{"cxir"}},
	{"cxshell", PackageHostStateAccessCodeUsed, []PackageLibraryName{"cxshell"}, []PackageModuleDirectoryName{"t2-cx-library-cxshell", "t5-cx-library-cxshellopcodes"}, []PackageHostCommandGroupName{"shell"}, []PackageImportPathText{"sys/shell"}},
	{"gl", PackageHostStateAccessCodeUsed, []PackageLibraryName{"graphics"}, []PackageModuleDirectoryName{"t5-cx-library-graphics"}, []PackageHostCommandGroupName{"graphics"}, []PackageImportPathText{"sys/gpu"}},
	{"glfw", PackageHostStateAccessCodeUsed, nil, []PackageModuleDirectoryName{"t5-cx-library-graphics"}, []PackageHostCommandGroupName{"graphics", "input"}, []PackageImportPathText{"sys/window"}},
	{"gltext", PackageHostStateAccessCodeUsed, nil, []PackageModuleDirectoryName{"t5-cx-library-graphics"}, []PackageHostCommandGroupName{"graphics"}, []PackageImportPathText{"sys/gputext"}},
	{"meta", PackageHostStateAccessCodeUnused, []PackageLibraryName{"meta"}, []PackageModuleDirectoryName{"t4-cx-library-metaopcodes"}, nil, []PackageImportPathText{"meta"}},
	{"net", PackageHostStateAccessCodeUsed, []PackageLibraryName{"net"}, []PackageModuleDirectoryName{"t4-cx-library-netopcodes", "t1-cx-core-networkbatch"}, []PackageHostCommandGroupName{"net"}, []PackageImportPathText{"sys/net"}},
	{"os", PackageHostStateAccessCodeUsed, []PackageLibraryName{"file", "terminal"}, []PackageModuleDirectoryName{"t4-cx-library-osopcodes", "t5-cx-library-fileopcodes", "t0-cx-library-driver/t0-cx-core-filetable", "t0-cx-library-driver/t1-cx-core-sandbox", "t2-cx-core-fileprovider", "t4-cx-library-terminalopcodes", "t1-cx-host-terminalos", "t0-cx-core-terminal"}, []PackageHostCommandGroupName{"file", "terminal"}, []PackageImportPathText{"sys/fs", "sys/term", "sys/proc"}},
	{"osproc", PackageHostStateAccessCodeUsed, []PackageLibraryName{"osproc"}, []PackageModuleDirectoryName{"t5-cx-library-fileopcodes"}, []PackageHostCommandGroupName{"program", "environment"}, []PackageImportPathText{"sys/proc", "sys/env"}},
	{"reflect", PackageHostStateAccessCodeUnused, []PackageLibraryName{"reflect"}, []PackageModuleDirectoryName{"t4-cx-library-reflectopcodes", "t2-cx-core-reflecttable"}, nil, []PackageImportPathText{"reflect"}},
	{"regexp", PackageHostStateAccessCodeUnused, nil, []PackageModuleDirectoryName{"t4-cx-library-regexp"}, nil, []PackageImportPathText{"regexp"}},
	{"serialize", PackageHostStateAccessCodeUnused, []PackageLibraryName{"serialize"}, []PackageModuleDirectoryName{"t4-cx-library-serializeopcodes"}, nil, []PackageImportPathText{"serialize"}},
	{"string", PackageHostStateAccessCodeUnused, nil, nil, nil, []PackageImportPathText{"string"}},
	{"time", PackageHostStateAccessCodeUsed, []PackageLibraryName{"clock"}, []PackageModuleDirectoryName{"t4-cx-library-osopcodes"}, []PackageHostCommandGroupName{"clock"}, []PackageImportPathText{"sys/time"}},
}
