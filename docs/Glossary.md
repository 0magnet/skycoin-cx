# Glossary

One definition for each word that names of the CX host ABI use. Rule R8 of
[NamingStandard.md](NamingStandard.md) refuses a name with a word that is not
here. The list is a first draft for Synth to correct. When a definition
changes, the names that use the word are checked again.

| Word | Meaning | Not this |
|---|---|---|
| Abi | the fixed layout, in bytes, of the structs that CX code and a host exchange, see [CxHostAbi.md](CxHostAbi.md) | the calling convention of a processor |
| Agent | one running cx-agent | a person, or an LLM |
| Byte Buffer | a part of byte_buffer_memory with a Gid, which CX code reads and writes in place | |
| Clock | the count of nanoseconds that a host gives a run, monotonic when it never goes back, wall when it counts from 1970 UTC | the clock of a processor |
| Code | a number with a fixed list of meanings | source code |
| Command | one request of CX code to a host, one struct with one type code | a line typed in a shell |
| Command Output File | the file that keeps the outputs of the host for each command of one run, so that a later run gets the same outputs | the text that a program prints |
| Connection | one network connection between an agent and the server, with its socket file descriptor | the right to use an environment |
| CX IR Run | one run of the CX IR that the compiler made from a CX source, in one environment | the source |
| Decode | the work of an LLM that turns the tokens of a context into the tokens of an output | reading a file format |
| Definition | the constant description of one command, its number, name and fields | an object of the compiler, which ObjectModel.md calls Def |
| Environment | one CxAbiHostState, with its own strings, buffers, files, clock and random seed | the environment variables of an operating system |
| Error Code | the output in the header of a command struct, 0 for success | a text |
| Execute | what a host does with one command: it reads the input, does the operation and writes the output | what a processor does with an instruction |
| Field | one i64 of a command struct after the header, or its bytes of variable size | |
| File | a named sequence of bytes that a host keeps | a Go source file |
| File System | the files of one host, found by path | the kind of format on a disk |
| Fof | function of one object, the end of the name of a source file whose functions only read that object | the end of a function name |
| Fon | function on one object, the end of the name of a source file whose functions write to that object | the end of a function name |
| Gid | the i64 that names one string, buffer, file or context, see [GidVariants.md](GidVariants.md) | an address |
| Host | the Go value that executes the commands of one run | the computer |
| Input | the fields of a command struct that CX code writes | the lines that a user types |
| Llm | a large language model | the server that runs it |
| Memory | the random access memory of the operating system process | a disk |
| Mng | the struct that holds the array of all objects of one type and gives out their Gids, see [ObjectModel.md](ObjectModel.md) | a person or a process |
| Offset | the count of bytes or tokens from a named start to the first one that is meant | an address of the process |
| Operating System | Linux, macOS or Windows on the real computer | the CX desktop |
| OS File Descriptor | the i64 that the CX host returns when it opens a file. The host refuses the number of a closed file | the number of the Linux kernel |
| Output | the fields of a command struct that the host writes, with the error code | the text that a program prints |
| Printed Bytes | what one run and its compiler wrote with `print` and `printf` or as errors | the output of a command |
| Random Seed | the 32 bytes from which all random numbers of a run follow | a random number |
| Reader | a type that reads one file from start to end | |
| Ring | the bytes that hold the command structs with variable bytes of one run, used again from the start | |
| Server | an operating system process that others connect to over a network connection | a computer |
| State | all data that changes while a run goes on, held in one struct | a constant table |
| String | a sequence of bytes with a Gid that a host keeps once | the type str of CX |
| Struct | the bytes of one command: header, inputs, outputs and then at most one field of variable size | any Go struct |
| Token | an i32 that stands for a piece of text for one LLM | a word of the source code |
| Type Code | the number at byte 4 of a command struct that says which command it is | a Go type |
| Writer | a type that writes one file from start to end | |
