package testrunner

const (
	TestNone   TestFlagBits = 0
	TestStable TestFlagBits = 1 << iota
	TestIssue
	TestGui
	TestExamples
	TestAll = TestStable | TestIssue | TestGui | TestExamples
)

// FlagBitName is the word of one bit in the --log, --enable-tests and
// --disable-tests flags.
type FlagBitName string

var TestFlagBitsByName = map[FlagBitName]TestFlagBits{
	"all":      TestAll,
	"stable":   TestStable,
	"issue":    TestIssue,
	"gui":      TestGui,
	"examples": TestExamples,
}

const (
	TestLogFlagBitsNone    TestFlagBits = 0
	TestLogFlagBitsSuccess TestFlagBits = 1 << iota
	TestLogFlagBitsStderr
	TestLogFlagBitsFail
	TestLogFlagBitsSkip
	TestLogFlagBitsTime
	TestLogFlagBitsAll = TestLogFlagBitsSuccess | TestLogFlagBitsStderr | TestLogFlagBitsFail | TestLogFlagBitsSkip | TestLogFlagBitsTime
)

var TestLogFlagBitsByName = map[FlagBitName]TestFlagBits{
	"all":     TestLogFlagBitsAll,
	"success": TestLogFlagBitsSuccess,
	"stderr":  TestLogFlagBitsStderr,
	"fail":    TestLogFlagBitsFail,
	"skip":    TestLogFlagBitsSkip,
	"time":    TestLogFlagBitsTime,
}
