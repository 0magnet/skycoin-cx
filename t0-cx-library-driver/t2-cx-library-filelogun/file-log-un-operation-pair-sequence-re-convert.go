package filelogun

import filelogre "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-library-filelogre"

// FileLogUnOperationPairSequenceReConvert returns the Redo of each applied
// pair as a Re sequence, with no trees at operation indexes.
func FileLogUnOperationPairSequenceReConvert(sequence FileLogUnOperationPairSequence) filelogre.FileLogReOperationSequence {
	appliedPairCount := max(0, min(sequence.AppliedPairCount, len(sequence.Pairs)))
	reSequence := filelogre.FileLogReOperationSequence{Operations: make([]filelogre.FileLogReOperation, 0, appliedPairCount)}
	for _, pair := range sequence.Pairs[:appliedPairCount] {
		reSequence.Operations = append(reSequence.Operations, pair.Redo.ReOperationConvert())
	}
	return reSequence
}
