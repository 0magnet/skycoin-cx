package packageloader

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-compiler-compression"
	"github.com/skycoin/skycoin-cx/t0-cx-core-textsections"
)

// The database stores a File, Package and PackageList in the CX text form of
// t0-cx-core-textsections, LZ4 compressed (skycoin-cx#509).

// textFormEncode returns sections as an LZ4 block of their text form.
func textFormEncode(sections []textsections.TextSection) ([]byte, error) {
	text := textsections.TextSectionsWrite(nil, sections)
	var codec compression.Lz4BlockCodec
	if err := codec.Lz4BlockCodecBuffersAllocateFon(compression.Lz4BlockCodecSizeLimits{Lz4BlockCodecSizeLimitsInputMaximumInBytes: len(text), Lz4BlockCodecSizeLimitsOutputMaximumInBytes: len(text)}); err != nil {
		return nil, err
	}
	defer codec.Close()
	block, err := codec.SerializedBytesCompressFon(text)
	if err != nil {
		return nil, err
	}
	return append([]byte(nil), block...), nil
}

// textFormDecode returns the sections of an LZ4 block textFormEncode wrote.
func textFormDecode(block []byte) ([]textsections.TextSection, error) {
	if len(block) == 0 {
		return nil, fmt.Errorf("empty value")
	}
	text, err := textFormText(block)
	if err != nil {
		return nil, err
	}
	return textsections.TextSectionsRead(text)
}

// textFormSection returns the section named sectionName, with each entry split into
// the number of columns of its header. The last column takes the rest.
func textFormSection(sections []textsections.TextSection, sectionName textsections.TextSectionHeaderName) ([][]string, error) {
	section, found := textsections.TextSectionFind(sections, sectionName)
	if !found {
		return nil, fmt.Errorf("no [%s] section", sectionName)
	}
	columns := len(section.TextSectionColumns)
	rows := make([][]string, 0, len(section.TextSectionEntries))
	for _, entry := range section.TextSectionEntries {
		row := strings.SplitN(string(entry.TextSectionLineText), " ", columns)
		if len(row) != columns {
			return nil, fmt.Errorf("line %d: want %d columns: %q", entry.TextSectionLineIndexInFileFromOne, columns, entry.TextSectionLineText)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// textFormEntries returns entries, each its columns joined by spaces.
func textFormEntries(rows ...[]string) []textsections.TextSectionLine {
	entries := make([]textsections.TextSectionLine, len(rows))
	for index, row := range rows {
		entries[index].TextSectionLineText = textsections.TextSectionLineText(strings.Join(row, " "))
	}
	return entries
}

// textFormUnquote returns the Go quoted string text, as strconv.Quote wrote it.
func textFormUnquote(text string) (string, error) {
	unquoted, err := strconv.Unquote(text)
	if err != nil {
		return "", fmt.Errorf("not a quoted string: %q", text)
	}
	return unquoted, nil
}

// textFormText returns the text form in an LZ4 block textFormEncode wrote.
func textFormText(block []byte) ([]byte, error) {
	var codec compression.Lz4BlockCodec
	if err := codec.Lz4BlockCodecBuffersAllocateFon(compression.Lz4BlockCodecSizeLimits{Lz4BlockCodecSizeLimitsInputMaximumInBytes: 1, Lz4BlockCodecSizeLimitsOutputMaximumInBytes: compression.MaxRatio*len(block) + 64}); err != nil {
		return nil, err
	}
	defer codec.Close()
	text, err := codec.SerializedBytesDecompressFon(block)
	if err != nil {
		return nil, err
	}
	return append([]byte(nil), text...), nil
}
