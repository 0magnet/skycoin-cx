package opcodetable

// Opcode lifecycle events in version order, see opcode-lifecycle-table.go for the conventions.
//
// version     event         number name (a rename lists the old name, then the new)
// 0000000000  assigned      every row of OpcodeLifecycleTable with version added 0
// 2611200001  assigned      586 str.equal_by_value
// 2611200001  assigned      587 str.equal_by_pointer
// 2611200001  assigned      588 str.compare_by_value
// 2611200001  assigned      589 ptr.eq
// 2611200001  assigned      590 ptr.uneq
// 2611200001  deprecated    559 str.eq
// 2611200001  deprecated    560 str.uneq
// 2611200001  deprecated    582 str.lt
// 2611200001  deprecated    583 str.lteq
// 2611200001  deprecated    584 str.gt
// 2611200001  deprecated    585 str.gteq
// 2611200002  assigned      792 string.ByteLength
// 2611200002  assigned      793 string.BytesOfString
// 2611200002  assigned      794 string.StringOfBytes
// 2611200002  renamed       561 str.concat string.Concatenation
// 2611200002  renamed       562 str.i8 string.ParseDecimalI8
// 2611200002  renamed       563 str.i16 string.ParseDecimalI16
// 2611200002  renamed       564 str.i32 string.ParseDecimalI32
// 2611200002  renamed       565 str.i64 string.ParseDecimalI64
// 2611200002  renamed       566 str.ui8 string.ParseDecimalUI8
// 2611200002  renamed       567 str.ui16 string.ParseDecimalUI16
// 2611200002  renamed       568 str.ui32 string.ParseDecimalUI32
// 2611200002  renamed       569 str.ui64 string.ParseDecimalUI64
// 2611200002  renamed       570 str.f32 string.ParseFloatF32
// 2611200002  renamed       571 str.f64 string.ParseFloatF64
// 2611200002  renamed       572 str.print string.PrintLine
// 2611200002  renamed       573 str.substr string.SubstringByByteRange
// 2611200002  renamed       574 str.index string.ByteIndexOfFirstSubstring
// 2611200002  renamed       575 str.lastindex string.ByteIndexOfLastSubstring
// 2611200002  renamed       576 str.trimspace string.TrimSurroundingWhitespace
// 2611200002  renamed       586 str.equal_by_value string.EqualityByByteValue
// 2611200002  renamed       587 str.equal_by_pointer string.EqualityByHeapPointer
// 2611200002  renamed       588 str.compare_by_value string.OrderingByByteValue
// 2611200002  renamed       756 glfw.func_i32_i32 glfw.RegisterCallbackI32I32
// 2611200002  renamed       757 glfw.call_i32_i32 glfw.InvokeCallbackI32I32
// 2611230001  assigned      795 LibraryCall
// 2611230001  deprecated    138 os.GetWorkingDirectory
// 2611230001  deprecated    139 os.LogFile
// 2611230001  deprecated    140 os.Open
// 2611230001  deprecated    141 os.Create
// 2611230001  deprecated    142 os.Close
// 2611230001  deprecated    143 os.Seek
// 2611230001  deprecated    144 os.ReadStr
// 2611230001  deprecated    145 os.ReadF64
// 2611230001  deprecated    146 os.ReadF32
// 2611230001  deprecated    147 os.ReadUI64
// 2611230001  deprecated    148 os.ReadUI32
// 2611230001  deprecated    149 os.ReadUI16
// 2611230001  deprecated    150 os.ReadUI8
// 2611230001  deprecated    151 os.ReadI64
// 2611230001  deprecated    152 os.ReadI32
// 2611230001  deprecated    153 os.ReadI16
// 2611230001  deprecated    154 os.ReadI8
// 2611230001  deprecated    155 os.ReadBOOL
// 2611230001  deprecated    156 os.ReadF64Slice
// 2611230001  deprecated    157 os.ReadF32Slice
// 2611230001  deprecated    158 os.ReadUI64Slice
// 2611230001  deprecated    159 os.ReadUI32Slice
// 2611230001  deprecated    160 os.ReadUI16Slice
// 2611230001  deprecated    161 os.ReadUI8Slice
// 2611230001  deprecated    162 os.ReadI64Slice
// 2611230001  deprecated    163 os.ReadI32Slice
// 2611230001  deprecated    164 os.ReadI16Slice
// 2611230001  deprecated    165 os.ReadI8Slice
// 2611230001  deprecated    166 os.ReadAllText
// 2611230001  deprecated    167 os.WriteStr
// 2611230001  deprecated    168 os.WriteF64
// 2611230001  deprecated    169 os.WriteF32
// 2611230001  deprecated    170 os.WriteUI64
// 2611230001  deprecated    171 os.WriteUI32
// 2611230001  deprecated    172 os.WriteUI16
// 2611230001  deprecated    173 os.WriteUI8
// 2611230001  deprecated    174 os.WriteI64
// 2611230001  deprecated    175 os.WriteI32
// 2611230001  deprecated    176 os.WriteI16
// 2611230001  deprecated    177 os.WriteI8
// 2611230001  deprecated    178 os.WriteBOOL
// 2611230001  deprecated    179 os.WriteF64Slice
// 2611230001  deprecated    180 os.WriteF32Slice
// 2611230001  deprecated    181 os.WriteUI64Slice
// 2611230001  deprecated    182 os.WriteUI32Slice
// 2611230001  deprecated    183 os.WriteUI16Slice
// 2611230001  deprecated    184 os.WriteUI8Slice
// 2611230001  deprecated    185 os.WriteI64Slice
// 2611230001  deprecated    186 os.WriteI32Slice
// 2611230001  deprecated    187 os.WriteI16Slice
// 2611230001  deprecated    188 os.WriteI8Slice
// 2611230001  deprecated    189 os.Run
// 2611230001  deprecated    191 json.Open
// 2611230001  deprecated    192 json.Close
// 2611230001  deprecated    193 json.More
// 2611230001  deprecated    194 json.Next
// 2611230001  deprecated    195 json.Type
// 2611230001  deprecated    196 json.Delim
// 2611230001  deprecated    197 json.Bool
// 2611230001  deprecated    198 json.Float64
// 2611230001  deprecated    199 json.Int64
// 2611230001  deprecated    200 json.Str
// 2611230001  deprecated    201 StartCPUProfile
// 2611230001  deprecated    202 StopCPUProfile
// 2611230001  deprecated    206 tcp.Dial
// 2611230001  deprecated    207 tcp.Listen
// 2611230001  deprecated    208 tcp.Accept
// 2611230001  deprecated    209 tcp.Close
// 2611240001  deprecated    592 gl.Destroy
// 2611240001  deprecated    593 gl.Strs
// 2611240001  deprecated    594 gl.Free
// 2611240003  deprecated    134 cipher.GenerateKeyPair
// 2611250002  deprecated    580 aff.print
// 2611250002  deprecated    581 aff.query
// 2611250003  assigned      796 cipher.HashOfBytes
// 2611250003  assigned      797 cipher.HashStateNew
// 2611250003  assigned      798 cipher.HashStateWrite
// 2611250003  assigned      799 cipher.HashStateSum
// 2611250003  assigned      800 cipher.HashStateRelease
// 2611250003  assigned      801 cipher.SignatureVerify
// 2611250003  assigned      802 cipher.SignatureRecoverPubKey
// 2611250003  assigned      803 cipher.SignatureSign
// 2611250003  assigned      804 cipher.KeyPairGenerate
// 2611250004  assigned      805 net.Update
// 2611250004  assigned      806 net.ReadyCount
// 2611250004  assigned      807 net.ReadyNext
// 2611250004  assigned      808 net.Clock
// 2611250004  assigned      809 net.Read
// 2611250004  assigned      810 net.Write
// 2611250004  assigned      811 net.Close
// 2611250004  assigned      812 net.TimeoutSet
// 2611250004  assigned      813 net.TCPListen
// 2611250004  assigned      814 net.TCPDial
// 2611250004  assigned      815 net.UDPListen
// 2611250004  assigned      816 net.UDPDial
// 2611250004  assigned      817 net.UDPReadFrom
// 2611250004  assigned      818 net.UDPWriteTo
// 2611250004  assigned      819 net.UDPPeerResolve
// 2611250005  assigned      820 os.GetWorkingDirectory
// 2611250005  assigned      821 os.LogFile
// 2611250005  assigned      822 os.Open
// 2611250005  assigned      823 os.Create
// 2611250005  assigned      824 os.Close
// 2611250005  assigned      825 os.Seek
// 2611250005  assigned      826 os.ReadStr
// 2611250005  assigned      827 os.ReadF64
// 2611250005  assigned      828 os.ReadF32
// 2611250005  assigned      829 os.ReadUI64
// 2611250005  assigned      830 os.ReadUI32
// 2611250005  assigned      831 os.ReadUI16
// 2611250005  assigned      832 os.ReadUI8
// 2611250005  assigned      833 os.ReadI64
// 2611250005  assigned      834 os.ReadI32
// 2611250005  assigned      835 os.ReadI16
// 2611250005  assigned      836 os.ReadI8
// 2611250005  assigned      837 os.ReadBOOL
// 2611250005  assigned      838 os.ReadF64Slice
// 2611250005  assigned      839 os.ReadF32Slice
// 2611250005  assigned      840 os.ReadUI64Slice
// 2611250005  assigned      841 os.ReadUI32Slice
// 2611250005  assigned      842 os.ReadUI16Slice
// 2611250005  assigned      843 os.ReadUI8Slice
// 2611250005  assigned      844 os.ReadI64Slice
// 2611250005  assigned      845 os.ReadI32Slice
// 2611250005  assigned      846 os.ReadI16Slice
// 2611250005  assigned      847 os.ReadI8Slice
// 2611250005  assigned      848 os.ReadAllText
// 2611250005  assigned      849 os.WriteStr
// 2611250005  assigned      850 os.WriteF64
// 2611250005  assigned      851 os.WriteF32
// 2611250005  assigned      852 os.WriteUI64
// 2611250005  assigned      853 os.WriteUI32
// 2611250005  assigned      854 os.WriteUI16
// 2611250005  assigned      855 os.WriteUI8
// 2611250005  assigned      856 os.WriteI64
// 2611250005  assigned      857 os.WriteI32
// 2611250005  assigned      858 os.WriteI16
// 2611250005  assigned      859 os.WriteI8
// 2611250005  assigned      860 os.WriteBOOL
// 2611250005  assigned      861 os.WriteF64Slice
// 2611250005  assigned      862 os.WriteF32Slice
// 2611250005  assigned      863 os.WriteUI64Slice
// 2611250005  assigned      864 os.WriteUI32Slice
// 2611250005  assigned      865 os.WriteUI16Slice
// 2611250005  assigned      866 os.WriteUI8Slice
// 2611250005  assigned      867 os.WriteI64Slice
// 2611250005  assigned      868 os.WriteI32Slice
// 2611250005  assigned      869 os.WriteI16Slice
// 2611250005  assigned      870 os.WriteI8Slice
// 2611250005  assigned      871 StartCPUProfile
// 2611250005  assigned      872 StopCPUProfile
// 2611250005  assigned      873 os.OpenReadWrite
// 2611250005  assigned      874 os.Sync
// 2611250005  assigned      875 os.Remove
// 2611270001  assigned      876 os.ArgCount
// 2611270001  assigned      877 os.ArgRead
// 2611270001  assigned      878 os.InputLineRead
// 2611270002  assigned      879 os.OutputFlush
// 2611280001  assigned      880 reflect.CxTypeOfValueGet
// 2611280001  assigned      881 reflect.CxTypeKindGet
// 2611280001  assigned      882 reflect.CxTypeNameGet
// 2611280001  assigned      883 reflect.CxTypeSizeInBytesGet
// 2611280001  assigned      884 reflect.CxTypeAlignmentInBytesGet
// 2611280001  assigned      885 reflect.CxStructFieldCountGet
// 2611280001  assigned      886 reflect.CxStructFieldNameGet
// 2611280001  assigned      887 reflect.CxStructFieldTypeGet
// 2611280001  assigned      888 reflect.CxStructFieldOffsetInBytesGet
// 2611280001  assigned      889 reflect.CxStructFieldOrdinalByNameGet
// 2611280001  assigned      890 reflect.CxStructFieldValueRead
// 2611280001  assigned      891 reflect.CxStructFieldValueWrite
// 2611280001  assigned      892 reflect.CxStructMethodCountGet
// 2611280001  assigned      893 reflect.CxStructMethodNameGet
// 2611280001  assigned      894 reflect.CxStructMethodFunctionGet
// 2611280001  assigned      895 reflect.CxArrayLengthGet
// 2611280001  assigned      896 reflect.CxArrayElementTypeGet
// 2611280001  assigned      897 reflect.CxSliceElementTypeGet
// 2611280001  assigned      898 reflect.CxPointerElementTypeGet
// 2611280001  assigned      899 reflect.CxFunctionNameGet
// 2611280001  assigned      900 reflect.CxFunctionInputCountGet
// 2611280001  assigned      901 reflect.CxFunctionInputTypeGet
// 2611280001  assigned      902 reflect.CxFunctionOutputCountGet
// 2611280001  assigned      903 reflect.CxFunctionOutputTypeGet
// 2611280001  assigned      904 reflect.CxStringPoolTextRead
// 2611280002  assigned      905 serialize.CxSerializeEncodedSizeInBytesGet
// 2611280002  assigned      906 serialize.CxSerializeValueEncode
// 2611280002  assigned      907 serialize.CxSerializeValueDecode
// 2611280003  assigned      908 meta.CxStructDefinitionBegin
// 2611280003  assigned      909 meta.CxStructDefinitionFieldAppend
// 2611280003  assigned      910 meta.CxStructDefinitionMethodAppend
// 2611280003  assigned      911 meta.CxStructDefinitionFinish
// 2611280003  assigned      912 meta.CxArrayTypeCreate
// 2611280003  assigned      913 meta.CxSliceTypeCreate
// 2611280003  assigned      914 meta.CxPointerTypeCreate
// 2611280003  assigned      915 meta.CxFunctionDefinitionBegin
// 2611280003  assigned      916 meta.CxFunctionDefinitionInputAppend
// 2611280003  assigned      917 meta.CxFunctionDefinitionOutputAppend
// 2611280003  assigned      918 meta.CxFunctionDefinitionFinish
// 2611280003  assigned      919 meta.CxPackageDefinitionBegin
// 2611280003  assigned      920 meta.CxPackageDefinitionFinish
// 2611280003  assigned      921 meta.CxPackageDefinitionNameGet
// 2611280003  assigned      922 meta.CxStringPoolTextAppend
// 2611280004  assigned      923 cxir.CxProgramImageCurrentGet
// 2611280004  assigned      924 cxir.CxProgramImageCreate
// 2611280004  assigned      925 cxir.CxProgramImageFunctionCountGet
// 2611280004  assigned      926 cxir.CxProgramImageEntryMainFunctionGet
// 2611280004  assigned      927 cxir.CxProgramImageEntryInitFunctionGet
// 2611280004  assigned      928 cxir.CxProgramImageStackSizeInBytesGet
// 2611280004  assigned      929 cxir.CxProgramImageDataStartGet
// 2611280004  assigned      930 cxir.CxProgramImageDataRead
// 2611280004  assigned      931 cxir.CxProgramImageDataWrite
// 2611280004  assigned      932 cxir.CxProgramImageFileEncode
// 2611280004  assigned      933 cxir.CxProgramImageFileDecode
// 2611280004  assigned      934 cxir.CxProgramImageRun
// 2611280004  assigned      935 cxir.CxProgramFunctionNameGet
// 2611280004  assigned      936 cxir.CxProgramFunctionFrameSizeInBytesGet
// 2611280004  assigned      937 cxir.CxProgramFunctionInputCountGet
// 2611280004  assigned      938 cxir.CxProgramFunctionInputSlotRead
// 2611280004  assigned      939 cxir.CxProgramFunctionOutputCountGet
// 2611280004  assigned      940 cxir.CxProgramFunctionOutputSlotRead
// 2611280004  assigned      941 cxir.CxProgramFunctionLocalCountGet
// 2611280004  assigned      942 cxir.CxProgramFunctionLocalRead
// 2611280004  assigned      943 cxir.CxProgramFunctionAppend
// 2611280004  assigned      944 cxir.CxProgramFunctionInstructionCountGet
// 2611280004  assigned      945 cxir.CxProgramFunctionInstructionRead
// 2611280004  assigned      946 cxir.CxProgramFunctionInstructionWrite
// 2611280004  assigned      947 cxir.CxProgramFunctionInstructionAppend
// 2611280004  assigned      948 cxir.CxOpcodeNameGet
// 2611280004  assigned      949 cxir.CxOpcodeByNameGet
// 2611280004  assigned      950 cxir.CxOpcodeLibraryRequiredGet
// 2611280004  assigned      951 cxir.CxSourceLineAtProgramCounterRead
// 2611280004  assigned      952 cxir.CxSourceFileNameGet
// 2611280004  assigned      953 cxir.CxProgramImageEntryMainFunctionSet
// 2611280004  assigned      954 cxir.CxProgramLocalNameGet
// 2611280004  assigned      955 cxir.CxStringPoolTextAppend
// 2611280004  assigned      956 cxir.CxStringPoolTextRead
// 2611280005  assigned      957 cxir.CxProgramImageRelease
// 2611280005  assigned      958 compiler.CxCompilerSourceFileAppend
// 2611280005  assigned      959 compiler.CxCompilerSourceParse
// 2611280005  assigned      960 compiler.CxCompilerProgramTypeCheck
// 2611280005  assigned      961 compiler.CxCompilerProgramLower
// 2611280005  assigned      962 compiler.CxCompilerProgramCompile
// 2611280005  assigned      963 compiler.CxCompilerErrorCountGet
// 2611280005  assigned      964 compiler.CxCompilerErrorMessageRead
// 2611280005  assigned      965 compiler.CxCompilerErrorSourceLineGet
// 2611280005  assigned      966 compiler.CxAstPackageCountGet
// 2611280005  assigned      967 compiler.CxAstPackageNameGet
// 2611280005  assigned      968 compiler.CxAstPackageFunctionCountGet
// 2611280005  assigned      969 compiler.CxAstPackageFunctionGet
// 2611280005  assigned      970 compiler.CxAstPackageStructCountGet
// 2611280005  assigned      971 compiler.CxAstPackageStructGet
// 2611280005  assigned      972 compiler.CxAstPackageGlobalCountGet
// 2611280005  assigned      973 compiler.CxAstPackageGlobalNameGet
// 2611280005  assigned      974 compiler.CxCompilerAstRelease
// 2611290001  assigned      975 os.DirectoryCreate
// 2611290001  assigned      976 os.DirectoryRemove
// 2611290001  assigned      977 os.DirectoryList
// 2611290002  assigned      978 os.RunOutputSplit
// 2611290002  assigned      979 os.RunStart
// 2611290002  assigned      980 os.RunPoll
// 2611290002  assigned      981 os.RunKill
// 2611290002  assigned      982 os.RunWait
// 2611290002  assigned      983 os.EnvironmentVariableRead
// 2611290003  renamed       978 os.RunOutputSplit osproc.RunOutputSplit
// 2611290003  renamed       979 os.RunStart osproc.RunStart
// 2611290003  renamed       980 os.RunPoll osproc.RunPoll
// 2611290003  renamed       981 os.RunKill osproc.RunKill
// 2611290003  renamed       982 os.RunWait osproc.RunWait
// 2611290003  renamed       983 os.EnvironmentVariableRead osproc.EnvironmentVariableRead
// 2611290004  assigned      984 cipher.Sha256OfBytes
// 2611290004  assigned      985 cipher.HmacSha256OfBytes
// 2611290004  assigned      986 cipher.ChaCha20Poly1305Seal
// 2611290004  assigned      987 cipher.ChaCha20Poly1305Open
// 2611290004  assigned      988 cipher.PubKeyOfSecKey
// 2611290004  assigned      989 cipher.EcdhSharedSecret
// 2611290004  assigned      990 cipher.MlKem768KeyPairGenerate
// 2611290004  assigned      991 cipher.MlKem768EncapsulationKeyOfSeed
// 2611290004  assigned      992 cipher.MlKem768Encapsulate
// 2611290004  assigned      993 cipher.MlKem768EncapsulateDerandomized
// 2611290004  assigned      994 cipher.MlKem768Decapsulate
// 2611300002  assigned     1000 ui16.bitnot
// 2611300002  assigned     1001 ui32.bitnot
// 2611300002  assigned     1002 ui64.bitnot
// 2611300002  assigned       85 bitnot
// 2611300002  assigned      995 i8.bitnot
// 2611300002  assigned      996 i16.bitnot
// 2611300002  assigned      997 i32.bitnot
// 2611300002  assigned      998 i64.bitnot
// 2611300002  assigned      999 ui8.bitnot
// 2611300003  assigned     1003 f64.Bits
// 2611300003  assigned     1004 f64.OfBits
// 2611300003  assigned     1005 f32.Bits
// 2611300003  assigned     1006 f32.OfBits
// 2612010001  assigned     1007 os.TerminalSizeGet
// 2612010001  assigned     1008 os.TerminalClear
// 2612010001  assigned     1009 os.TerminalCursorMove
// 2612010001  assigned     1010 os.TerminalCursorVisibleSet
// 2612010001  assigned     1011 os.TerminalStyleSet
// 2612010001  assigned     1012 os.TerminalRawSet
// 2612010001  assigned     1013 os.TerminalKeyRead
// 2612180001  assigned     1014 f32.exp
// 2612180001  assigned     1015 f32.tan
// 2612180001  assigned     1016 f32.atan
// 2612180001  assigned     1017 f32.atan2
// 2612180001  assigned     1018 f32.tanh
// 2612180001  assigned     1019 f32.floor
// 2612180001  assigned     1020 f64.exp
// 2612180001  assigned     1021 f64.tan
// 2612180001  assigned     1022 f64.atan
// 2612180001  assigned     1023 f64.atan2
// 2612180001  assigned     1024 f64.tanh
// 2612180001  assigned     1025 f64.floor
// 2612180002  assigned     1026 glfw.SetScrollCallback
// 2612180003  assigned     1027 gl.DrawArraysInstanced
// 2612180003  assigned     1028 gl.VertexAttribDivisor
// 2612180004  assigned     1029 gl.DisableVertexAttribArray
// 2612180004  assigned     1030 gl.DisableClientState
// 2612180004  assigned     1031 gl.VertexAttrib4f
// 2612190001  assigned     1032 gl.GetExtension
// 2612190001  assigned     1033 gl.ReadPixels
// 2612190001  assigned     1034 gl.GetBufferSubData
// 2612190001  assigned     1035 gl.TransformFeedbackVaryings
// 2612190001  assigned     1036 gl.BindBufferBase
// 2612190001  assigned     1037 gl.BeginTransformFeedback
// 2612190001  assigned     1038 gl.EndTransformFeedback
// 2612190001  assigned     1039 gl.GenTransformFeedbacks
// 2612190001  assigned     1040 gl.BindTransformFeedback
// 2612190001  assigned     1041 gl.DeleteTransformFeedbacks
// 2612190002  assigned     1042 FunctionValueCall
// 2612230001  assigned     1043 net.WriteWaitSet
// 2612230001  assigned     1044 net.ReadPauseSet
// 2612280001  assigned     1045 cx-host-abi.test_sum-product
// 2612280001  assigned     1046 cx-host-abi.string_create
// 2612280001  assigned     1047 cx-host-abi.string_reference-remove
// 2612280001  assigned     1048 cx-host-abi.buffer_create
// 2612280001  assigned     1049 cx-host-abi.buffer_reference-add
// 2612280001  assigned     1050 cx-host-abi.buffer_reference-remove
// 2612280001  assigned     1051 cx-host-abi.buffer_bytes-write
// 2612280001  assigned     1052 cx-host-abi.buffer_bytes-read
// 2612280002  assigned     1053 cx-host-abi.file_open-read
// 2612280002  assigned     1054 cx-host-abi.file_open-write
// 2612280002  assigned     1055 cx-host-abi.file_open-append
// 2612280002  assigned     1056 cx-host-abi.file_create
// 2612280002  assigned     1057 cx-host-abi.file_close
// 2612280002  assigned     1058 cx-host-abi.file_bytes-read
// 2612280002  assigned     1059 cx-host-abi.file_bytes-write
// 2612280002  assigned     1060 cx-host-abi.file_size-read
// 2612280002  assigned     1061 cx-host-abi.file_remove
// 2612280003  assigned     1062 cx-host-abi.clock-monotonic_nanoseconds-read
// 2612280003  assigned     1063 cx-host-abi.random_i64-generate
// 2612280003  assigned     1064 cx-host-abi.clock-wall_nanoseconds-read
// 2612280004  assigned     1065 cx-host-abi.clock-monotonic_nanoseconds-wait
// 2612280005  assigned     1066 cx-host-abi-llm-context.context_create
// 2612280005  assigned     1067 cx-host-abi-llm-context.context_remove
// 2612280005  assigned     1068 cx-host-abi-llm-asynchronous.decode-queue_context-add
// 2612280005  assigned     1069 cx-host-abi-llm-asynchronous.decode_tokens-read
// 2612280005  assigned     1070 cx-host-abi-llm-asynchronous.decode-queue_context-remove
// 2612290001  renamed      1045 cx-host-abi.test_sum-product cx-host-abi.test_sum-product-calculate
// 2612290001  renamed      1048 cx-host-abi.buffer_create cx-host-abi.byte-buffer_create
// 2612290001  renamed      1049 cx-host-abi.buffer_reference-add cx-host-abi.byte-buffer_reference-add
// 2612290001  renamed      1050 cx-host-abi.buffer_reference-remove cx-host-abi.byte-buffer_reference-remove
// 2612290001  renamed      1051 cx-host-abi.buffer_bytes-write cx-host-abi.byte-buffer_bytes-write
// 2612290001  renamed      1052 cx-host-abi.buffer_bytes-read cx-host-abi.byte-buffer_bytes-read
// 2612290001  renamed      1053 cx-host-abi.file_open-read cx-host-abi.file_read-access-open
// 2612290001  renamed      1054 cx-host-abi.file_open-write cx-host-abi.file_write-access-open
// 2612290001  renamed      1055 cx-host-abi.file_open-append cx-host-abi.file_append-access-open
// 2612290001  renamed      1060 cx-host-abi.file_size-read cx-host-abi.file_byte-count-read
// 2612290001  renamed      1063 cx-host-abi.random_i64-generate cx-host-abi.random-number_i64-generate
// 2612290002  renamed      1045 cx-host-abi.test_sum-product-calculate cx-host-abi.command-struct-test_calculate-i64-sum-and-product
// 2612290002  renamed      1047 cx-host-abi.string_reference-remove cx-host-abi.string_remove-reference
// 2612290002  renamed      1049 cx-host-abi.byte-buffer_reference-add cx-host-abi.byte-buffer_add-reference
// 2612290002  renamed      1050 cx-host-abi.byte-buffer_reference-remove cx-host-abi.byte-buffer_remove-reference
// 2612290002  renamed      1051 cx-host-abi.byte-buffer_bytes-write cx-host-abi.byte-buffer_write-bytes-from-command-struct
// 2612290002  renamed      1052 cx-host-abi.byte-buffer_bytes-read cx-host-abi.byte-buffer_read-bytes-to-command-struct
// 2612290002  renamed      1053 cx-host-abi.file_read-access-open cx-host-abi.os-file_open-with-read-access
// 2612290002  renamed      1054 cx-host-abi.file_write-access-open cx-host-abi.os-file_open-with-write-access
// 2612290002  renamed      1055 cx-host-abi.file_append-access-open cx-host-abi.os-file_open-with-append-access
// 2612290002  renamed      1056 cx-host-abi.file_create cx-host-abi.os-file_create
// 2612290002  renamed      1057 cx-host-abi.file_close cx-host-abi.os-file-descriptor_close
// 2612290002  renamed      1058 cx-host-abi.file_bytes-read cx-host-abi.os-file-descriptor_read-bytes-to-byte-buffer
// 2612290002  renamed      1059 cx-host-abi.file_bytes-write cx-host-abi.os-file-descriptor_write-bytes-from-byte-buffer
// 2612290002  renamed      1060 cx-host-abi.file_byte-count-read cx-host-abi.os-file-descriptor_read-file-byte-count
// 2612290002  renamed      1061 cx-host-abi.file_remove cx-host-abi.os-file_remove
// 2612290002  renamed      1062 cx-host-abi.clock-monotonic_nanoseconds-read cx-host-abi.clock-monotonic_read-nanoseconds
// 2612290002  renamed      1063 cx-host-abi.random-number_i64-generate cx-host-abi.random-number_generate-i64
// 2612290002  renamed      1064 cx-host-abi.clock-wall_nanoseconds-read cx-host-abi.clock-wall_read-nanoseconds
// 2612290002  renamed      1065 cx-host-abi.clock-monotonic_nanoseconds-wait cx-host-abi.clock-monotonic_wait-nanoseconds
// 2612290002  renamed      1066 cx-host-abi-llm-context.context_create cx-host-abi-llm-context.llm-context_create
// 2612290002  renamed      1067 cx-host-abi-llm-context.context_remove cx-host-abi-llm-context.llm-context_remove
// 2612290002  renamed      1068 cx-host-abi-llm-asynchronous.decode-queue_context-add cx-host-abi-llm-asynchronous.llm-decode-queue_add-llm-context
// 2612290002  renamed      1069 cx-host-abi-llm-asynchronous.decode_tokens-read cx-host-abi-llm-asynchronous.llm-decode_read-decoded-tokens
// 2612290002  renamed      1070 cx-host-abi-llm-asynchronous.decode-queue_context-remove cx-host-abi-llm-asynchronous.llm-decode-queue_remove-llm-decode
// 2612290003  renamed      1007 os.TerminalSizeGet os.TerminalWindowSizeReadFof
// 2612290003  renamed      1008 os.TerminalClear os.TerminalScreenClearFon
// 2612290003  renamed      1009 os.TerminalCursorMove os.TerminalCursorMoveFon
// 2612290003  renamed      1010 os.TerminalCursorVisibleSet os.TerminalCursorVisibilitySetFon
// 2612290003  renamed      1011 os.TerminalStyleSet os.TerminalTextStyleSetFon
// 2612290003  renamed      1012 os.TerminalRawSet os.TerminalRawInputModeSetFon
// 2612290003  renamed      1013 os.TerminalKeyRead os.TerminalPressedKeyCodeReadFon
// 2612290003  renamed       190 os.Exit os.CxIrRunExitFon
// 2612290003  renamed       820 os.GetWorkingDirectory os.WorkingDirectoryPathReadFof
// 2612290003  renamed       821 os.LogFile os.FileAccessLogEnabledSetFon
// 2612290003  renamed       822 os.Open os.FileWithReadAccessOpenFon
// 2612290003  renamed       823 os.Create os.FileCreateFon
// 2612290003  renamed       824 os.Close os.FileDescriptorCloseFon
// 2612290003  renamed       825 os.Seek os.FileDescriptorOffsetSetFon
// 2612290003  renamed       826 os.ReadStr os.FileDescriptorStringWithByteCountReadFon
// 2612290003  renamed       827 os.ReadF64 os.FileDescriptorF64ReadFon
// 2612290003  renamed       828 os.ReadF32 os.FileDescriptorF32ReadFon
// 2612290003  renamed       829 os.ReadUI64 os.FileDescriptorUi64ReadFon
// 2612290003  renamed       830 os.ReadUI32 os.FileDescriptorUi32ReadFon
// 2612290003  renamed       831 os.ReadUI16 os.FileDescriptorUi16ReadFon
// 2612290003  renamed       832 os.ReadUI8 os.FileDescriptorUi8ReadFon
// 2612290003  renamed       833 os.ReadI64 os.FileDescriptorI64ReadFon
// 2612290003  renamed       834 os.ReadI32 os.FileDescriptorI32ReadFon
// 2612290003  renamed       835 os.ReadI16 os.FileDescriptorI16ReadFon
// 2612290003  renamed       836 os.ReadI8 os.FileDescriptorI8ReadFon
// 2612290003  renamed       837 os.ReadBOOL os.FileDescriptorBoolReadFon
// 2612290003  renamed       838 os.ReadF64Slice os.FileDescriptorF64SliceReadFon
// 2612290003  renamed       839 os.ReadF32Slice os.FileDescriptorF32SliceReadFon
// 2612290003  renamed       840 os.ReadUI64Slice os.FileDescriptorUi64SliceReadFon
// 2612290003  renamed       841 os.ReadUI32Slice os.FileDescriptorUi32SliceReadFon
// 2612290003  renamed       842 os.ReadUI16Slice os.FileDescriptorUi16SliceReadFon
// 2612290003  renamed       843 os.ReadUI8Slice os.FileDescriptorUi8SliceReadFon
// 2612290003  renamed       844 os.ReadI64Slice os.FileDescriptorI64SliceReadFon
// 2612290003  renamed       845 os.ReadI32Slice os.FileDescriptorI32SliceReadFon
// 2612290003  renamed       846 os.ReadI16Slice os.FileDescriptorI16SliceReadFon
// 2612290003  renamed       847 os.ReadI8Slice os.FileDescriptorI8SliceReadFon
// 2612290003  renamed       848 os.ReadAllText os.FileTextReadFof
// 2612290003  renamed       849 os.WriteStr os.FileDescriptorStringWithByteCountWriteFon
// 2612290003  renamed       850 os.WriteF64 os.FileDescriptorF64WriteFon
// 2612290003  renamed       851 os.WriteF32 os.FileDescriptorF32WriteFon
// 2612290003  renamed       852 os.WriteUI64 os.FileDescriptorUi64WriteFon
// 2612290003  renamed       853 os.WriteUI32 os.FileDescriptorUi32WriteFon
// 2612290003  renamed       854 os.WriteUI16 os.FileDescriptorUi16WriteFon
// 2612290003  renamed       855 os.WriteUI8 os.FileDescriptorUi8WriteFon
// 2612290003  renamed       856 os.WriteI64 os.FileDescriptorI64WriteFon
// 2612290003  renamed       857 os.WriteI32 os.FileDescriptorI32WriteFon
// 2612290003  renamed       858 os.WriteI16 os.FileDescriptorI16WriteFon
// 2612290003  renamed       859 os.WriteI8 os.FileDescriptorI8WriteFon
// 2612290003  renamed       860 os.WriteBOOL os.FileDescriptorBoolWriteFon
// 2612290003  renamed       861 os.WriteF64Slice os.FileDescriptorF64SliceWriteFon
// 2612290003  renamed       862 os.WriteF32Slice os.FileDescriptorF32SliceWriteFon
// 2612290003  renamed       863 os.WriteUI64Slice os.FileDescriptorUi64SliceWriteFon
// 2612290003  renamed       864 os.WriteUI32Slice os.FileDescriptorUi32SliceWriteFon
// 2612290003  renamed       865 os.WriteUI16Slice os.FileDescriptorUi16SliceWriteFon
// 2612290003  renamed       866 os.WriteUI8Slice os.FileDescriptorUi8SliceWriteFon
// 2612290003  renamed       867 os.WriteI64Slice os.FileDescriptorI64SliceWriteFon
// 2612290003  renamed       868 os.WriteI32Slice os.FileDescriptorI32SliceWriteFon
// 2612290003  renamed       869 os.WriteI16Slice os.FileDescriptorI16SliceWriteFon
// 2612290003  renamed       870 os.WriteI8Slice os.FileDescriptorI8SliceWriteFon
// 2612290003  renamed       873 os.OpenReadWrite os.FileWithReadWriteAccessOpenFon
// 2612290003  renamed       874 os.Sync os.FileDescriptorSyncFon
// 2612290003  renamed       875 os.Remove os.FileRemoveFon
// 2612290003  renamed       876 os.ArgCount os.CommandLineArgumentCountReadFof
// 2612290003  renamed       877 os.ArgRead os.CommandLineArgumentBytesReadFon
// 2612290003  renamed       878 os.InputLineRead os.StandardInputLineReadFon
// 2612290003  renamed       879 os.OutputFlush os.StandardOutputBufferFlushFon
// 2612290003  renamed       975 os.DirectoryCreate os.DirectoryTreeCreateFon
// 2612290003  renamed       976 os.DirectoryRemove os.DirectoryTreeRemoveFon
// 2612290003  renamed       977 os.DirectoryList os.DirectoryEntryNamesReadFof
// 2612290004  renamed       880 reflect.CxTypeOfValueGet reflect.CxValueTypeReadFof
// 2612290004  renamed       881 reflect.CxTypeKindGet reflect.CxTypeKindReadFof
// 2612290004  renamed       882 reflect.CxTypeNameGet reflect.CxTypeNameGidReadFof
// 2612290004  renamed       883 reflect.CxTypeSizeInBytesGet reflect.CxTypeSizeInBytesReadFof
// 2612290004  renamed       884 reflect.CxTypeAlignmentInBytesGet reflect.CxTypeAlignmentInBytesReadFof
// 2612290004  renamed       885 reflect.CxStructFieldCountGet reflect.CxStructFieldCountReadFof
// 2612290004  renamed       886 reflect.CxStructFieldNameGet reflect.CxStructFieldNameGidReadFof
// 2612290004  renamed       887 reflect.CxStructFieldTypeGet reflect.CxStructFieldTypeReadFof
// 2612290004  renamed       888 reflect.CxStructFieldOffsetInBytesGet reflect.CxStructFieldOffsetInBytesFromStructStartReadFof
// 2612290004  renamed       889 reflect.CxStructFieldOrdinalByNameGet reflect.CxStructFieldOrdinalByNameFindFof
// 2612290004  renamed       890 reflect.CxStructFieldValueRead reflect.CxStructFieldBytesReadFon
// 2612290004  renamed       891 reflect.CxStructFieldValueWrite reflect.CxStructFieldBytesWriteFon
// 2612290004  renamed       892 reflect.CxStructMethodCountGet reflect.CxStructMethodCountReadFof
// 2612290004  renamed       893 reflect.CxStructMethodNameGet reflect.CxStructMethodNameGidReadFof
// 2612290004  renamed       894 reflect.CxStructMethodFunctionGet reflect.CxStructMethodFunctionReadFof
// 2612290004  renamed       895 reflect.CxArrayLengthGet reflect.CxArrayElementCountReadFof
// 2612290004  renamed       896 reflect.CxArrayElementTypeGet reflect.CxArrayElementTypeReadFof
// 2612290004  renamed       897 reflect.CxSliceElementTypeGet reflect.CxSliceElementTypeReadFof
// 2612290004  renamed       898 reflect.CxPointerElementTypeGet reflect.CxPointerTargetTypeReadFof
// 2612290004  renamed       899 reflect.CxFunctionNameGet reflect.CxFunctionNameGidReadFof
// 2612290004  renamed       900 reflect.CxFunctionInputCountGet reflect.CxFunctionInputCountReadFof
// 2612290004  renamed       901 reflect.CxFunctionInputTypeGet reflect.CxFunctionInputTypeReadFof
// 2612290004  renamed       902 reflect.CxFunctionOutputCountGet reflect.CxFunctionOutputCountReadFof
// 2612290004  renamed       903 reflect.CxFunctionOutputTypeGet reflect.CxFunctionOutputTypeReadFof
// 2612290004  renamed       904 reflect.CxStringPoolTextRead reflect.CxStringPoolTextReadFon
// 2612290004  renamed       905 serialize.CxSerializeEncodedSizeInBytesGet serialize.CxTypeEncodedSizeInBytesComputeFof
// 2612290004  renamed       906 serialize.CxSerializeValueEncode serialize.CxValueToBytesEncodeFon
// 2612290004  renamed       907 serialize.CxSerializeValueDecode serialize.CxValueFromBytesDecodeFon
// 2612290004  renamed       908 meta.CxStructDefinitionBegin meta.CxStructDefinitionStartFon
// 2612290004  renamed       909 meta.CxStructDefinitionFieldAppend meta.CxStructDefinitionFieldAppendFon
// 2612290004  renamed       910 meta.CxStructDefinitionMethodAppend meta.CxStructDefinitionMethodAppendFon
// 2612290004  renamed       911 meta.CxStructDefinitionFinish meta.CxStructDefinitionFinishFon
// 2612290004  renamed       912 meta.CxArrayTypeCreate meta.CxArrayTypeCreateFon
// 2612290004  renamed       913 meta.CxSliceTypeCreate meta.CxSliceTypeCreateFon
// 2612290004  renamed       914 meta.CxPointerTypeCreate meta.CxPointerTypeCreateFon
// 2612290004  renamed       915 meta.CxFunctionDefinitionBegin meta.CxFunctionDefinitionStartFon
// 2612290004  renamed       916 meta.CxFunctionDefinitionInputAppend meta.CxFunctionDefinitionInputAppendFon
// 2612290004  renamed       917 meta.CxFunctionDefinitionOutputAppend meta.CxFunctionDefinitionOutputAppendFon
// 2612290004  renamed       918 meta.CxFunctionDefinitionFinish meta.CxFunctionDefinitionFinishFon
// 2612290004  renamed       919 meta.CxPackageDefinitionBegin meta.CxPackageDefinitionStartFon
// 2612290004  renamed       920 meta.CxPackageDefinitionFinish meta.CxPackageDefinitionFinishFon
// 2612290004  renamed       921 meta.CxPackageDefinitionNameGet meta.CxPackageDefinitionNameGidReadFof
// 2612290004  renamed       922 meta.CxStringPoolTextAppend meta.CxStringPoolTextAppendFon
// 2612290004  renamed       923 cxir.CxProgramImageCurrentGet cxir.CxIrImageRunningReadFof
// 2612290004  renamed       924 cxir.CxProgramImageCreate cxir.CxIrImageCreateFon
// 2612290004  renamed       925 cxir.CxProgramImageFunctionCountGet cxir.CxIrImageFunctionCountReadFof
// 2612290004  renamed       926 cxir.CxProgramImageEntryMainFunctionGet cxir.CxIrImageMainFunctionIndexReadFof
// 2612290004  renamed       927 cxir.CxProgramImageEntryInitFunctionGet cxir.CxIrImageInitializationFunctionIndexReadFof
// 2612290004  renamed       928 cxir.CxProgramImageStackSizeInBytesGet cxir.CxIrImageStackSizeInBytesReadFof
// 2612290004  renamed       929 cxir.CxProgramImageDataStartGet cxir.CxIrImageInitialMemoryStartAddressReadFof
// 2612290004  renamed       930 cxir.CxProgramImageDataRead cxir.CxIrImageInitialMemoryBytesReadFon
// 2612290004  renamed       931 cxir.CxProgramImageDataWrite cxir.CxIrImageInitialMemoryBytesWriteFon
// 2612290004  renamed       932 cxir.CxProgramImageFileEncode cxir.CxIrImageToFileBytesEncodeFon
// 2612290004  renamed       933 cxir.CxProgramImageFileDecode cxir.CxIrImageFromFileBytesDecodeFon
// 2612290004  renamed       934 cxir.CxProgramImageRun cxir.CxIrImageExecuteFon
// 2612290004  renamed       935 cxir.CxProgramFunctionNameGet cxir.CxIrFunctionNameGidReadFof
// 2612290004  renamed       936 cxir.CxProgramFunctionFrameSizeInBytesGet cxir.CxIrFunctionFrameSizeInBytesReadFof
// 2612290004  renamed       937 cxir.CxProgramFunctionInputCountGet cxir.CxIrFunctionInputCountReadFof
// 2612290004  renamed       938 cxir.CxProgramFunctionInputSlotRead cxir.CxIrFunctionInputSlotReadFon
// 2612290004  renamed       939 cxir.CxProgramFunctionOutputCountGet cxir.CxIrFunctionOutputCountReadFof
// 2612290004  renamed       940 cxir.CxProgramFunctionOutputSlotRead cxir.CxIrFunctionOutputSlotReadFon
// 2612290004  renamed       941 cxir.CxProgramFunctionLocalCountGet cxir.CxIrFunctionLocalVariableCountReadFof
// 2612290004  renamed       942 cxir.CxProgramFunctionLocalRead cxir.CxIrFunctionLocalVariableReadFon
// 2612290004  renamed       943 cxir.CxProgramFunctionAppend cxir.CxIrFunctionAppendFon
// 2612290004  renamed       944 cxir.CxProgramFunctionInstructionCountGet cxir.CxIrFunctionInstructionCountReadFof
// 2612290004  renamed       945 cxir.CxProgramFunctionInstructionRead cxir.CxIrFunctionInstructionReadFon
// 2612290004  renamed       946 cxir.CxProgramFunctionInstructionWrite cxir.CxIrFunctionInstructionWriteFon
// 2612290004  renamed       947 cxir.CxProgramFunctionInstructionAppend cxir.CxIrFunctionInstructionAppendFon
// 2612290004  renamed       948 cxir.CxOpcodeNameGet cxir.CxIrOpcodeNameGidReadFof
// 2612290004  renamed       949 cxir.CxOpcodeByNameGet cxir.CxIrOpcodeByNameFindFof
// 2612290004  renamed       950 cxir.CxOpcodeLibraryRequiredGet cxir.CxIrOpcodeLibraryRequiredCheckFof
// 2612290004  renamed       951 cxir.CxSourceLineAtProgramCounterRead cxir.CxIrFunctionSourceLineAtProgramCounterReadFon
// 2612290004  renamed       952 cxir.CxSourceFileNameGet cxir.CxIrImageSourceFileNameGidReadFof
// 2612290004  renamed       953 cxir.CxProgramImageEntryMainFunctionSet cxir.CxIrImageMainFunctionIndexSetFon
// 2612290004  renamed       954 cxir.CxProgramLocalNameGet cxir.CxIrImageLocalVariableNameGidReadFof
// 2612290004  renamed       955 cxir.CxStringPoolTextAppend cxir.CxStringPoolTextAppendFon
// 2612290004  renamed       956 cxir.CxStringPoolTextRead cxir.CxStringPoolTextReadFon
// 2612290004  renamed       957 cxir.CxProgramImageRelease cxir.CxIrImageReleaseFon
// 2612290004  renamed       958 compiler.CxCompilerSourceFileAppend compiler.CxCompilerSourceFileAppendFon
// 2612290004  renamed       959 compiler.CxCompilerSourceParse compiler.CxCompilerSourceFilesParseFon
// 2612290004  renamed       960 compiler.CxCompilerProgramTypeCheck compiler.CxCompilerAstErrorCountReadFof
// 2612290004  renamed       961 compiler.CxCompilerProgramLower compiler.CxCompilerAstToCxIrImageConvertFon
// 2612290004  renamed       962 compiler.CxCompilerProgramCompile compiler.CxCompilerSourceFilesCompileFon
// 2612290004  renamed       963 compiler.CxCompilerErrorCountGet compiler.CxCompilerErrorCountReadFof
// 2612290004  renamed       964 compiler.CxCompilerErrorMessageRead compiler.CxCompilerErrorTextReadFon
// 2612290004  renamed       965 compiler.CxCompilerErrorSourceLineGet compiler.CxCompilerErrorSourceLineNumberReadFof
// 2612290004  renamed       966 compiler.CxAstPackageCountGet compiler.CxAstPackageCountReadFof
// 2612290004  renamed       967 compiler.CxAstPackageNameGet compiler.CxAstPackageNameGidReadFof
// 2612290004  renamed       968 compiler.CxAstPackageFunctionCountGet compiler.CxAstPackageFunctionCountReadFof
// 2612290004  renamed       969 compiler.CxAstPackageFunctionGet compiler.CxAstPackageFunctionReadFon
// 2612290004  renamed       970 compiler.CxAstPackageStructCountGet compiler.CxAstPackageStructCountReadFof
// 2612290004  renamed       971 compiler.CxAstPackageStructGet compiler.CxAstPackageStructTypeReadFon
// 2612290004  renamed       972 compiler.CxAstPackageGlobalCountGet compiler.CxAstPackageGlobalVariableCountReadFof
// 2612290004  renamed       973 compiler.CxAstPackageGlobalNameGet compiler.CxAstPackageGlobalVariableNameGidReadFof
// 2612290004  renamed       974 compiler.CxCompilerAstRelease compiler.CxCompilerAstReleaseFon
// 2612290005  renamed       561 string.Concatenation string.StringsConcatenateFof
// 2612290005  renamed       562 string.ParseDecimalI8 string.DecimalStringToI8ConvertFof
// 2612290005  renamed       563 string.ParseDecimalI16 string.DecimalStringToI16ConvertFof
// 2612290005  renamed       564 string.ParseDecimalI32 string.DecimalStringToI32ConvertFof
// 2612290005  renamed       565 string.ParseDecimalI64 string.DecimalStringToI64ConvertFof
// 2612290005  renamed       566 string.ParseDecimalUI8 string.DecimalStringToUi8ConvertFof
// 2612290005  renamed       567 string.ParseDecimalUI16 string.DecimalStringToUi16ConvertFof
// 2612290005  renamed       568 string.ParseDecimalUI32 string.DecimalStringToUi32ConvertFof
// 2612290005  renamed       569 string.ParseDecimalUI64 string.DecimalStringToUi64ConvertFof
// 2612290005  renamed       570 string.ParseFloatF32 string.NumberStringToF32ConvertFof
// 2612290005  renamed       571 string.ParseFloatF64 string.NumberStringToF64ConvertFof
// 2612290005  renamed       573 string.SubstringByByteRange string.SubstringByByteRangeMakeFof
// 2612290005  renamed       574 string.ByteIndexOfFirstSubstring string.SubstringFirstByteIndexFindFof
// 2612290005  renamed       575 string.ByteIndexOfLastSubstring string.SubstringLastByteIndexFindFof
// 2612290005  renamed       576 string.TrimSurroundingWhitespace string.SurroundingWhitespaceTrimFof
// 2612290005  renamed       586 string.EqualityByByteValue string.BytesEqualToCheckFof
// 2612290005  renamed       587 string.EqualityByHeapPointer string.HeapPointerEqualToCheckFof
// 2612290005  renamed       588 string.OrderingByByteValue string.BytesOrderCompareFof
// 2612290005  renamed       792 string.ByteLength string.ByteCountReadFof
// 2612290005  renamed       793 string.BytesOfString string.StringToBytesConvertFof
// 2612290005  renamed       794 string.StringOfBytes string.BytesToStringConvertFof
// 2612290006  renamed      1043 net.WriteWaitSet net.TcpSocketSendWaitEnabledSetFon
// 2612290006  renamed      1044 net.ReadPauseSet net.TcpSocketReceivePauseEnabledSetFon
// 2612290006  renamed       796 cipher.HashOfBytes cipher.Blake3DigestOfBytesComputeFof
// 2612290006  renamed       797 cipher.HashStateNew cipher.Blake3HashStateCreateFon
// 2612290006  renamed       798 cipher.HashStateWrite cipher.Blake3HashStateBytesAppendFon
// 2612290006  renamed       799 cipher.HashStateSum cipher.Blake3HashStateDigestComputeFof
// 2612290006  renamed       800 cipher.HashStateRelease cipher.Blake3HashStateReleaseFon
// 2612290006  renamed       801 cipher.SignatureVerify cipher.Secp256k1SignatureVerifyFof
// 2612290006  renamed       802 cipher.SignatureRecoverPubKey cipher.Secp256k1PublicKeyFromSignatureRecoverFof
// 2612290006  renamed       803 cipher.SignatureSign cipher.Secp256k1SignatureCreateFon
// 2612290006  renamed       804 cipher.KeyPairGenerate cipher.Secp256k1KeyPairGenerateFon
// 2612290006  renamed       805 net.Update net.SocketEventBatchUpdateFon
// 2612290006  renamed       806 net.ReadyCount net.SocketEventUnreadCountReadFof
// 2612290006  renamed       807 net.ReadyNext net.SocketEventNextReadFon
// 2612290006  renamed       808 net.Clock net.SocketEventBatchTimeInMillisecondsReadFof
// 2612290006  renamed       809 net.Read net.SocketEventBytesReadFon
// 2612290006  renamed       810 net.Write net.SocketSendQueueBytesAppendFon
// 2612290006  renamed       811 net.Close net.SocketCloseFon
// 2612290006  renamed       812 net.TimeoutSet net.SocketTimeoutInMillisecondsSetFon
// 2612290006  renamed       813 net.TCPListen net.TcpSocketListenFon
// 2612290006  renamed       814 net.TCPDial net.TcpSocketConnectFon
// 2612290006  renamed       815 net.UDPListen net.UdpSocketBindFon
// 2612290006  renamed       816 net.UDPDial net.UdpSocketConnectFon
// 2612290006  renamed       817 net.UDPReadFrom net.UdpSocketEventDatagramReadFon
// 2612290006  renamed       818 net.UDPWriteTo net.UdpSocketSendQueueDatagramAppendFon
// 2612290006  renamed       819 net.UDPPeerResolve net.UdpPeerTableAddressAddFon
// 2612290006  renamed       984 cipher.Sha256OfBytes cipher.Sha256DigestOfBytesComputeFof
// 2612290006  renamed       985 cipher.HmacSha256OfBytes cipher.HmacSha256AuthenticationCodeComputeFof
// 2612290006  renamed       986 cipher.ChaCha20Poly1305Seal cipher.ChaCha20Poly1305PlaintextEncryptFof
// 2612290006  renamed       987 cipher.ChaCha20Poly1305Open cipher.ChaCha20Poly1305CiphertextDecryptFof
// 2612290006  renamed       988 cipher.PubKeyOfSecKey cipher.Secp256k1PublicKeyFromSecretKeyDeriveFof
// 2612290006  renamed       989 cipher.EcdhSharedSecret cipher.Secp256k1SharedSecretDeriveFof
// 2612290006  renamed       990 cipher.MlKem768KeyPairGenerate cipher.MlKem768KeyPairGenerateFon
// 2612290006  renamed       991 cipher.MlKem768EncapsulationKeyOfSeed cipher.MlKem768EncapsulationKeyFromSeedDeriveFof
// 2612290006  renamed       992 cipher.MlKem768Encapsulate cipher.MlKem768SharedKeyEncapsulateFon
// 2612290006  renamed       993 cipher.MlKem768EncapsulateDerandomized cipher.MlKem768SharedKeyFromRandomBytesEncapsulateFof
// 2612290006  renamed       994 cipher.MlKem768Decapsulate cipher.MlKem768SharedKeyDecapsulateFof
// 2612290007  renamed       135 time.Sleep time.ClockMonotonicMillisecondsWaitFon
// 2612290007  renamed       136 time.UnixMilli time.UnixTimeInMillisecondsReadFof
// 2612290007  renamed       137 time.UnixNano time.UnixTimeInNanosecondsReadFof
// 2612290007  renamed       203 regexp.Compile regexp.RegularExpressionWithErrorTextCompileFon
// 2612290007  renamed       204 regexp.MustCompile regexp.RegularExpressionWithRunFaultCompileFon
// 2612290007  renamed       205 regexp.Regexp.Find regexp.Regexp.FirstMatchTextFindFof
// 2612290007  renamed       760 gltext.LoadTrueType gltext.FontTrueTypeFileWithFixedPipelineLoadFon
// 2612290007  renamed       761 gltext.LoadTrueTypeCore gltext.FontTrueTypeFileWithCoreProfileLoadFon
// 2612290007  renamed       762 gltext.Printf gltext.FontTextDrawFon
// 2612290007  renamed       763 gltext.Metrics gltext.FontTextSizeInPixelsReadFof
// 2612290007  renamed       764 gltext.Texture gltext.FontTextureNumberReadFof
// 2612290007  renamed       765 gltext.NextGlyph gltext.FontGlyphAtTextByteIndexReadFof
// 2612290007  renamed       766 gltext.GlyphBounds gltext.FontGlyphLargestSizeInPixelsReadFof
// 2612290007  renamed       767 gltext.GlyphMetrics gltext.FontGlyphSizeInPixelsReadFof
// 2612290007  renamed       768 gltext.GlyphInfo gltext.FontGlyphTextureRectangleReadFof
// 2612290007  renamed       978 osproc.RunOutputSplit osproc.CommandWithSeparateOutputsExecuteFon
// 2612290007  renamed       979 osproc.RunStart osproc.CommandStartFon
// 2612290007  renamed       980 osproc.RunPoll osproc.CommandRunningCheckFof
// 2612290007  renamed       981 osproc.RunKill osproc.CommandKillFon
// 2612290007  renamed       982 osproc.RunWait osproc.CommandEndWaitFon
// 2612290007  renamed       983 osproc.EnvironmentVariableRead osproc.EnvironmentVariableReadFof
// 2612290008  assigned     1071 cx-host-abi.os-directory-tree_create
// 2612290008  assigned     1072 cx-host-abi.os-directory_read-entry-names-to-byte-buffer
// 2612290008  assigned     1073 cx-host-abi.os-file-descriptor_sync-written-bytes-to-disk
// 2612290008  assigned     1074 cx-host-abi.os-file_open-with-read-write-access
// 2612290008  assigned     1075 cx-host-abi.os-directory-tree_remove
// 2612290008  assigned     1076 cx-host-abi.os-working-directory_read-path-to-byte-buffer
// 2612290009  assigned     1077 cx-host-abi.os-file-descriptor_write-bytes-from-command-struct
// 2612290009  assigned     1078 cx-host-abi.os-file-descriptor_read-bytes-to-command-struct
// 2612290010  assigned     1079 cx-host-abi.standard-input_read-bytes-to-byte-buffer
// 2612290010  assigned     1080 cx-host-abi.standard-input_read-bytes-to-command-struct
// 2612300001  renamed       1007 os.TerminalWindowSizeReadFof os.TerminalReadWindowSize
// 2612300001  renamed       1008 os.TerminalScreenClearFon os.TerminalClearScreen
// 2612300001  renamed       1009 os.TerminalCursorMoveFon os.TerminalMoveCursor
// 2612300001  renamed       1010 os.TerminalCursorVisibilitySetFon os.TerminalSetCursorVisible
// 2612300001  renamed       1011 os.TerminalTextStyleSetFon os.TerminalSetTextStyle
// 2612300001  renamed       1012 os.TerminalRawInputModeSetFon os.TerminalSetRawInputMode
// 2612300001  renamed       1013 os.TerminalPressedKeyCodeReadFon os.TerminalReadPressedKeyCode
// 2612300001  renamed       1043 net.TcpSocketSendWaitEnabledSetFon net.TcpSocketSetWaitForSlowReceiver
// 2612300001  renamed       1044 net.TcpSocketReceivePauseEnabledSetFon net.TcpSocketSetReceivePaused
// 2612300001  renamed       135 time.ClockMonotonicMillisecondsWaitFon time.ClockMonotonicWaitMilliseconds
// 2612300001  renamed       136 time.UnixTimeInMillisecondsReadFof time.ClockWallReadMillisecondsSince1970
// 2612300001  renamed       137 time.UnixTimeInNanosecondsReadFof time.ClockWallReadNanosecondsSince1970
// 2612300001  renamed       190 os.CxIrRunExitFon os.ProgramExitWithCode
// 2612300001  renamed       203 regexp.RegularExpressionWithErrorTextCompileFon regexp.RegularExpressionCompileOrReturnErrorText
// 2612300001  renamed       204 regexp.RegularExpressionWithRunFaultCompileFon regexp.RegularExpressionCompileOrExitProgram
// 2612300001  renamed       205 regexp.Regexp.FirstMatchTextFindFof regexp.Regexp.FindFirstMatchText
// 2612300001  renamed       561 string.StringsConcatenateFof string.Concatenate
// 2612300001  renamed       562 string.DecimalStringToI8ConvertFof string.ParseDecimalI8
// 2612300001  renamed       563 string.DecimalStringToI16ConvertFof string.ParseDecimalI16
// 2612300001  renamed       564 string.DecimalStringToI32ConvertFof string.ParseDecimalI32
// 2612300001  renamed       565 string.DecimalStringToI64ConvertFof string.ParseDecimalI64
// 2612300001  renamed       566 string.DecimalStringToUi8ConvertFof string.ParseDecimalUi8
// 2612300001  renamed       567 string.DecimalStringToUi16ConvertFof string.ParseDecimalUi16
// 2612300001  renamed       568 string.DecimalStringToUi32ConvertFof string.ParseDecimalUi32
// 2612300001  renamed       569 string.DecimalStringToUi64ConvertFof string.ParseDecimalUi64
// 2612300001  renamed       570 string.NumberStringToF32ConvertFof string.ParseFloatF32
// 2612300001  renamed       571 string.NumberStringToF64ConvertFof string.ParseFloatF64
// 2612300001  renamed       573 string.SubstringByByteRangeMakeFof string.CopySubstringByByteRange
// 2612300001  renamed       574 string.SubstringFirstByteIndexFindFof string.FindFirstSubstringByteIndex
// 2612300001  renamed       575 string.SubstringLastByteIndexFindFof string.FindLastSubstringByteIndex
// 2612300001  renamed       576 string.SurroundingWhitespaceTrimFof string.TrimSurroundingWhitespace
// 2612300001  renamed       586 string.BytesEqualToCheckFof string.CheckBytesEqual
// 2612300001  renamed       587 string.HeapPointerEqualToCheckFof string.CheckHeapPointersEqual
// 2612300001  renamed       588 string.BytesOrderCompareFof string.CompareBytesOrder
// 2612300001  renamed       760 gltext.FontTrueTypeFileWithFixedPipelineLoadFon gltext.FontLoadTrueTypeFileForFixedPipeline
// 2612300001  renamed       761 gltext.FontTrueTypeFileWithCoreProfileLoadFon gltext.FontLoadTrueTypeFileForCoreProfile
// 2612300001  renamed       762 gltext.FontTextDrawFon gltext.FontDrawText
// 2612300001  renamed       763 gltext.FontTextSizeInPixelsReadFof gltext.FontComputeTextSizeInPixels
// 2612300001  renamed       764 gltext.FontTextureNumberReadFof gltext.FontReadTextureNumber
// 2612300001  renamed       765 gltext.FontGlyphAtTextByteIndexReadFof gltext.FontReadGlyphAtTextByteIndex
// 2612300001  renamed       766 gltext.FontGlyphLargestSizeInPixelsReadFof gltext.FontReadLargestGlyphSizeInPixels
// 2612300001  renamed       767 gltext.FontGlyphSizeInPixelsReadFof gltext.FontReadGlyphSizeInPixels
// 2612300001  renamed       768 gltext.FontGlyphTextureRectangleReadFof gltext.FontReadGlyphTextureRectangle
// 2612300001  renamed       792 string.ByteCountReadFof string.ReadByteCount
// 2612300001  renamed       793 string.StringToBytesConvertFof string.ConvertStringToBytes
// 2612300001  renamed       794 string.BytesToStringConvertFof string.ConvertBytesToString
// 2612300001  renamed       796 cipher.Blake3DigestOfBytesComputeFof cipher.Blake3ComputeDigestOfBytes
// 2612300001  renamed       797 cipher.Blake3HashStateCreateFon cipher.Blake3HashStateCreate
// 2612300001  renamed       798 cipher.Blake3HashStateBytesAppendFon cipher.Blake3HashStateAppendBytes
// 2612300001  renamed       799 cipher.Blake3HashStateDigestComputeFof cipher.Blake3HashStateComputeDigest
// 2612300001  renamed       800 cipher.Blake3HashStateReleaseFon cipher.Blake3HashStateRelease
// 2612300001  renamed       801 cipher.Secp256k1SignatureVerifyFof cipher.Secp256k1SignatureVerify
// 2612300001  renamed       802 cipher.Secp256k1PublicKeyFromSignatureRecoverFof cipher.Secp256k1PublicKeyRecoverFromSignature
// 2612300001  renamed       803 cipher.Secp256k1SignatureCreateFon cipher.Secp256k1SignatureCreate
// 2612300001  renamed       804 cipher.Secp256k1KeyPairGenerateFon cipher.Secp256k1KeyPairGenerate
// 2612300001  renamed       805 net.SocketEventBatchUpdateFon net.SocketsSendQueuedBytesAndCollectEvents
// 2612300001  renamed       806 net.SocketEventUnreadCountReadFof net.SocketEventBatchCountUnreadEvents
// 2612300001  renamed       807 net.SocketEventNextReadFon net.SocketEventBatchReadNextEvent
// 2612300001  renamed       808 net.SocketEventBatchTimeInMillisecondsReadFof net.SocketEventBatchReadTimeInMilliseconds
// 2612300001  renamed       809 net.SocketEventBytesReadFon net.SocketEventReadBytes
// 2612300001  renamed       810 net.SocketSendQueueBytesAppendFon net.SocketSendQueueAppendBytes
// 2612300001  renamed       811 net.SocketCloseFon net.SocketClose
// 2612300001  renamed       812 net.SocketTimeoutInMillisecondsSetFon net.SocketSetTimeoutInMilliseconds
// 2612300001  renamed       813 net.TcpSocketListenFon net.TcpSocketListen
// 2612300001  renamed       814 net.TcpSocketConnectFon net.TcpSocketConnect
// 2612300001  renamed       815 net.UdpSocketBindFon net.UdpSocketBind
// 2612300001  renamed       816 net.UdpSocketConnectFon net.UdpSocketConnect
// 2612300001  renamed       817 net.UdpSocketEventDatagramReadFon net.UdpSocketEventReadDatagram
// 2612300001  renamed       818 net.UdpSocketSendQueueDatagramAppendFon net.UdpSocketSendQueueAppendDatagram
// 2612300001  renamed       819 net.UdpPeerTableAddressAddFon net.UdpPeerTableAddAddress
// 2612300001  renamed       820 os.WorkingDirectoryPathReadFof os.WorkingDirectoryReadPath
// 2612300001  renamed       821 os.FileAccessLogEnabledSetFon os.FileAccessLogSetEnabled
// 2612300001  renamed       822 os.FileWithReadAccessOpenFon os.FileOpenWithReadAccess
// 2612300001  renamed       823 os.FileCreateFon os.FileCreate
// 2612300001  renamed       824 os.FileDescriptorCloseFon os.FileDescriptorClose
// 2612300001  renamed       825 os.FileDescriptorOffsetSetFon os.FileDescriptorSetOffset
// 2612300001  renamed       826 os.FileDescriptorStringWithByteCountReadFon os.FileDescriptorReadByteCountAndString
// 2612300001  renamed       827 os.FileDescriptorF64ReadFon os.FileDescriptorReadF64
// 2612300001  renamed       828 os.FileDescriptorF32ReadFon os.FileDescriptorReadF32
// 2612300001  renamed       829 os.FileDescriptorUi64ReadFon os.FileDescriptorReadUi64
// 2612300001  renamed       830 os.FileDescriptorUi32ReadFon os.FileDescriptorReadUi32
// 2612300001  renamed       831 os.FileDescriptorUi16ReadFon os.FileDescriptorReadUi16
// 2612300001  renamed       832 os.FileDescriptorUi8ReadFon os.FileDescriptorReadUi8
// 2612300001  renamed       833 os.FileDescriptorI64ReadFon os.FileDescriptorReadI64
// 2612300001  renamed       834 os.FileDescriptorI32ReadFon os.FileDescriptorReadI32
// 2612300001  renamed       835 os.FileDescriptorI16ReadFon os.FileDescriptorReadI16
// 2612300001  renamed       836 os.FileDescriptorI8ReadFon os.FileDescriptorReadI8
// 2612300001  renamed       837 os.FileDescriptorBoolReadFon os.FileDescriptorReadBool
// 2612300001  renamed       838 os.FileDescriptorF64SliceReadFon os.FileDescriptorReadF64Slice
// 2612300001  renamed       839 os.FileDescriptorF32SliceReadFon os.FileDescriptorReadF32Slice
// 2612300001  renamed       840 os.FileDescriptorUi64SliceReadFon os.FileDescriptorReadUi64Slice
// 2612300001  renamed       841 os.FileDescriptorUi32SliceReadFon os.FileDescriptorReadUi32Slice
// 2612300001  renamed       842 os.FileDescriptorUi16SliceReadFon os.FileDescriptorReadUi16Slice
// 2612300001  renamed       843 os.FileDescriptorUi8SliceReadFon os.FileDescriptorReadUi8Slice
// 2612300001  renamed       844 os.FileDescriptorI64SliceReadFon os.FileDescriptorReadI64Slice
// 2612300001  renamed       845 os.FileDescriptorI32SliceReadFon os.FileDescriptorReadI32Slice
// 2612300001  renamed       846 os.FileDescriptorI16SliceReadFon os.FileDescriptorReadI16Slice
// 2612300001  renamed       847 os.FileDescriptorI8SliceReadFon os.FileDescriptorReadI8Slice
// 2612300001  renamed       848 os.FileTextReadFof os.FileReadAllText
// 2612300001  renamed       849 os.FileDescriptorStringWithByteCountWriteFon os.FileDescriptorWriteByteCountAndString
// 2612300001  renamed       850 os.FileDescriptorF64WriteFon os.FileDescriptorWriteF64
// 2612300001  renamed       851 os.FileDescriptorF32WriteFon os.FileDescriptorWriteF32
// 2612300001  renamed       852 os.FileDescriptorUi64WriteFon os.FileDescriptorWriteUi64
// 2612300001  renamed       853 os.FileDescriptorUi32WriteFon os.FileDescriptorWriteUi32
// 2612300001  renamed       854 os.FileDescriptorUi16WriteFon os.FileDescriptorWriteUi16
// 2612300001  renamed       855 os.FileDescriptorUi8WriteFon os.FileDescriptorWriteUi8
// 2612300001  renamed       856 os.FileDescriptorI64WriteFon os.FileDescriptorWriteI64
// 2612300001  renamed       857 os.FileDescriptorI32WriteFon os.FileDescriptorWriteI32
// 2612300001  renamed       858 os.FileDescriptorI16WriteFon os.FileDescriptorWriteI16
// 2612300001  renamed       859 os.FileDescriptorI8WriteFon os.FileDescriptorWriteI8
// 2612300001  renamed       860 os.FileDescriptorBoolWriteFon os.FileDescriptorWriteBool
// 2612300001  renamed       861 os.FileDescriptorF64SliceWriteFon os.FileDescriptorWriteF64Slice
// 2612300001  renamed       862 os.FileDescriptorF32SliceWriteFon os.FileDescriptorWriteF32Slice
// 2612300001  renamed       863 os.FileDescriptorUi64SliceWriteFon os.FileDescriptorWriteUi64Slice
// 2612300001  renamed       864 os.FileDescriptorUi32SliceWriteFon os.FileDescriptorWriteUi32Slice
// 2612300001  renamed       865 os.FileDescriptorUi16SliceWriteFon os.FileDescriptorWriteUi16Slice
// 2612300001  renamed       866 os.FileDescriptorUi8SliceWriteFon os.FileDescriptorWriteUi8Slice
// 2612300001  renamed       867 os.FileDescriptorI64SliceWriteFon os.FileDescriptorWriteI64Slice
// 2612300001  renamed       868 os.FileDescriptorI32SliceWriteFon os.FileDescriptorWriteI32Slice
// 2612300001  renamed       869 os.FileDescriptorI16SliceWriteFon os.FileDescriptorWriteI16Slice
// 2612300001  renamed       870 os.FileDescriptorI8SliceWriteFon os.FileDescriptorWriteI8Slice
// 2612300001  renamed       873 os.FileWithReadWriteAccessOpenFon os.FileOpenWithReadWriteAccess
// 2612300001  renamed       874 os.FileDescriptorSyncFon os.FileDescriptorSyncWrittenBytesToDisk
// 2612300001  renamed       875 os.FileRemoveFon os.FileRemove
// 2612300001  renamed       876 os.CommandLineArgumentCountReadFof os.CommandLineReadArgumentCount
// 2612300001  renamed       877 os.CommandLineArgumentBytesReadFon os.CommandLineReadArgumentBytes
// 2612300001  renamed       878 os.StandardInputLineReadFon os.StandardInputReadLine
// 2612300001  renamed       879 os.StandardOutputBufferFlushFon os.StandardOutputFlushBuffer
// 2612300001  renamed       880 reflect.CxValueTypeReadFof reflect.CxValueReadType
// 2612300001  renamed       881 reflect.CxTypeKindReadFof reflect.CxTypeReadKind
// 2612300001  renamed       882 reflect.CxTypeNameGidReadFof reflect.CxTypeReadNameGid
// 2612300001  renamed       883 reflect.CxTypeSizeInBytesReadFof reflect.CxTypeReadSizeInBytes
// 2612300001  renamed       884 reflect.CxTypeAlignmentInBytesReadFof reflect.CxTypeReadAlignmentInBytes
// 2612300001  renamed       885 reflect.CxStructFieldCountReadFof reflect.CxStructReadFieldCount
// 2612300001  renamed       886 reflect.CxStructFieldNameGidReadFof reflect.CxStructReadFieldNameGid
// 2612300001  renamed       887 reflect.CxStructFieldTypeReadFof reflect.CxStructReadFieldType
// 2612300001  renamed       888 reflect.CxStructFieldOffsetInBytesFromStructStartReadFof reflect.CxStructReadFieldOffsetInBytes
// 2612300001  renamed       889 reflect.CxStructFieldOrdinalByNameFindFof reflect.CxStructFindFieldOrdinalByNameGid
// 2612300001  renamed       890 reflect.CxStructFieldBytesReadFon reflect.CxStructReadFieldBytes
// 2612300001  renamed       891 reflect.CxStructFieldBytesWriteFon reflect.CxStructWriteFieldBytes
// 2612300001  renamed       892 reflect.CxStructMethodCountReadFof reflect.CxStructReadMethodCount
// 2612300001  renamed       893 reflect.CxStructMethodNameGidReadFof reflect.CxStructReadMethodNameGid
// 2612300001  renamed       894 reflect.CxStructMethodFunctionReadFof reflect.CxStructReadMethodFunction
// 2612300001  renamed       895 reflect.CxArrayElementCountReadFof reflect.CxArrayReadElementCount
// 2612300001  renamed       896 reflect.CxArrayElementTypeReadFof reflect.CxArrayReadElementType
// 2612300001  renamed       897 reflect.CxSliceElementTypeReadFof reflect.CxSliceReadElementType
// 2612300001  renamed       898 reflect.CxPointerTargetTypeReadFof reflect.CxPointerReadTargetType
// 2612300001  renamed       899 reflect.CxFunctionNameGidReadFof reflect.CxFunctionReadNameGid
// 2612300001  renamed       900 reflect.CxFunctionInputCountReadFof reflect.CxFunctionReadInputCount
// 2612300001  renamed       901 reflect.CxFunctionInputTypeReadFof reflect.CxFunctionReadInputType
// 2612300001  renamed       902 reflect.CxFunctionOutputCountReadFof reflect.CxFunctionReadOutputCount
// 2612300001  renamed       903 reflect.CxFunctionOutputTypeReadFof reflect.CxFunctionReadOutputType
// 2612300001  renamed       904 reflect.CxStringPoolTextReadFon reflect.CxStringPoolReadText
// 2612300001  renamed       905 serialize.CxTypeEncodedSizeInBytesComputeFof serialize.CxTypeComputeEncodedSizeInBytes
// 2612300001  renamed       906 serialize.CxValueToBytesEncodeFon serialize.CxValueEncodeToBytes
// 2612300001  renamed       907 serialize.CxValueFromBytesDecodeFon serialize.CxValueDecodeFromBytes
// 2612300001  renamed       908 meta.CxStructDefinitionStartFon meta.CxStructDefinitionStart
// 2612300001  renamed       909 meta.CxStructDefinitionFieldAppendFon meta.CxStructDefinitionAppendField
// 2612300001  renamed       910 meta.CxStructDefinitionMethodAppendFon meta.CxStructDefinitionAppendMethod
// 2612300001  renamed       911 meta.CxStructDefinitionFinishFon meta.CxStructDefinitionFinish
// 2612300001  renamed       912 meta.CxArrayTypeCreateFon meta.CxArrayTypeCreate
// 2612300001  renamed       913 meta.CxSliceTypeCreateFon meta.CxSliceTypeCreate
// 2612300001  renamed       914 meta.CxPointerTypeCreateFon meta.CxPointerTypeCreate
// 2612300001  renamed       915 meta.CxFunctionDefinitionStartFon meta.CxFunctionDefinitionStart
// 2612300001  renamed       916 meta.CxFunctionDefinitionInputAppendFon meta.CxFunctionDefinitionAppendInput
// 2612300001  renamed       917 meta.CxFunctionDefinitionOutputAppendFon meta.CxFunctionDefinitionAppendOutput
// 2612300001  renamed       918 meta.CxFunctionDefinitionFinishFon meta.CxFunctionDefinitionFinish
// 2612300001  renamed       919 meta.CxPackageDefinitionStartFon meta.CxPackageDefinitionStart
// 2612300001  renamed       920 meta.CxPackageDefinitionFinishFon meta.CxPackageDefinitionFinish
// 2612300001  renamed       921 meta.CxPackageDefinitionNameGidReadFof meta.CxPackageDefinitionReadNameGid
// 2612300001  renamed       922 meta.CxStringPoolTextAppendFon meta.CxStringPoolAppendText
// 2612300001  renamed       923 cxir.CxIrImageRunningReadFof cxir.CxIrRunReadImageGid
// 2612300001  renamed       924 cxir.CxIrImageCreateFon cxir.CxIrImageCreate
// 2612300001  renamed       925 cxir.CxIrImageFunctionCountReadFof cxir.CxIrImageReadFunctionCount
// 2612300001  renamed       926 cxir.CxIrImageMainFunctionIndexReadFof cxir.CxIrImageReadMainFunctionIndex
// 2612300001  renamed       927 cxir.CxIrImageInitializationFunctionIndexReadFof cxir.CxIrImageReadInitializationFunctionIndex
// 2612300001  renamed       928 cxir.CxIrImageStackSizeInBytesReadFof cxir.CxIrImageReadStackSizeInBytes
// 2612300001  renamed       929 cxir.CxIrImageInitialMemoryStartAddressReadFof cxir.CxIrImageReadInitialMemoryStartAddress
// 2612300001  renamed       930 cxir.CxIrImageInitialMemoryBytesReadFon cxir.CxIrImageReadInitialMemoryBytes
// 2612300001  renamed       931 cxir.CxIrImageInitialMemoryBytesWriteFon cxir.CxIrImageWriteInitialMemoryBytes
// 2612300001  renamed       932 cxir.CxIrImageToFileBytesEncodeFon cxir.CxIrImageEncodeToFileBytes
// 2612300001  renamed       933 cxir.CxIrImageFromFileBytesDecodeFon cxir.CxIrImageDecodeFromFileBytes
// 2612300001  renamed       934 cxir.CxIrImageExecuteFon cxir.CxIrImageExecute
// 2612300001  renamed       935 cxir.CxIrFunctionNameGidReadFof cxir.CxIrFunctionReadNameGid
// 2612300001  renamed       936 cxir.CxIrFunctionFrameSizeInBytesReadFof cxir.CxIrFunctionReadFrameSizeInBytes
// 2612300001  renamed       937 cxir.CxIrFunctionInputCountReadFof cxir.CxIrFunctionReadInputCount
// 2612300001  renamed       938 cxir.CxIrFunctionInputSlotReadFon cxir.CxIrFunctionReadInputSlot
// 2612300001  renamed       939 cxir.CxIrFunctionOutputCountReadFof cxir.CxIrFunctionReadOutputCount
// 2612300001  renamed       940 cxir.CxIrFunctionOutputSlotReadFon cxir.CxIrFunctionReadOutputSlot
// 2612300001  renamed       941 cxir.CxIrFunctionLocalVariableCountReadFof cxir.CxIrFunctionReadLocalVariableCount
// 2612300001  renamed       942 cxir.CxIrFunctionLocalVariableReadFon cxir.CxIrFunctionReadLocalVariable
// 2612300001  renamed       943 cxir.CxIrFunctionAppendFon cxir.CxIrImageAppendFunction
// 2612300001  renamed       944 cxir.CxIrFunctionInstructionCountReadFof cxir.CxIrFunctionReadInstructionCount
// 2612300001  renamed       945 cxir.CxIrFunctionInstructionReadFon cxir.CxIrFunctionReadInstruction
// 2612300001  renamed       946 cxir.CxIrFunctionInstructionWriteFon cxir.CxIrFunctionWriteInstruction
// 2612300001  renamed       947 cxir.CxIrFunctionInstructionAppendFon cxir.CxIrFunctionAppendInstruction
// 2612300001  renamed       948 cxir.CxIrOpcodeNameGidReadFof cxir.CxIrOpcodeReadNameGid
// 2612300001  renamed       949 cxir.CxIrOpcodeByNameFindFof cxir.CxIrOpcodeFindByNameGid
// 2612300001  renamed       950 cxir.CxIrOpcodeLibraryRequiredCheckFof cxir.CxIrOpcodeCheckNeedsLibraryEnabled
// 2612300001  renamed       951 cxir.CxIrFunctionSourceLineAtProgramCounterReadFon cxir.CxIrFunctionReadSourceLineAtProgramCounter
// 2612300001  renamed       952 cxir.CxIrImageSourceFileNameGidReadFof cxir.CxIrImageReadSourceFileNameGid
// 2612300001  renamed       953 cxir.CxIrImageMainFunctionIndexSetFon cxir.CxIrImageSetMainFunctionIndex
// 2612300001  renamed       954 cxir.CxIrImageLocalVariableNameGidReadFof cxir.CxIrImageReadLocalVariableNameGid
// 2612300001  renamed       955 cxir.CxStringPoolTextAppendFon cxir.CxStringPoolAppendText
// 2612300001  renamed       956 cxir.CxStringPoolTextReadFon cxir.CxStringPoolReadText
// 2612300001  renamed       957 cxir.CxIrImageReleaseFon cxir.CxIrImageRelease
// 2612300001  renamed       958 compiler.CxCompilerSourceFileAppendFon compiler.CxCompilerAppendSourceFile
// 2612300001  renamed       959 compiler.CxCompilerSourceFilesParseFon compiler.CxCompilerParseSourceFiles
// 2612300001  renamed       960 compiler.CxCompilerAstErrorCountReadFof compiler.CxAstReadErrorCount
// 2612300001  renamed       961 compiler.CxCompilerAstToCxIrImageConvertFon compiler.CxAstConvertToCxIrImage
// 2612300001  renamed       962 compiler.CxCompilerSourceFilesCompileFon compiler.CxCompilerCompileSourceFiles
// 2612300001  renamed       963 compiler.CxCompilerErrorCountReadFof compiler.CxCompilerReadErrorCount
// 2612300001  renamed       964 compiler.CxCompilerErrorTextReadFon compiler.CxCompilerReadErrorText
// 2612300001  renamed       965 compiler.CxCompilerErrorSourceLineNumberReadFof compiler.CxCompilerReadErrorSourceLineNumber
// 2612300001  renamed       966 compiler.CxAstPackageCountReadFof compiler.CxAstReadPackageCount
// 2612300001  renamed       967 compiler.CxAstPackageNameGidReadFof compiler.CxAstPackageReadNameGid
// 2612300001  renamed       968 compiler.CxAstPackageFunctionCountReadFof compiler.CxAstPackageReadFunctionCount
// 2612300001  renamed       969 compiler.CxAstPackageFunctionReadFon compiler.CxAstPackageReadFunction
// 2612300001  renamed       970 compiler.CxAstPackageStructCountReadFof compiler.CxAstPackageReadStructCount
// 2612300001  renamed       971 compiler.CxAstPackageStructTypeReadFon compiler.CxAstPackageReadStructType
// 2612300001  renamed       972 compiler.CxAstPackageGlobalVariableCountReadFof compiler.CxAstPackageReadGlobalVariableCount
// 2612300001  renamed       973 compiler.CxAstPackageGlobalVariableNameGidReadFof compiler.CxAstPackageReadGlobalVariableNameGid
// 2612300001  renamed       974 compiler.CxCompilerAstReleaseFon compiler.CxAstRelease
// 2612300001  renamed       975 os.DirectoryTreeCreateFon os.DirectoryCreateWithParents
// 2612300001  renamed       976 os.DirectoryTreeRemoveFon os.DirectoryRemoveWithContents
// 2612300001  renamed       977 os.DirectoryEntryNamesReadFof os.DirectoryReadEntryNames
// 2612300001  renamed       978 osproc.CommandWithSeparateOutputsExecuteFon osproc.CommandExecuteWithSeparateOutputs
// 2612300001  renamed       979 osproc.CommandStartFon osproc.CommandStart
// 2612300001  renamed       980 osproc.CommandRunningCheckFof osproc.CommandCheckRunning
// 2612300001  renamed       981 osproc.CommandKillFon osproc.CommandKill
// 2612300001  renamed       982 osproc.CommandEndWaitFon osproc.CommandWaitUntilFinished
// 2612300001  renamed       983 osproc.EnvironmentVariableReadFof osproc.EnvironmentVariableRead
// 2612300001  renamed       984 cipher.Sha256DigestOfBytesComputeFof cipher.Sha256ComputeDigestOfBytes
// 2612300001  renamed       985 cipher.HmacSha256AuthenticationCodeComputeFof cipher.HmacSha256ComputeAuthenticationCode
// 2612300001  renamed       986 cipher.ChaCha20Poly1305PlaintextEncryptFof cipher.ChaCha20Poly1305EncryptPlaintext
// 2612300001  renamed       987 cipher.ChaCha20Poly1305CiphertextDecryptFof cipher.ChaCha20Poly1305DecryptCiphertext
// 2612300001  renamed       988 cipher.Secp256k1PublicKeyFromSecretKeyDeriveFof cipher.Secp256k1PublicKeyDeriveFromSecretKey
// 2612300001  renamed       989 cipher.Secp256k1SharedSecretDeriveFof cipher.Secp256k1SharedSecretDerive
// 2612300001  renamed       990 cipher.MlKem768KeyPairGenerateFon cipher.MlKem768KeyPairGenerate
// 2612300001  renamed       991 cipher.MlKem768EncapsulationKeyFromSeedDeriveFof cipher.MlKem768EncapsulationKeyDeriveFromSeed
// 2612300001  renamed       992 cipher.MlKem768SharedKeyEncapsulateFon cipher.MlKem768SharedKeyEncapsulate
// 2612300001  renamed       993 cipher.MlKem768SharedKeyFromRandomBytesEncapsulateFof cipher.MlKem768SharedKeyEncapsulateWithGivenRandomBytes
// 2612300001  renamed       994 cipher.MlKem768SharedKeyDecapsulateFof cipher.MlKem768SharedKeyDecapsulate
// 2711200001  reassignable  559 str.eq
// 2711200001  reassignable  560 str.uneq
// 2711200001  reassignable  582 str.lt
// 2711200001  reassignable  583 str.lteq
// 2711200001  reassignable  584 str.gt
// 2711200001  reassignable  585 str.gteq
// 2711230001  reassignable  138 os.GetWorkingDirectory
// 2711230001  reassignable  139 os.LogFile
// 2711230001  reassignable  140 os.Open
// 2711230001  reassignable  141 os.Create
// 2711230001  reassignable  142 os.Close
// 2711230001  reassignable  143 os.Seek
// 2711230001  reassignable  144 os.ReadStr
// 2711230001  reassignable  145 os.ReadF64
// 2711230001  reassignable  146 os.ReadF32
// 2711230001  reassignable  147 os.ReadUI64
// 2711230001  reassignable  148 os.ReadUI32
// 2711230001  reassignable  149 os.ReadUI16
// 2711230001  reassignable  150 os.ReadUI8
// 2711230001  reassignable  151 os.ReadI64
// 2711230001  reassignable  152 os.ReadI32
// 2711230001  reassignable  153 os.ReadI16
// 2711230001  reassignable  154 os.ReadI8
// 2711230001  reassignable  155 os.ReadBOOL
// 2711230001  reassignable  156 os.ReadF64Slice
// 2711230001  reassignable  157 os.ReadF32Slice
// 2711230001  reassignable  158 os.ReadUI64Slice
// 2711230001  reassignable  159 os.ReadUI32Slice
// 2711230001  reassignable  160 os.ReadUI16Slice
// 2711230001  reassignable  161 os.ReadUI8Slice
// 2711230001  reassignable  162 os.ReadI64Slice
// 2711230001  reassignable  163 os.ReadI32Slice
// 2711230001  reassignable  164 os.ReadI16Slice
// 2711230001  reassignable  165 os.ReadI8Slice
// 2711230001  reassignable  166 os.ReadAllText
// 2711230001  reassignable  167 os.WriteStr
// 2711230001  reassignable  168 os.WriteF64
// 2711230001  reassignable  169 os.WriteF32
// 2711230001  reassignable  170 os.WriteUI64
// 2711230001  reassignable  171 os.WriteUI32
// 2711230001  reassignable  172 os.WriteUI16
// 2711230001  reassignable  173 os.WriteUI8
// 2711230001  reassignable  174 os.WriteI64
// 2711230001  reassignable  175 os.WriteI32
// 2711230001  reassignable  176 os.WriteI16
// 2711230001  reassignable  177 os.WriteI8
// 2711230001  reassignable  178 os.WriteBOOL
// 2711230001  reassignable  179 os.WriteF64Slice
// 2711230001  reassignable  180 os.WriteF32Slice
// 2711230001  reassignable  181 os.WriteUI64Slice
// 2711230001  reassignable  182 os.WriteUI32Slice
// 2711230001  reassignable  183 os.WriteUI16Slice
// 2711230001  reassignable  184 os.WriteUI8Slice
// 2711230001  reassignable  185 os.WriteI64Slice
// 2711230001  reassignable  186 os.WriteI32Slice
// 2711230001  reassignable  187 os.WriteI16Slice
// 2711230001  reassignable  188 os.WriteI8Slice
// 2711230001  reassignable  189 os.Run
// 2711230001  reassignable  191 json.Open
// 2711230001  reassignable  192 json.Close
// 2711230001  reassignable  193 json.More
// 2711230001  reassignable  194 json.Next
// 2711230001  reassignable  195 json.Type
// 2711230001  reassignable  196 json.Delim
// 2711230001  reassignable  197 json.Bool
// 2711230001  reassignable  198 json.Float64
// 2711230001  reassignable  199 json.Int64
// 2711230001  reassignable  200 json.Str
// 2711230001  reassignable  201 StartCPUProfile
// 2711230001  reassignable  202 StopCPUProfile
// 2711230001  reassignable  206 tcp.Dial
// 2711230001  reassignable  207 tcp.Listen
// 2711230001  reassignable  208 tcp.Accept
// 2711230001  reassignable  209 tcp.Close
// 2711240001  reassignable  134 cipher.GenerateKeyPair
// 2711240001  reassignable  592 gl.Destroy
// 2711240001  reassignable  593 gl.Strs
// 2711240001  reassignable  594 gl.Free
// 2711250001  reassignable  580 aff.print
// 2711250001  reassignable  581 aff.query
//
// Interval format. A version is yymmddnnnn, so version / 100000000 is the
// year since 2000, the next two digits the month, the next two the day and
// the last four the release on that day. The reassignable version of a
// deprecation is the same month and day OpcodeReassignmentIntervalYears years
// later, release 0001. Deprecated 2611200001 (2026-11-20 release 0001) is
// reassignable from 2711200001 (2027-11-20 release 0001). A 29 February
// deprecation without a 29 February in the target year moves to 1 March.
// TestFunctionalOpcodeLifecycleHistoryMatchesTable fails when this list and the table
// differ.

// OpcodeReassignmentIntervalYears is how long a deprecated opcode number
// stays unassigned.
const OpcodeReassignmentIntervalYears = 1

// LanguageVersionReassignable returns the version from which an opcode number
// deprecated in version deprecated may be assigned again.
func LanguageVersionReassignable(deprecated int64) int64 {
	year, month, day := languageVersionDate(deprecated)
	return languageVersionFromDate(year+OpcodeReassignmentIntervalYears, month, day, 1)
}

// LanguageVersionValid reports whether version is a yymmddnnnn with a real
// date and a release number of at least 1.
func LanguageVersionValid(version int64) bool {
	year, month, day := languageVersionDate(version)
	release := version % 10000
	if version <= 0 || version > 9912319999 || release < 1 || month < 1 || month > 12 || day < 1 {
		return false
	}
	return day <= languageVersionDaysInMonth(year, month)
}

func languageVersionDate(version int64) (year, month, day int) {
	return int(version / 100000000), int(version / 1000000 % 100), int(version / 10000 % 100)
}

func languageVersionFromDate(year, month, day int, release int64) int64 {
	if day > languageVersionDaysInMonth(year, month) {
		month, day = month+1, 1
	}
	return int64(year)*100000000 + int64(month)*1000000 + int64(day)*10000 + release
}

func languageVersionDaysInMonth(year, month int) int {
	switch month {
	case 2:
		if (2000+year)%4 == 0 && ((2000+year)%100 != 0 || (2000+year)%400 == 0) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}
