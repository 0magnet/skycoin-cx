package cx

import (
	"archive/tar"
	"bytes"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"

	"github.com/skycoin/skycoin-cx/t1-cx-command-corearchive"
)

// coresArchiveTestCoresWrite writes a stand-in for every core of goos, which
// share most of their bytes as real cores do, and returns the directory and
// the cores by file name.
func coresArchiveTestCoresWrite(t *testing.T, goos corearchive.PlatformOperatingSystemName) (string, map[corearchive.CxRuntimeExecutableArchiveFileName][]byte) {
	t.Helper()
	directory := t.TempDir()
	// Random bytes, so only the cores before a core in the window compress it.
	shared, generator := make([]byte, 128<<10), rand.New(rand.NewPCG(1, 2))
	for index := range shared {
		shared[index] = byte(generator.Uint32())
	}
	cores := map[corearchive.CxRuntimeExecutableArchiveFileName][]byte{}
	for index, libraries := range corearchive.LibrarySets {
		name := corearchive.FileName(libraries, goos)
		core := append([]byte(nil), shared...)
		core = append(core, []byte(strings.Repeat(string(name), index+1))...)
		if err := os.WriteFile(filepath.Join(directory, string(name)), core, 0o755); err != nil {
			t.Fatal(err)
		}
		cores[name] = core
	}
	return directory, cores
}

// coresArchiveTestByteFlip returns archive with one byte of the core
// coreFileName changed, recompressed, so its sums file no longer matches.
func coresArchiveTestByteFlip(t *testing.T, archive []byte, coreFileName corearchive.CxRuntimeExecutableArchiveFileName) []byte {
	t.Helper()
	decoder, err := zstd.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	defer decoder.Close()
	var flipped bytes.Buffer
	encoder, err := zstd.NewWriter(&flipped)
	if err != nil {
		t.Fatal(err)
	}
	entries, writer := tar.NewReader(decoder), tar.NewWriter(encoder)
	for {
		header, err := entries.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(entries)
		if err != nil {
			t.Fatal(err)
		}
		if corearchive.CxRuntimeExecutableArchiveFileName(header.Name) == coreFileName {
			content[0] ^= 1
		}
		if err := writer.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := encoder.Close(); err != nil {
		t.Fatal(err)
	}
	return flipped.Bytes()
}

// The archive the command writes holds every core and the platform, reads
// back through the reader cx uses, is one solid stream, is the same for the
// same cores, and a changed core in it is refused.
func TestIntegrationCoresArchiveWrite(t *testing.T) {
	for _, goos := range []corearchive.PlatformOperatingSystemName{"linux", "windows"} {
		directory, cores := coresArchiveTestCoresWrite(t, goos)
		output := t.TempDir()
		first, second := filepath.Join(output, "first.tar.zst"), filepath.Join(output, "second.tar.zst")
		for _, path := range []string{first, second} {
			if output, succeeded := sourceFilePathRun(t, ".", nil, coresCommand, "--archive-write", path, "--runtime-executable-folder", directory, "--platform-operating-system", string(goos), "--platform-architecture=arm64"); !succeeded {
				t.Fatalf("%s: %s", goos, output)
			}
		}
		archive, err := os.ReadFile(first)
		if err != nil {
			t.Fatal(err)
		}
		if again, err := os.ReadFile(second); err != nil || !bytes.Equal(archive, again) {
			t.Fatalf("%s: two archives of the same cores differ", goos)
		}
		if platform, err := corearchive.CxRuntimeExecutableArchivePlatformReadFof(archive); err != nil || string(platform) != string(goos)+"/arm64" {
			t.Fatalf("%s: platform %q, %v", goos, platform, err)
		}
		total := 0
		for name, want := range cores {
			total += len(want)
			if goos == "windows" && !strings.HasSuffix(string(name), ".exe") {
				t.Errorf("windows core %s has no .exe", name)
			}
			core, err := corearchive.CxRuntimeExecutableExtractFof(archive, name)
			if err != nil || !bytes.Equal(core, want) {
				t.Fatalf("%s: core %s extracted %d bytes, %v, want the %d written", goos, name, len(core), err, len(want))
			}
		}
		if len(archive)*10 > total {
			t.Errorf("%s: archive of %d bytes for %d bytes of cores that share their code, want one solid stream", goos, len(archive), total)
		}
		if _, err := corearchive.CxRuntimeExecutableExtractFof(archive, "cx-core-gl"); err == nil {
			t.Errorf("%s: a core the archive lacks was extracted", goos)
		}
		name := corearchive.FileName(corearchive.LibrarySets[1], goos)
		if _, err := corearchive.CxRuntimeExecutableExtractFof(coresArchiveTestByteFlip(t, archive, name), name); err == nil {
			t.Errorf("%s: a core that does not match the sums was extracted", goos)
		}
	}
}

func TestIntegrationCoresArchiveWriteRefusals(t *testing.T) {
	directory, _ := coresArchiveTestCoresWrite(t, "linux")
	if err := os.Remove(filepath.Join(directory, "cx-core-net-cipher")); err != nil {
		t.Fatal(err)
	}
	archivePath := filepath.Join(t.TempDir(), "archive.tar.zst")
	// The core folder and the archive are host paths, and a core path in a
	// relative folder of 250 bytes is over 255, see docs/HostPaths.md.
	for _, refusal := range []struct {
		arguments []string
		want      string
	}{
		{[]string{"--archive-write", archivePath, "--runtime-executable-folder", directory, "--platform-operating-system", "linux"}, "cx-core-net-cipher"},
		{[]string{"--runtime-executable-folder", directory}, "writing an archive needs --archive-write and --runtime-executable-folder"},
		{[]string{"--archive-write", archivePath}, "writing an archive needs --archive-write and --runtime-executable-folder"},
		{[]string{"--archive-write", archivePath, "--runtime-executable-folder", directory, "bin"}, "cx cores takes no arguments, not bin"},
		{[]string{"--archive", archivePath}, "flag provided but not defined: -archive"},
		{[]string{"--archive-write", archivePath, "--runtime-executable-folder", "caf\u00e9"}, "--runtime-executable-folder: path \"caf\u00e9\" holds byte 0xc3 at offset 3"},
		{[]string{"--archive-write", "caf\u00e9.tar.zst", "--runtime-executable-folder", directory}, "--archive-write: path \"caf\u00e9.tar.zst\" holds byte 0xc3 at offset 3"},
		{[]string{"--archive-write", archivePath, "--runtime-executable-folder", strings.Repeat("d", 250)}, "longer than 255"},
	} {
		if output, succeeded := sourceFilePathRun(t, ".", nil, append([]string{coresCommand}, refusal.arguments...)...); succeeded || !strings.Contains(output, refusal.want) {
			t.Errorf("cx cores %s succeeded %v, printed\n%s\nwant %q", strings.Join(refusal.arguments, " "), succeeded, output, refusal.want)
		}
	}
	if _, err := os.Stat(archivePath); err == nil {
		t.Error("a refused cx cores wrote an archive")
	}
}
