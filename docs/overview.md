# Overview Over the CX Codebase

This file contains an overview of the CX codebase.  It is recommended reading
if you want to get involved in developing CX.

## Directory structure

Every Go package sits one level below the root as `t<N>-cx-<system>-<subject>`.
A package imports packages of its own tier N or a lower one.
See the README for the rule.

### CX Source Code

* **t1-cx-compiler-program-syntax-tree/** the data structures representing a CX program, the memory
model and the serializer. The root of the tree is the `CXProgram` struct.
* **t2-cx-runtime-language-opcodes/**, **t2-cx-runtime-syntax-tree-interpreter/** the runtime part of CX.
* **t2-cx-compiler-declarations-parser/**, **t2-cx-compiler-function-bodies-parser/**, **t2-cx-compiler-source-to-syntax-tree/**
the parser. It analyzes the source code and builds the tree above.
* **t3-cx-terminal-program-cx-command-line/** the cx binary.
* **vendor/** 3rd party code needed to build CX. It is not part of the CX
sources themselves.

### Tests and benchmarks

* **tests/** product tests and regression tests for the CX parser and
interpreter, run by `TestIntegrationCxPrograms` of `t3-cx-terminal-program-cx-command-line` (`make test`). See the file
`CONTRIBUTING.md` for more details about the tests.
* **tests/benchmarks/** benchmarks of CX against the same algorithms in Go.

## Parser Workflow

The CX parser analyzes the source code of a CX program and
 works in two passes:

1. The first pass (in `t2-cx-compiler-declarations-parser`) reads all the types, global variables and
function names and stores them.
2. The second pass (in `t2-cx-compiler-function-bodies-parser`) reads the full source code of the program and
creates the object tree representing the program. This tree will be passed to
the interpreter run.

Each pass of the parser contains a lexer and a parser proper.  If you are not
familiar with these terms, we suggest that you read an introductory text about
computer compilers.

## Interpreter

The interpreter interprets the internal representation of the program. This
representation is created by a tree of the data structures in the following
subsections.


