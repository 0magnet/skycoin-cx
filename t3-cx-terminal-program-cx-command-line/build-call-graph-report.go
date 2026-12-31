package cx

import (
	"fmt"
	"strings"

	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// buildCallGraphRecursionKey is what a recursion warning names, so a call
// that repeats one already reported is reported once.
type buildCallGraphRecursionKey struct {
	recursionKeyCallerName ir.CxIrImageNameText
	recursionKeyCalleeName ir.CxIrImageNameText
	recursionKeyFileName   ir.CxIrImageNameText
	recursionKeyLineIndex  uint32
	recursionKeyLineFound  bool
}

// buildCallGraphReport returns a warning for each call of image that closes
// a cycle of calls, decision D144, and whether there is one. With refuse
// each is an error instead. A program without a cycle gets its deepest call
// chain and the stack it needs instead, unless quiet is set.
func buildCallGraphReport(image *ir.CxIrImage, quiet bool, refuse bool) (string, bool) {
	var report strings.Builder
	graph := ir.CallGraphBuild(image)
	severity := "warning"
	if refuse {
		severity = "error"
	}
	seen := map[buildCallGraphRecursionKey]bool{}
	for _, site := range graph.CallGraphCycleCalls {
		key := buildCallGraphRecursionKey{
			recursionKeyCallerName: image.CxIrImageFunctionNames[site.CallSiteCaller],
			recursionKeyCalleeName: image.CxIrImageFunctionNames[site.CallSiteCallee],
		}
		where := string(key.recursionKeyCallerName)
		if line, found := ir.CxIrSourceLineAtProgramCounterReadFof(image, site.CallSiteCaller, site.CallSitePc); found {
			key.recursionKeyFileName, key.recursionKeyLineIndex, key.recursionKeyLineFound = image.CxIrImageFileNames[line.CxIrSourceLineFile], line.CxIrSourceLineSourceIndex, true
			where = fmt.Sprintf("%s:%d", key.recursionKeyFileName, key.recursionKeyLineIndex)
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		fmt.Fprintf(&report, "cx build: %s: %s: recursive call of %s from %s, the call depth of this program is not known at build time\n",
			severity, where, key.recursionKeyCalleeName, key.recursionKeyCallerName)
	}
	recursive := len(graph.CallGraphCycleCalls) > 0
	if quiet || !graph.CallGraphBounded || len(graph.CallGraphChain) == 0 {
		return report.String(), recursive
	}
	names := make([]string, len(graph.CallGraphChain))
	for i, funcIndex := range graph.CallGraphChain {
		names[i] = string(image.CxIrImageFunctionNames[funcIndex])
	}
	fmt.Fprintf(&report, "cx build: call depth %d (%s), stack %d of %d bytes\n",
		graph.CallGraphDepth, strings.Join(names, " -> "), graph.CallGraphStack, image.CxIrImageStackSizeBytes)
	return report.String(), recursive
}
