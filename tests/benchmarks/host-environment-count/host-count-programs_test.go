package hostenvironmentcount

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const hostCountLibrariesFlag = "--enable=file,clock,random,cx-host-abi"

// hostCountLoadedText is what each program prints first.
const hostCountLoadedText = "loaded\n"

// hostCountProgram is one CX program as source text, source file and serialized program.
type hostCountProgram struct {
	hostCountProgramSourceText     string
	hostCountProgramSourcePath     string
	hostCountProgramSerializedPath string
	hostCountProgramOutputText     string
}

// hostCountPrograms are the programs of the stages. hostCountProgramsLoad is compute without rounds.
type hostCountPrograms struct {
	hostCountProgramsLoad    hostCountProgram
	hostCountProgramsCompute hostCountProgram
	hostCountProgramsFiles   hostCountProgram
	hostCountProgramsWait    hostCountProgram
}

// hostCountComputeOutputText computes what compute.cx prints after rounds.
func hostCountComputeOutputText(rounds int64) string {
	hash := int64(1469598103934665603)
	for round := range rounds {
		hash = (hash + round) * 1099511628211
	}
	return fmt.Sprintf("%s%d\n", hostCountLoadedText, hash)
}

// hostCountProgramsBuild writes each program to the folder of the results and serializes it
// with cx build.
func hostCountProgramsBuild(options hostCountOptions) (hostCountPrograms, error) {
	var programs hostCountPrograms
	folderPath := filepath.Join(options.hostCountOptionsResultsFolderPath, "programs")
	if err := os.MkdirAll(folderPath, 0o755); err != nil {
		return programs, err
	}
	for _, definition := range []struct {
		program        *hostCountProgram
		name           string
		sourceFileName string
		roundsRemoved  bool
		outputText     string
	}{
		{&programs.hostCountProgramsLoad, "load", "compute.cx", true, hostCountComputeOutputText(0)},
		{&programs.hostCountProgramsCompute, "compute", "compute.cx", false, hostCountComputeOutputText(1000000)},
		{&programs.hostCountProgramsFiles, "files", "files.cx", false, hostCountLoadedText + "errors 0, sum 16908288\n"},
		{&programs.hostCountProgramsWait, "wait", "wait.cx", false, hostCountLoadedText},
	} {
		source, err := os.ReadFile(filepath.Join(options.hostCountOptionsProgramsFolderPath, definition.sourceFileName))
		if err != nil {
			return programs, err
		}
		if definition.roundsRemoved {
			changed := bytes.Replace(source, []byte("var rounds i64 = 1000000L"), []byte("var rounds i64 = 0L"), 1)
			if bytes.Equal(changed, source) {
				return programs, fmt.Errorf("%s has no count of rounds to replace", definition.sourceFileName)
			}
			source = changed
		}
		program := hostCountProgram{string(source), filepath.Join(folderPath, definition.name+".cx"), filepath.Join(folderPath, definition.name), definition.outputText}
		if err := os.WriteFile(program.hostCountProgramSourcePath, source, 0o644); err != nil {
			return programs, err
		}
		if output, err := exec.Command(options.hostCountOptionsCxPath, "build", hostCountLibrariesFlag, "-o", program.hostCountProgramSerializedPath, program.hostCountProgramSourcePath).CombinedOutput(); err != nil {
			return programs, fmt.Errorf("cx build: %w\n%s", err, output)
		}
		*definition.program = program
	}
	return programs, nil
}
