package gidtag

// GidTagRange is a block of tags kept for one part of CX.
type GidTagRange struct {
	GidTagRangeName  GidTagRangeDescriptionText
	GidTagRangeFirst uint8
	GidTagRangeLast  uint8
}
