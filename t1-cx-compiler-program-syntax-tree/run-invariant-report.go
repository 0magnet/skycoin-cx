package ast

import (
	assert "github.com/skycoin/skycoin-cx/t0-cx-runtime-invariant-asserts"
)

// RunInvariantErrorReport ends the run of cxprogram for a lookup that cannot
// fail in a sound program and failed with err.
//
//go:noinline
func (cxprogram *CXProgram) RunInvariantErrorReport(err error) {
	assert.RunInvariantTrue(&cxprogram.CxIrState.CxIrStateRunInvariant, false, assert.ViolationText(err.Error()))
}

// RunInvariantTypeReport ends the run of cxprogram for a type code outside
// the known types.
//
//go:noinline
func (cxprogram *CXProgram) RunInvariantTypeReport() {
	assert.RunInvariantTrue(&cxprogram.CxIrState.CxIrStateRunInvariant, false, "type is not known")
}
