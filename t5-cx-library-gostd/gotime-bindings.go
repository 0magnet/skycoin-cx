package gostd

import (
	"time"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// gotimeFunctions are the functions of time that CX calls as sys/gotime.
func gotimeFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gotime.Date", RegisteredFunctionDefinitionInputs: "i32 i32 i32 i32 i32 i32 i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeDate},
		{RegisteredFunctionDefinitionName: "gotime.DurationAbs", RegisteredFunctionDefinitionInputs: "i64", RegisteredFunctionDefinitionOutputs: "i64", RegisteredFunctionDefinitionRun: opGotimeDurationAbs, RegisteredFunctionDefinitionVmRun: vmGotimeDurationAbs},
		{RegisteredFunctionDefinitionName: "gotime.DurationHours", RegisteredFunctionDefinitionInputs: "i64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGotimeDurationHours, RegisteredFunctionDefinitionVmRun: vmGotimeDurationHours},
		{RegisteredFunctionDefinitionName: "gotime.DurationMicroseconds", RegisteredFunctionDefinitionInputs: "i64", RegisteredFunctionDefinitionOutputs: "i64", RegisteredFunctionDefinitionRun: opGotimeDurationMicroseconds, RegisteredFunctionDefinitionVmRun: vmGotimeDurationMicroseconds},
		{RegisteredFunctionDefinitionName: "gotime.DurationMilliseconds", RegisteredFunctionDefinitionInputs: "i64", RegisteredFunctionDefinitionOutputs: "i64", RegisteredFunctionDefinitionRun: opGotimeDurationMilliseconds, RegisteredFunctionDefinitionVmRun: vmGotimeDurationMilliseconds},
		{RegisteredFunctionDefinitionName: "gotime.DurationMinutes", RegisteredFunctionDefinitionInputs: "i64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGotimeDurationMinutes, RegisteredFunctionDefinitionVmRun: vmGotimeDurationMinutes},
		{RegisteredFunctionDefinitionName: "gotime.DurationNanoseconds", RegisteredFunctionDefinitionInputs: "i64", RegisteredFunctionDefinitionOutputs: "i64", RegisteredFunctionDefinitionRun: opGotimeDurationNanoseconds, RegisteredFunctionDefinitionVmRun: vmGotimeDurationNanoseconds},
		{RegisteredFunctionDefinitionName: "gotime.DurationRound", RegisteredFunctionDefinitionInputs: "i64 i64", RegisteredFunctionDefinitionOutputs: "i64", RegisteredFunctionDefinitionRun: opGotimeDurationRound, RegisteredFunctionDefinitionVmRun: vmGotimeDurationRound},
		{RegisteredFunctionDefinitionName: "gotime.DurationSeconds", RegisteredFunctionDefinitionInputs: "i64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGotimeDurationSeconds, RegisteredFunctionDefinitionVmRun: vmGotimeDurationSeconds},
		{RegisteredFunctionDefinitionName: "gotime.DurationString", RegisteredFunctionDefinitionInputs: "i64", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGotimeDurationString},
		{RegisteredFunctionDefinitionName: "gotime.DurationTruncate", RegisteredFunctionDefinitionInputs: "i64 i64", RegisteredFunctionDefinitionOutputs: "i64", RegisteredFunctionDefinitionRun: opGotimeDurationTruncate, RegisteredFunctionDefinitionVmRun: vmGotimeDurationTruncate},
		{RegisteredFunctionDefinitionName: "gotime.FixedZone", RegisteredFunctionDefinitionInputs: "str i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeFixedZone},
		{RegisteredFunctionDefinitionName: "gotime.LocationString", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGotimeLocationString},
		{RegisteredFunctionDefinitionName: "gotime.MonthString", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGotimeMonthString},
		{RegisteredFunctionDefinitionName: "gotime.Parse", RegisteredFunctionDefinitionInputs: "str str", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGotimeParse},
		{RegisteredFunctionDefinitionName: "gotime.ParseDuration", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "i64 str", RegisteredFunctionDefinitionRun: opGotimeParseDuration},
		{RegisteredFunctionDefinitionName: "gotime.ParseInLocation", RegisteredFunctionDefinitionInputs: "str str i32", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGotimeParseInLocation},
		{RegisteredFunctionDefinitionName: "gotime.TimeAdd", RegisteredFunctionDefinitionInputs: "i32 i64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeAdd},
		{RegisteredFunctionDefinitionName: "gotime.TimeAddDate", RegisteredFunctionDefinitionInputs: "i32 i32 i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeAddDate},
		{RegisteredFunctionDefinitionName: "gotime.TimeAfter", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGotimeTimeAfter},
		{RegisteredFunctionDefinitionName: "gotime.TimeAppendBinary", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8 str", RegisteredFunctionDefinitionRun: opGotimeTimeAppendBinary},
		{RegisteredFunctionDefinitionName: "gotime.TimeAppendFormat", RegisteredFunctionDefinitionInputs: "i32 []ui8 str", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGotimeTimeAppendFormat},
		{RegisteredFunctionDefinitionName: "gotime.TimeAppendText", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8 str", RegisteredFunctionDefinitionRun: opGotimeTimeAppendText},
		{RegisteredFunctionDefinitionName: "gotime.TimeBefore", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGotimeTimeBefore},
		{RegisteredFunctionDefinitionName: "gotime.TimeClock", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32 i32 i32", RegisteredFunctionDefinitionRun: opGotimeTimeClock},
		{RegisteredFunctionDefinitionName: "gotime.TimeCompare", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeCompare},
		{RegisteredFunctionDefinitionName: "gotime.TimeDate", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32 i32 i32", RegisteredFunctionDefinitionRun: opGotimeTimeDate},
		{RegisteredFunctionDefinitionName: "gotime.TimeDay", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeDay},
		{RegisteredFunctionDefinitionName: "gotime.TimeEqual", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGotimeTimeEqual},
		{RegisteredFunctionDefinitionName: "gotime.TimeFormat", RegisteredFunctionDefinitionInputs: "i32 str", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGotimeTimeFormat},
		{RegisteredFunctionDefinitionName: "gotime.TimeGoString", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGotimeTimeGoString},
		{RegisteredFunctionDefinitionName: "gotime.TimeGobDecode", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGotimeTimeGobDecode},
		{RegisteredFunctionDefinitionName: "gotime.TimeGobEncode", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "[]ui8 str", RegisteredFunctionDefinitionRun: opGotimeTimeGobEncode},
		{RegisteredFunctionDefinitionName: "gotime.TimeHour", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeHour},
		{RegisteredFunctionDefinitionName: "gotime.TimeISOWeek", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32 i32", RegisteredFunctionDefinitionRun: opGotimeTimeISOWeek},
		{RegisteredFunctionDefinitionName: "gotime.TimeIn", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeIn},
		{RegisteredFunctionDefinitionName: "gotime.TimeIsDST", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGotimeTimeIsDST},
		{RegisteredFunctionDefinitionName: "gotime.TimeIsZero", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGotimeTimeIsZero},
		{RegisteredFunctionDefinitionName: "gotime.TimeLocation", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeLocation},
		{RegisteredFunctionDefinitionName: "gotime.TimeMarshalBinary", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "[]ui8 str", RegisteredFunctionDefinitionRun: opGotimeTimeMarshalBinary},
		{RegisteredFunctionDefinitionName: "gotime.TimeMarshalJSON", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "[]ui8 str", RegisteredFunctionDefinitionRun: opGotimeTimeMarshalJSON},
		{RegisteredFunctionDefinitionName: "gotime.TimeMarshalText", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "[]ui8 str", RegisteredFunctionDefinitionRun: opGotimeTimeMarshalText},
		{RegisteredFunctionDefinitionName: "gotime.TimeMinute", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeMinute},
		{RegisteredFunctionDefinitionName: "gotime.TimeMonth", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeMonth},
		{RegisteredFunctionDefinitionName: "gotime.TimeNanosecond", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeNanosecond},
		{RegisteredFunctionDefinitionName: "gotime.TimeRound", RegisteredFunctionDefinitionInputs: "i32 i64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeRound},
		{RegisteredFunctionDefinitionName: "gotime.TimeSecond", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeSecond},
		{RegisteredFunctionDefinitionName: "gotime.TimeString", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGotimeTimeString},
		{RegisteredFunctionDefinitionName: "gotime.TimeSub", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i64", RegisteredFunctionDefinitionRun: opGotimeTimeSub},
		{RegisteredFunctionDefinitionName: "gotime.TimeTruncate", RegisteredFunctionDefinitionInputs: "i32 i64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeTruncate},
		{RegisteredFunctionDefinitionName: "gotime.TimeUTC", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeUTC},
		{RegisteredFunctionDefinitionName: "gotime.TimeUnix", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i64", RegisteredFunctionDefinitionRun: opGotimeTimeUnix},
		{RegisteredFunctionDefinitionName: "gotime.TimeUnixMicro", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i64", RegisteredFunctionDefinitionRun: opGotimeTimeUnixMicro},
		{RegisteredFunctionDefinitionName: "gotime.TimeUnixMilli", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i64", RegisteredFunctionDefinitionRun: opGotimeTimeUnixMilli},
		{RegisteredFunctionDefinitionName: "gotime.TimeUnixNano", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i64", RegisteredFunctionDefinitionRun: opGotimeTimeUnixNano},
		{RegisteredFunctionDefinitionName: "gotime.TimeUnmarshalBinary", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGotimeTimeUnmarshalBinary},
		{RegisteredFunctionDefinitionName: "gotime.TimeUnmarshalJSON", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGotimeTimeUnmarshalJSON},
		{RegisteredFunctionDefinitionName: "gotime.TimeUnmarshalText", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGotimeTimeUnmarshalText},
		{RegisteredFunctionDefinitionName: "gotime.TimeWeekday", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeWeekday},
		{RegisteredFunctionDefinitionName: "gotime.TimeYear", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeYear},
		{RegisteredFunctionDefinitionName: "gotime.TimeYearDay", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeTimeYearDay},
		{RegisteredFunctionDefinitionName: "gotime.TimeZone", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str i32", RegisteredFunctionDefinitionRun: opGotimeTimeZone},
		{RegisteredFunctionDefinitionName: "gotime.TimeZoneBounds", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32 i32", RegisteredFunctionDefinitionRun: opGotimeTimeZoneBounds},
		{RegisteredFunctionDefinitionName: "gotime.UTC", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGotimeUTC},
		{RegisteredFunctionDefinitionName: "gotime.UTCString", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGotimeUTCString},
		{RegisteredFunctionDefinitionName: "gotime.WeekdayString", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGotimeWeekdayString},
		{RegisteredFunctionDefinitionName: "gotime.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "gotime.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGotimeDate is time.Date, func(year int, month Month, day int, hour int, min int, sec int, nsec int, loc *Location) Time.
func opGotimeDate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := int(inputs[0].I32Get(prgrm))
	input1 := time.Month(inputs[1].I32Get(prgrm))
	input2 := int(inputs[2].I32Get(prgrm))
	input3 := int(inputs[3].I32Get(prgrm))
	input4 := int(inputs[4].I32Get(prgrm))
	input5 := int(inputs[5].I32Get(prgrm))
	input6 := int(inputs[6].I32Get(prgrm))
	input7, found7 := objectReferenceObject(prgrm, inputs[7].I32Get(prgrm)).(*time.Location)
	if !found7 {
		objectReferenceFault(prgrm, inputs[7].I32Get(prgrm), (*time.Location)(nil))
		return
	}
	output0 := time.Date(input0, input1, input2, input3, input4, input5, input6, input7)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, &output0, false))
}

// opGotimeDurationAbs is time.Duration.Abs, func() Duration.
func opGotimeDurationAbs(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := time.Duration(inputs[0].I64Get(prgrm))
	output0 := input0.Abs()
	outputs[0].I64Set(prgrm, int64(output0))
}

// vmGotimeDurationAbs is the vm form of opGotimeDurationAbs.
func vmGotimeDurationAbs(memory []byte, block uint32) {
	input0 := time.Duration(valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := input0.Abs()
	valuetypes.I64Write(memory, valuetypes.CxMemoryAddress(block+8), int64(output0))
}

// opGotimeDurationHours is time.Duration.Hours, func() float64.
func opGotimeDurationHours(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := time.Duration(inputs[0].I64Get(prgrm))
	output0 := input0.Hours()
	outputs[0].F64Set(prgrm, output0)
}

// vmGotimeDurationHours is the vm form of opGotimeDurationHours.
func vmGotimeDurationHours(memory []byte, block uint32) {
	input0 := time.Duration(valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := input0.Hours()
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGotimeDurationMicroseconds is time.Duration.Microseconds, func() int64.
func opGotimeDurationMicroseconds(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := time.Duration(inputs[0].I64Get(prgrm))
	output0 := input0.Microseconds()
	outputs[0].I64Set(prgrm, output0)
}

// vmGotimeDurationMicroseconds is the vm form of opGotimeDurationMicroseconds.
func vmGotimeDurationMicroseconds(memory []byte, block uint32) {
	input0 := time.Duration(valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := input0.Microseconds()
	valuetypes.I64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGotimeDurationMilliseconds is time.Duration.Milliseconds, func() int64.
func opGotimeDurationMilliseconds(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := time.Duration(inputs[0].I64Get(prgrm))
	output0 := input0.Milliseconds()
	outputs[0].I64Set(prgrm, output0)
}

// vmGotimeDurationMilliseconds is the vm form of opGotimeDurationMilliseconds.
func vmGotimeDurationMilliseconds(memory []byte, block uint32) {
	input0 := time.Duration(valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := input0.Milliseconds()
	valuetypes.I64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGotimeDurationMinutes is time.Duration.Minutes, func() float64.
func opGotimeDurationMinutes(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := time.Duration(inputs[0].I64Get(prgrm))
	output0 := input0.Minutes()
	outputs[0].F64Set(prgrm, output0)
}

// vmGotimeDurationMinutes is the vm form of opGotimeDurationMinutes.
func vmGotimeDurationMinutes(memory []byte, block uint32) {
	input0 := time.Duration(valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := input0.Minutes()
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGotimeDurationNanoseconds is time.Duration.Nanoseconds, func() int64.
func opGotimeDurationNanoseconds(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := time.Duration(inputs[0].I64Get(prgrm))
	output0 := input0.Nanoseconds()
	outputs[0].I64Set(prgrm, output0)
}

// vmGotimeDurationNanoseconds is the vm form of opGotimeDurationNanoseconds.
func vmGotimeDurationNanoseconds(memory []byte, block uint32) {
	input0 := time.Duration(valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := input0.Nanoseconds()
	valuetypes.I64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGotimeDurationRound is time.Duration.Round, func(m Duration) Duration.
func opGotimeDurationRound(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := time.Duration(inputs[0].I64Get(prgrm))
	input1 := time.Duration(inputs[1].I64Get(prgrm))
	output0 := input0.Round(input1)
	outputs[0].I64Set(prgrm, int64(output0))
}

// vmGotimeDurationRound is the vm form of opGotimeDurationRound.
func vmGotimeDurationRound(memory []byte, block uint32) {
	input0 := time.Duration(valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	input1 := time.Duration(valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(block+8)))
	output0 := input0.Round(input1)
	valuetypes.I64Write(memory, valuetypes.CxMemoryAddress(block+16), int64(output0))
}

// opGotimeDurationSeconds is time.Duration.Seconds, func() float64.
func opGotimeDurationSeconds(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := time.Duration(inputs[0].I64Get(prgrm))
	output0 := input0.Seconds()
	outputs[0].F64Set(prgrm, output0)
}

// vmGotimeDurationSeconds is the vm form of opGotimeDurationSeconds.
func vmGotimeDurationSeconds(memory []byte, block uint32) {
	input0 := time.Duration(valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := input0.Seconds()
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGotimeDurationString is time.Duration.String, func() string.
// VIOLATION STRHOT-459: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeDurationString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := time.Duration(inputs[0].I64Get(prgrm))
	output0 := input0.String()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGotimeDurationTruncate is time.Duration.Truncate, func(m Duration) Duration.
func opGotimeDurationTruncate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := time.Duration(inputs[0].I64Get(prgrm))
	input1 := time.Duration(inputs[1].I64Get(prgrm))
	output0 := input0.Truncate(input1)
	outputs[0].I64Set(prgrm, int64(output0))
}

// vmGotimeDurationTruncate is the vm form of opGotimeDurationTruncate.
func vmGotimeDurationTruncate(memory []byte, block uint32) {
	input0 := time.Duration(valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	input1 := time.Duration(valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(block+8)))
	output0 := input0.Truncate(input1)
	valuetypes.I64Write(memory, valuetypes.CxMemoryAddress(block+16), int64(output0))
}

// opGotimeFixedZone is time.FixedZone, func(name string, offset int) *Location.
// VIOLATION STRHOT-486: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeFixedZone(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := time.FixedZone(input0, input1)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGotimeLocationString is time.Location.String, func() string.
// VIOLATION STRHOT-487: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeLocationString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Location)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Location)(nil))
		return
	}
	output0 := input0.String()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGotimeMonthString is time.Month.String, func() string.
// VIOLATION STRHOT-460: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeMonthString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := time.Month(inputs[0].I32Get(prgrm))
	output0 := input0.String()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGotimeParse is time.Parse, func(layout string, value string) (Time, error).
// VIOLATION STRHOT-488: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeParse(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0, output1 := time.ParseInLocation(input0, input1, time.UTC)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, &output0, false))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGotimeParseDuration is time.ParseDuration, func(s string) (Duration, error).
// VIOLATION STRHOT-461: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeParseDuration(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0, output1 := time.ParseDuration(input0)
	outputs[0].I64Set(prgrm, int64(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGotimeParseInLocation is time.ParseInLocation, func(layout string, value string, loc *Location) (Time, error).
// VIOLATION STRHOT-489: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeParseInLocation(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	input1 := string(inputs[1].StrBytesGet(prgrm))
	input2, found2 := objectReferenceObject(prgrm, inputs[2].I32Get(prgrm)).(*time.Location)
	if !found2 {
		objectReferenceFault(prgrm, inputs[2].I32Get(prgrm), (*time.Location)(nil))
		return
	}
	output0, output1 := time.ParseInLocation(input0, input1, input2)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, &output0, false))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGotimeTimeAdd is time.Time.Add, func(d Duration) Time.
func opGotimeTimeAdd(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1 := time.Duration(inputs[1].I64Get(prgrm))
	output0 := input0.Add(input1)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, &output0, false))
}

// opGotimeTimeAddDate is time.Time.AddDate, func(years int, months int, days int) Time.
func opGotimeTimeAddDate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1 := int(inputs[1].I32Get(prgrm))
	input2 := int(inputs[2].I32Get(prgrm))
	input3 := int(inputs[3].I32Get(prgrm))
	output0 := input0.AddDate(input1, input2, input3)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, &output0, false))
}

// opGotimeTimeAfter is time.Time.After, func(u Time) bool.
func opGotimeTimeAfter(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*time.Time)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.After(*input1)
	outputs[0].BoolSet(prgrm, output0)
}

// opGotimeTimeAppendBinary is time.Time.AppendBinary, func(b []byte) ([]byte, error).
func opGotimeTimeAppendBinary(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.AppendBinary(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGotimeTimeAppendFormat is time.Time.AppendFormat, func(b []byte, layout string) []byte.
// VIOLATION STRHOT-490: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeTimeAppendFormat(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	input2 := string(inputs[2].StrBytesGet(prgrm))
	output0 := input0.AppendFormat(input1, input2)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGotimeTimeAppendText is time.Time.AppendText, func(b []byte) ([]byte, error).
func opGotimeTimeAppendText(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.AppendText(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGotimeTimeBefore is time.Time.Before, func(u Time) bool.
func opGotimeTimeBefore(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*time.Time)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Before(*input1)
	outputs[0].BoolSet(prgrm, output0)
}

// opGotimeTimeClock is time.Time.Clock, func() (hour int, min int, sec int).
func opGotimeTimeClock(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0, output1, output2 := input0.Clock()
	outputs[0].I32Set(prgrm, int32(output0))
	outputs[1].I32Set(prgrm, int32(output1))
	outputs[2].I32Set(prgrm, int32(output2))
}

// opGotimeTimeCompare is time.Time.Compare, func(u Time) int.
func opGotimeTimeCompare(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*time.Time)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Compare(*input1)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGotimeTimeDate is time.Time.Date, func() (year int, month Month, day int).
func opGotimeTimeDate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0, output1, output2 := input0.Date()
	outputs[0].I32Set(prgrm, int32(output0))
	outputs[1].I32Set(prgrm, int32(output1))
	outputs[2].I32Set(prgrm, int32(output2))
}

// opGotimeTimeDay is time.Time.Day, func() int.
func opGotimeTimeDay(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Day()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGotimeTimeEqual is time.Time.Equal, func(u Time) bool.
func opGotimeTimeEqual(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*time.Time)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Equal(*input1)
	outputs[0].BoolSet(prgrm, output0)
}

// opGotimeTimeFormat is time.Time.Format, func(layout string) string.
// VIOLATION STRHOT-491: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeTimeFormat(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0 := input0.Format(input1)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGotimeTimeGoString is time.Time.GoString, func() string.
// VIOLATION STRHOT-492: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeTimeGoString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.GoString()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGotimeTimeGobDecode is time.Time.GobDecode, func(data []byte) error.
func opGotimeTimeGobDecode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := input0.GobDecode(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	errorOutput(prgrm, &outputs[0], output0)
}

// opGotimeTimeGobEncode is time.Time.GobEncode, func() ([]byte, error).
func opGotimeTimeGobEncode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0, output1 := input0.GobEncode()
	sliceUI8Output(prgrm, &outputs[0], output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGotimeTimeHour is time.Time.Hour, func() int.
func opGotimeTimeHour(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Hour()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGotimeTimeISOWeek is time.Time.ISOWeek, func() (year int, week int).
func opGotimeTimeISOWeek(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0, output1 := input0.ISOWeek()
	outputs[0].I32Set(prgrm, int32(output0))
	outputs[1].I32Set(prgrm, int32(output1))
}

// opGotimeTimeIn is time.Time.In, func(loc *Location) Time.
func opGotimeTimeIn(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*time.Location)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*time.Location)(nil))
		return
	}
	output0 := input0.In(input1)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, &output0, false))
}

// opGotimeTimeIsDST is time.Time.IsDST, func() bool.
func opGotimeTimeIsDST(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.IsDST()
	outputs[0].BoolSet(prgrm, output0)
}

// opGotimeTimeIsZero is time.Time.IsZero, func() bool.
func opGotimeTimeIsZero(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.IsZero()
	outputs[0].BoolSet(prgrm, output0)
}

// opGotimeTimeLocation is time.Time.Location, func() *Location.
func opGotimeTimeLocation(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Location()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGotimeTimeMarshalBinary is time.Time.MarshalBinary, func() ([]byte, error).
func opGotimeTimeMarshalBinary(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0, output1 := input0.MarshalBinary()
	sliceUI8Output(prgrm, &outputs[0], output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGotimeTimeMarshalJSON is time.Time.MarshalJSON, func() ([]byte, error).
func opGotimeTimeMarshalJSON(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0, output1 := input0.MarshalJSON()
	sliceUI8Output(prgrm, &outputs[0], output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGotimeTimeMarshalText is time.Time.MarshalText, func() ([]byte, error).
func opGotimeTimeMarshalText(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0, output1 := input0.MarshalText()
	sliceUI8Output(prgrm, &outputs[0], output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGotimeTimeMinute is time.Time.Minute, func() int.
func opGotimeTimeMinute(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Minute()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGotimeTimeMonth is time.Time.Month, func() Month.
func opGotimeTimeMonth(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Month()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGotimeTimeNanosecond is time.Time.Nanosecond, func() int.
func opGotimeTimeNanosecond(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Nanosecond()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGotimeTimeRound is time.Time.Round, func(d Duration) Time.
func opGotimeTimeRound(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1 := time.Duration(inputs[1].I64Get(prgrm))
	output0 := input0.Round(input1)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, &output0, false))
}

// opGotimeTimeSecond is time.Time.Second, func() int.
func opGotimeTimeSecond(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Second()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGotimeTimeString is time.Time.String, func() string.
// VIOLATION STRHOT-493: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeTimeString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.String()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGotimeTimeSub is time.Time.Sub, func(u Time) Duration.
func opGotimeTimeSub(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*time.Time)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Sub(*input1)
	outputs[0].I64Set(prgrm, int64(output0))
}

// opGotimeTimeTruncate is time.Time.Truncate, func(d Duration) Time.
func opGotimeTimeTruncate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1 := time.Duration(inputs[1].I64Get(prgrm))
	output0 := input0.Truncate(input1)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, &output0, false))
}

// opGotimeTimeUTC is time.Time.UTC, func() Time.
func opGotimeTimeUTC(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.UTC()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, &output0, false))
}

// opGotimeTimeUnix is time.Time.Unix, func() int64.
func opGotimeTimeUnix(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Unix()
	outputs[0].I64Set(prgrm, output0)
}

// opGotimeTimeUnixMicro is time.Time.UnixMicro, func() int64.
func opGotimeTimeUnixMicro(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.UnixMicro()
	outputs[0].I64Set(prgrm, output0)
}

// opGotimeTimeUnixMilli is time.Time.UnixMilli, func() int64.
func opGotimeTimeUnixMilli(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.UnixMilli()
	outputs[0].I64Set(prgrm, output0)
}

// opGotimeTimeUnixNano is time.Time.UnixNano, func() int64.
func opGotimeTimeUnixNano(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.UnixNano()
	outputs[0].I64Set(prgrm, output0)
}

// opGotimeTimeUnmarshalBinary is time.Time.UnmarshalBinary, func(data []byte) error.
func opGotimeTimeUnmarshalBinary(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := input0.UnmarshalBinary(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	errorOutput(prgrm, &outputs[0], output0)
}

// opGotimeTimeUnmarshalJSON is time.Time.UnmarshalJSON, func(data []byte) error.
func opGotimeTimeUnmarshalJSON(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := input0.UnmarshalJSON(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	errorOutput(prgrm, &outputs[0], output0)
}

// opGotimeTimeUnmarshalText is time.Time.UnmarshalText, func(data []byte) error.
func opGotimeTimeUnmarshalText(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := input0.UnmarshalText(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	errorOutput(prgrm, &outputs[0], output0)
}

// opGotimeTimeWeekday is time.Time.Weekday, func() Weekday.
func opGotimeTimeWeekday(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Weekday()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGotimeTimeYear is time.Time.Year, func() int.
func opGotimeTimeYear(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.Year()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGotimeTimeYearDay is time.Time.YearDay, func() int.
func opGotimeTimeYearDay(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0 := input0.YearDay()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGotimeTimeZone is time.Time.Zone, func() (name string, offset int).
// VIOLATION STRHOT-494: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeTimeZone(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0, output1 := input0.Zone()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
	outputs[1].I32Set(prgrm, int32(output1))
}

// opGotimeTimeZoneBounds is time.Time.ZoneBounds, func() (start Time, end Time).
func opGotimeTimeZoneBounds(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*time.Time)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*time.Time)(nil))
		return
	}
	output0, output1 := input0.ZoneBounds()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, &output0, false))
	outputs[1].I32Set(prgrm, objectReferenceAdd(prgrm, &output1, false))
}

// opGotimeUTC is time.UTC, the variable, as a new reference.
func opGotimeUTC(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := time.UTC
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGotimeUTCString is time.UTC.String, func() string.
// VIOLATION STRHOT-462: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeUTCString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := time.UTC.String()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGotimeWeekdayString is time.Weekday.String, func() string.
// VIOLATION STRHOT-463: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGotimeWeekdayString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := time.Weekday(inputs[0].I32Get(prgrm))
	output0 := input0.String()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}
