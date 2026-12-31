package ast

// OsprocProgramCommandRunFunction is OsprocCommandRunFunction for the run of
// prgrm, so that every run of a program can have the same one.
type OsprocProgramCommandRunFunction func(prgrm *CXProgram, command []byte, outputSizeMaxBytes int32, timeoutMilliseconds int32, directory []byte) (runError int32, exitCode int32, output []byte)
