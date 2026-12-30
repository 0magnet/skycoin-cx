package typechecker

import "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"

// Types Map
var TypesMap map[string]valuetypes.CxTypeCode = map[string]valuetypes.CxTypeCode{

	"bool": valuetypes.CxTypeCodeBool,

	"i8":  valuetypes.CxTypeCodeI8,
	"i16": valuetypes.CxTypeCodeI16,
	"i32": valuetypes.CxTypeCodeI32,
	"i64": valuetypes.CxTypeCodeI64,

	"ui8":  valuetypes.CxTypeCodeUi8,
	"ui16": valuetypes.CxTypeCodeUi16,
	"ui32": valuetypes.CxTypeCodeUi32,
	"ui64": valuetypes.CxTypeCodeUi64,

	"f32": valuetypes.CxTypeCodeF32,
	"f64": valuetypes.CxTypeCodeF64,

	"str": valuetypes.CxTypeCodeText,
	"aff": valuetypes.CxTypeCodeAffordance,
}
