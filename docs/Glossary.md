# Glossary

One definition for each word that names of the CX host ABI use. Rule R8 of
[NamingStandard.md](NamingStandard.md) refuses a name with a word that is not
here. The list is a first draft for Synth to correct. When a definition
changes, the names that use the word are checked again.

| Word | Meaning | Not this |
|---|---|---|
| Abi | the fixed layout, in bytes, of the structs that CX code and a host exchange, see [CxHostAbi.md](CxHostAbi.md) | the calling convention of a processor |
| Agent | one running cx-agent | a person, or an LLM |
| Answer | the outputs and the error code that a host writes into a command struct | the text that an LLM writes |
| Code | a number with a fixed list of meanings | source code |
| Command | one request of CX code to a host, one struct with one type code | a line typed in a shell |
| Error Code | the i64 at byte 8 of a command struct, 0 for success | a text |
| File | a named sequence of bytes that a host keeps | a Go source file |
| Gid | the i64 that names one string, buffer, file or context, see [GidVariants.md](GidVariants.md) | an address |
| Host | the Go value that answers the commands of one run | the computer |
| Llm | a large language model | the server that runs it |
| Memory | the random access memory of the operating system process | a disk |
| Operating System | Linux, macOS or Windows on the real computer | the CX desktop |
| Reader | a type that reads one file from start to end | |
| Server | an operating system process that others connect to over a network connection | a computer |
| Struct | the bytes of one command, a header of 16 bytes and then its fields | any Go struct |
| Type Code | the number at byte 4 of a command struct that says which command it is | a Go type |
| Writer | a type that writes one file from start to end | |
