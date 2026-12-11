package filelogun

import filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"

// FileLogUnOperationFileMove moves a file. TargetOverwrittenFile keeps a file
// it replaced. SourceReplacementFile, set only in an undo, goes at the source.
type FileLogUnOperationFileMove struct {
	SourcePathText        filelogdriver.FileLogPathText      `json:"source_path"`
	TargetPathText        filelogdriver.FileLogPathText      `json:"target_path"`
	TargetOverwrittenFile *filelogdriver.FileLogFileSnapshot `json:"target_overwritten_file,omitempty"`
	SourceReplacementFile *filelogdriver.FileLogFileSnapshot `json:"source_replacement_file,omitempty"`
}
