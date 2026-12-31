package ast

import (
	"testing"
)

func TestUnreachableAssertSourceFileMng(t *testing.T) {
	var state CxIrState
	state.CxIrStateInit()
	runInvariantTestCheck(t, &state.CxIrStateRunInvariant, "SourceFile Gid", func() {
		state.SourceFileMng.SourceFilePath(SourceFileGidMake(SourceFileGidGenerationFirst, 3))
	})
}
