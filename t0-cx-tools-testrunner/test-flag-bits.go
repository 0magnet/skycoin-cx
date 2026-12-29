package testrunner

type TestFlagBits uint8

func TestFlagBitsSetFof(b, flag TestFlagBits) TestFlagBits { return b | flag }
func TestFlagBitsSetCheckFof(b, flag TestFlagBits) bool    { return b&flag != 0 }
func TestFlagBitsAllSetCheckFof(b, flag TestFlagBits) bool { return b&flag == flag }
