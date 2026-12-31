package filelog

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

// The difference of two random trees, applied to the first, gives the second.
func TestFunctionalFileLogReOperationSequenceDifferenceComputeRandomTrees(t *testing.T) {
	for seed := range uint64(40) {
		t.Run(fmt.Sprint("seed", seed), func(t *testing.T) {
			random := rand.New(rand.NewPCG(seed, 3))
			fromTree := fileLogTestRandomTreeCreate(t, random, 80)
			driver, err := FileLogFileTreeInMemoryMakeFof(fromTree)
			if err != nil {
				t.Fatal(err)
			}
			for range random.IntN(80) {
				if err := FileLogReOperationApply(driver, fileLogTestRandomOperation(random, driver)); err != nil {
					continue // a random operation may conflict, as a real caller's can
				}
			}
			difference, err := FileLogReOperationSequenceDifferenceCompute(fromTree, driver.FileTreeCopy())
			if err != nil {
				t.Fatal(err)
			}
			if fileLogTestReOperationsReplay(t, fromTree, difference.Operations) != driver.FileTreeHashBytes() {
				t.Fatal("the difference applied to the first tree gives another tree than the second")
			}
			reverse, err := FileLogReOperationSequenceDifferenceCompute(driver.FileTreeCopy(), fromTree)
			if err != nil {
				t.Fatal(err)
			}
			fromDriver, err := FileLogFileTreeInMemoryMakeFof(fromTree)
			if err != nil {
				t.Fatal(err)
			}
			if fileLogTestReOperationsReplay(t, driver.FileTreeCopy(), reverse.Operations) != fromDriver.FileTreeHashBytes() {
				t.Fatal("the reverse difference does not give the first tree back")
			}
		})
	}
}
