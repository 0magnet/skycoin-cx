package filelog

// FileLogUnOperationPairSequenceReConvert returns the Redo of each applied
// pair as a Re sequence, with no trees at operation indexes.
func FileLogUnOperationPairSequenceReConvert(sequence FileLogUnOperationPairSequence) FileLogReOperationSequence {
	appliedPairCount := max(0, min(sequence.AppliedPairCount, len(sequence.Pairs)))
	reSequence := FileLogReOperationSequence{Operations: make([]FileLogReOperation, 0, appliedPairCount)}
	for _, pair := range sequence.Pairs[:appliedPairCount] {
		reSequence.Operations = append(reSequence.Operations, pair.Redo.ReOperationConvert())
	}
	return reSequence
}
