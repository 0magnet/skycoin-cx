package networkbatch

// TextSectionLine is one entry line of a section.
type TextSectionLine struct {
	// TextSectionLineIndexInFileFromOne is the line number in the file, from 1.
	TextSectionLineIndexInFileFromOne int
	TextSectionLineText               TextSectionLineText
}
