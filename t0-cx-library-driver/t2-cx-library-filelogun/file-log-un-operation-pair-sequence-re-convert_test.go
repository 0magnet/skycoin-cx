package filelogun

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"testing"

	filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"
	filelogre "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-library-filelogre"
)

// fileLogTestRandomTreeCreate returns the tree after operationCount random
// operations from the empty tree.
func fileLogTestRandomTreeCreate(t *testing.T, random *rand.Rand, operationCount int) filelogdriver.FileLogFileTree {
	t.Helper()
	driver, err := filelogdriver.FileLogFileTreeInMemoryMakeFof(filelogdriver.FileLogFileTreeEmptyCreate())
	if err != nil {
		t.Fatal(err)
	}
	for range operationCount {
		if err := filelogre.FileLogReOperationApply(driver, fileLogTestRandomOperation(random, driver)); err != nil {
			continue // a random operation may conflict, as a real caller's can
		}
	}
	return driver.FileTreeCopy()
}

// fileLogTestReOperationsReplay applies the operations to a driver at
// fileTree and returns the hash of the tree they end at.
func fileLogTestReOperationsReplay(t *testing.T, fileTree filelogdriver.FileLogFileTree, operations []filelogre.FileLogReOperation) [sha256.Size]byte {
	t.Helper()
	driver, err := filelogdriver.FileLogFileTreeInMemoryMakeFof(fileTree)
	if err != nil {
		t.Fatal(err)
	}
	for operationIndex, operation := range operations {
		if err := filelogre.FileLogReOperationApply(driver, operation); err != nil {
			t.Fatalf("operation %d: %v", operationIndex, err)
		}
	}
	return driver.FileTreeHashBytes()
}

// The Re sequence converted from a Un sequence replays on the starting tree
// to the tree of the Un sequence's applied pairs, after backward play too.
func TestFunctionalFileLogUnOperationPairSequenceReConvert(t *testing.T) {
	for seed := range uint64(20) {
		t.Run(fmt.Sprint("seed", seed), func(t *testing.T) {
			random := rand.New(rand.NewPCG(seed, 2))
			startTree := fileLogTestRandomTreeCreate(t, random, 60)
			driver, err := filelogdriver.FileLogFileTreeInMemoryMakeFof(startTree)
			if err != nil {
				t.Fatal(err)
			}
			var unSequence FileLogUnOperationPairSequence
			var appliedSequence filelogre.FileLogReOperationSequence
			for range 200 {
				operation := fileLogTestRandomOperation(random, driver)
				if unSequence.OperationApplyAppend(driver, operation) == nil {
					appliedSequence.Operations = append(appliedSequence.Operations, operation)
				}
			}
			converted := FileLogUnOperationPairSequenceReConvert(unSequence)
			convertedEncoded, err := filelogre.FileLogReOperationSequenceEncode(converted)
			if err != nil {
				t.Fatal(err)
			}
			appliedEncoded, err := filelogre.FileLogReOperationSequenceEncode(appliedSequence)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(convertedEncoded, appliedEncoded) {
				t.Fatal("the converted Re sequence differs from the operations applied")
			}
			if fileLogTestReOperationsReplay(t, startTree, converted.Operations) != driver.FileTreeHashBytes() {
				t.Fatal("the converted Re sequence replays to another tree than the Redo side")
			}
			for range random.IntN(unSequence.AppliedPairCount + 1) {
				if err := unSequence.OperationBackwardPlay(driver); err != nil {
					t.Fatal(err)
				}
			}
			converted = FileLogUnOperationPairSequenceReConvert(unSequence)
			if len(converted.Operations) != unSequence.AppliedPairCount || fileLogTestReOperationsReplay(t, startTree, converted.Operations) != driver.FileTreeHashBytes() {
				t.Fatalf("after backward play to %d the converted Re sequence replays to another tree", unSequence.AppliedPairCount)
			}
		})
	}
}
