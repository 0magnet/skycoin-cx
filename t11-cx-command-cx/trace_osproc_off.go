//go:build nocxos

package main

import hosttrace "github.com/skycoin/skycoin-cx/t1-cx-runtime-hosttrace"

// traceProgramRunSinkSet does nothing in a build without the osproc library.
func traceProgramRunSinkSet(sink hosttrace.TraceSink) {}
