package testrunner

type CxTestExecutorOptions struct {
	CxTestExecutorOptionsCxExecutablePath        ExecutablePathText
	CxTestExecutorOptionsWorkingDirectoryPath    DirectoryPathText
	CxTestExecutorOptionsTestFlagBits            TestFlagBits
	CxTestExecutorOptionsLogFlagBits             TestFlagBits
	CxTestExecutorOptionsTimeoutDefaultInSeconds int
}
