package opcodetable

import "testing"

func TestFunctionalLibraryFunctionRenameTableConsistent(t *testing.T) {
	var previous int64
	for _, rename := range LibraryFunctionRenameTable {
		if !LanguageVersionValid(rename.Version) || rename.Version > LanguageVersionCurrent || rename.Version < previous {
			t.Errorf("rename %+v: bad version or out of order", rename)
		}
		previous = rename.Version
		last, found := LibraryFunctionRenamedFindFof(rename.BuiltinNameOld)
		row, live := LibraryFunctionLiveByName(rename.LibraryCode, last.BuiltinNameNew)
		if !found || !live || row.FunctionCode != rename.FunctionCode {
			t.Errorf("rename %+v: its last name %q is not the live function", rename, last.BuiltinNameNew)
		}
	}
	if rename, found := LibraryFunctionRenamedFindFof("osproc.CommandStartFon"); found {
		t.Errorf("LibraryFunctionRenamedFindFof of a name of today = %+v", rename)
	}
}
