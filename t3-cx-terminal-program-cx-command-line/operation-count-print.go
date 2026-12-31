//go:build cxopcount

package cx

import (
	"fmt"
	"os"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
)

// operationCountPrint writes the operations each loop ran to stderr.
func operationCountPrint() {
	fmt.Fprintf(os.Stderr, "cxopcount old %d vm %d\n", ast.OperationCount, vm.OperationCount)
}
