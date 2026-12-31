package cx

// The core archive holds the cx build cores of one platform as one zstd compressed tar
// stream (decision D233). The cores share most of their code, so one solid stream is about
// an eighth of their size, where each compressed alone is about a third.

import (
	"archive/tar"
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/klauspost/compress/zstd"

	syspackages "github.com/skycoin/skycoin-cx/t0-cx-compiler-built-in-package-names"
	hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"
	digest "github.com/skycoin/skycoin-cx/t0-cx-runtime-hash-blake3-256"
)

// cxRuntimeExecutableArchiveWindowBytes is the zstd window. A core is about 5.5 MB, so the window holds
// the previous cores, and the decoder never keeps more than this in memory.
const cxRuntimeExecutableArchiveWindowBytes = 32 << 20

// cxRuntimeExecutableLibrarySets are the system library sets of the cx build cores, one core
// each, in the order and spelling of CORE_LIBRARY_SETS in the Makefile.
var cxRuntimeExecutableLibrarySets = [][]syspackages.PackageLibraryName{
	{}, {"file"}, {"net"}, {"osproc"}, {"file", "net"}, {"file", "osproc"}, {"net", "osproc"}, {"file", "net", "osproc"},
	{"cipher"}, {"file", "cipher"}, {"net", "cipher"}, {"osproc", "cipher"}, {"file", "net", "cipher"}, {"file", "osproc", "cipher"}, {"net", "osproc", "cipher"}, {"file", "net", "osproc", "cipher"},
}

// cxRuntimeExecutableFileNameOfLibraries returns the file name of the core that links exactly libraries,
// in number order, for goos: cx-core, then -<library> for each, so
// cx-core-file-net links file and net.
func cxRuntimeExecutableFileNameOfLibraries(libraries []syspackages.PackageLibraryName, goos PlatformOperatingSystemName) cxRuntimeExecutableArchiveFileName {
	coreFileName := cxRuntimeExecutableFileNamePrefix
	for _, library := range libraries {
		coreFileName += "-" + cxRuntimeExecutableArchiveFileName(library)
	}
	if goos == "windows" {
		coreFileName += ".exe"
	}
	return coreFileName
}

// cxRuntimeExecutableBuildTagsOfLibraries returns the go build tags that select libraries in
// t3-cx-terminal-program-serialized-program-runner, cxcorelibrary<library> for each.
func cxRuntimeExecutableBuildTagsOfLibraries(libraries []syspackages.PackageLibraryName) []string {
	tags := make([]string, 0, len(libraries))
	for _, library := range libraries {
		tags = append(tags, "cxcorelibrary"+string(library))
	}
	return tags
}

// cxRuntimeExecutableSumsFormat returns the sums file of cores, a map of file name to file.
func cxRuntimeExecutableSumsFormat(cores map[cxRuntimeExecutableArchiveFileName][]byte) []byte {
	coreFileNames := make([]cxRuntimeExecutableArchiveFileName, 0, len(cores))
	for coreFileName := range cores {
		coreFileNames = append(coreFileNames, coreFileName)
	}
	sort.Slice(coreFileNames, func(left, right int) bool { return coreFileNames[left] < coreFileNames[right] })
	var sums bytes.Buffer
	for _, coreFileName := range coreFileNames {
		hash := digest.CxHashOfBytes(cores[coreFileName])
		fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(hash[:]), coreFileName)
	}
	return sums.Bytes()
}

// cxRuntimeExecutableSumsParse returns the hash in hex of each file name of a sums file.
func cxRuntimeExecutableSumsParse(sums []byte) (map[cxRuntimeExecutableArchiveFileName]cxRuntimeExecutableArchiveFileHashHexText, error) {
	hashes := map[cxRuntimeExecutableArchiveFileName]cxRuntimeExecutableArchiveFileHashHexText{}
	for _, line := range bytes.Split(bytes.TrimSuffix(sums, []byte("\n")), []byte("\n")) {
		hash, coreFileName, found := bytes.Cut(line, []byte("  "))
		if !found || len(hash) != 2*digest.CxHashSizeBytes || len(coreFileName) == 0 {
			return nil, fmt.Errorf("%s: bad line %q", cxRuntimeExecutableSumsFileName, line)
		}
		hashes[cxRuntimeExecutableArchiveFileName(coreFileName)] = cxRuntimeExecutableArchiveFileHashHexText(hash)
	}
	return hashes, nil
}

// cxRuntimeExecutableSumMatches reports whether core is the file coreFileName of hashes.
func cxRuntimeExecutableSumMatches(hashes map[cxRuntimeExecutableArchiveFileName]cxRuntimeExecutableArchiveFileHashHexText, coreFileName cxRuntimeExecutableArchiveFileName, core []byte) bool {
	hash := digest.CxHashOfBytes(core)
	return hashes[coreFileName] != "" && hashes[coreFileName] == cxRuntimeExecutableArchiveFileHashHexText(hex.EncodeToString(hash[:]))
}

// cxRuntimeExecutableArchiveWriteFon writes the archive of the cores of directory for goos and goarch,
// every core of cxRuntimeExecutableLibrarySets, to w. The same cores always give the same
// archive.
func cxRuntimeExecutableArchiveWriteFon(w io.Writer, directory hostpath.CxRuntimeExecutableDirectory, goos PlatformOperatingSystemName, goarch PlatformArchitectureName) error {
	cores := map[cxRuntimeExecutableArchiveFileName][]byte{}
	var coreFileNames []cxRuntimeExecutableArchiveFileName
	for _, libraries := range cxRuntimeExecutableLibrarySets {
		coreFileName := cxRuntimeExecutableFileNameOfLibraries(libraries, goos)
		corePath, err := directory.CxRuntimeExecutableFilePathJoinFof(string(coreFileName))
		if err != nil {
			return err
		}
		core, err := os.ReadFile(corePath.HostPathTextReadFof())
		if err != nil {
			return err
		}
		cores[coreFileName] = core
		coreFileNames = append(coreFileNames, coreFileName)
	}
	encoder, err := zstd.NewWriter(w, zstd.WithEncoderLevel(zstd.SpeedBestCompression), zstd.WithWindowSize(cxRuntimeExecutableArchiveWindowBytes), zstd.WithEncoderConcurrency(1))
	if err != nil {
		return err
	}
	archive := tar.NewWriter(encoder)
	entryWrite := func(entryFileName cxRuntimeExecutableArchiveFileName, mode int64, content []byte) error {
		header := &tar.Header{Name: string(entryFileName), Mode: mode, Size: int64(len(content)), Format: tar.FormatUSTAR}
		if err := archive.WriteHeader(header); err != nil {
			return err
		}
		_, err := archive.Write(content)
		return err
	}
	if err := entryWrite(cxRuntimeExecutableArchivePlatformFileName, 0o644, []byte(PlatformTextOf(goos, goarch)+"\n")); err != nil {
		return err
	}
	if err := entryWrite(cxRuntimeExecutableSumsFileName, 0o644, cxRuntimeExecutableSumsFormat(cores)); err != nil {
		return err
	}
	for _, coreFileName := range coreFileNames {
		if err := entryWrite(coreFileName, 0o755, cores[coreFileName]); err != nil {
			return err
		}
	}
	if err := archive.Close(); err != nil {
		return err
	}
	return encoder.Close()
}

// errCxRuntimeExecutableArchiveEntryMissing is the error of cxRuntimeExecutableExtractFof for an entry the archive lacks.
var errCxRuntimeExecutableArchiveEntryMissing = errors.New("not in the core archive")

// cxRuntimeExecutableArchiveEntryRead returns the entry entryFileName of archive, reading the stream
// only up to it.
func cxRuntimeExecutableArchiveEntryRead(archive []byte, entryFileName cxRuntimeExecutableArchiveFileName) ([]byte, error) {
	decoder, err := zstd.NewReader(bytes.NewReader(archive), zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxWindow(cxRuntimeExecutableArchiveWindowBytes))
	if err != nil {
		return nil, err
	}
	defer decoder.Close()
	entries := tar.NewReader(decoder)
	for {
		header, err := entries.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("%s: %w", entryFileName, errCxRuntimeExecutableArchiveEntryMissing)
		}
		if err != nil {
			return nil, fmt.Errorf("core archive: %w", err)
		}
		if cxRuntimeExecutableArchiveFileName(header.Name) == entryFileName {
			return io.ReadAll(entries)
		}
	}
}

// cxRuntimeExecutableArchivePlatformReadFof returns the goos/goarch of the cores of archive.
func cxRuntimeExecutableArchivePlatformReadFof(archive []byte) (PlatformText, error) {
	platform, err := cxRuntimeExecutableArchiveEntryRead(archive, cxRuntimeExecutableArchivePlatformFileName)
	return PlatformText(bytes.TrimSuffix(platform, []byte("\n"))), err
}

// cxRuntimeExecutableArchiveFileHashesReadFof returns the hashes of the sums file of archive.
func cxRuntimeExecutableArchiveFileHashesReadFof(archive []byte) (map[cxRuntimeExecutableArchiveFileName]cxRuntimeExecutableArchiveFileHashHexText, error) {
	sums, err := cxRuntimeExecutableArchiveEntryRead(archive, cxRuntimeExecutableSumsFileName)
	if err != nil {
		return nil, err
	}
	return cxRuntimeExecutableSumsParse(sums)
}

// cxRuntimeExecutableExtractFof returns the core coreFileName of archive after checking it
// against the sums file of the archive.
func cxRuntimeExecutableExtractFof(archive []byte, coreFileName cxRuntimeExecutableArchiveFileName) ([]byte, error) {
	hashes, err := cxRuntimeExecutableArchiveFileHashesReadFof(archive)
	if err != nil {
		return nil, err
	}
	core, err := cxRuntimeExecutableArchiveEntryRead(archive, coreFileName)
	if err != nil {
		return nil, err
	}
	if !cxRuntimeExecutableSumMatches(hashes, coreFileName, core) {
		return nil, fmt.Errorf("%s: the core archive holds a core that does not match its %s", coreFileName, cxRuntimeExecutableSumsFileName)
	}
	return core, nil
}
