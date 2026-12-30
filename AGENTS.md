# AGENTS.md

Rules for anyone changing this repository, people and coding agents alike.
The full list is [docs/Conventions.md](docs/Conventions.md). `make check`
enforces the tier, init, interface, naming and recover rules.

## Naming

Every name describes itself. Names are hierarchical and lexicographically
prefixed, and they use Java type name style (UpperCamelCase).

- The most general part comes first, and each later part narrows it:
  `Struct`, `StructDefinition`, `StructDefinitionAppendField`.
- A function name is object, verb, information, as `FileDescriptorWriteI64`.
  `Fof` and `Fon` are ends of file names and not of function names.
- Related names share a prefix, so they sort next to each other:
  `RegisterClear`, `RegisterFocusLeft`, `RegisterTypeSet`.
- A name that does not say what it is is invalid. That includes single
  letters, `Tmp`, `Data`, `Info`, `Handler`, `Do`, `Get`, and the method
  names `Error`, `Unwrap`, `Code`, `Is` and `As`. The words `Temp`, `Item`,
  `Thing`, `Stuff`, `Misc`, `Handle`, `Process`, `Manager`, `Helper` and
  `Util` are invalid as well, alone or as part of a name, and no package is
  named `util`.
- Booleans, and functions that return one, take no `is` or `has` prefix.
- Words are whole words, so `Identifier` and not `ID` (rule R1). The only
  abbreviations are the usual acronyms rule R1 lists, such as `JSON`,
  `UDP`, `URL` and `CX`.

The full standard, with the source behind each rule, is
[docs/NamingStandard.md](docs/NamingStandard.md).

`make check-names` fails on a Go name that breaks these rules, as listed in
[docs/NamingPlan.md](docs/NamingPlan.md). The exceptions are listed with their
reasons in `scripts-check/naming-rule-exceptions.txt`, which only shrinks.

## Tests

Tests are functional or integration tests. Unit and trivial tests are removed
once what they check is covered by a functional or integration test. The
classes, the inventory and the layout are in [docs/Testing.md](docs/Testing.md).

## Host paths

A host path is a base directory and a relative part. The part inside the
project or working folder is printable ASCII of at most 255 bytes, and the
system part above it may hold other bytes, with a warning. The policy, with
Synth's decision of 2026-12-09, is [docs/HostPaths.md](docs/HostPaths.md).

## Files

A function, command or tool that works on files behaves like its POSIX
counterpart on Linux. It does nothing the caller did not ask for. Writing a
file into a missing directory fails with "No such file or directory", and only
mkdir makes a directory.

## Writing

- Name the thing. "The agent", "the tool" or "the server" is not enough when
  a reader can ask which one. Write cx-agent, femtoclaw, the agent server, or
  the name of the person.
- The first sentence names its subject. Do not open with "it" or "this" for
  something in an earlier message.
- Write "the X" only after X has a name or an explanation in the same text.
- Explain a term before you use it, or in the same sentence.
- One word means one thing. CX is the language, cx is the program that
  compiles and runs CX source files, and CX OS is the desktop in the browser.
- Every verb has its object, and every actor has a name. Look the name of a
  function up in the source.
- A number says what was measured, on which computer, and compared with what.
- A list holds things of one kind.
- Say where a thing is. A file has a path, a pull request has a repository and
  a number.
- These rules hold for messages, reports, pull requests, comments and documents.

## Changes

- `make check` passes before every push.
- One branch and one pull request per change, merged into `main`.
- No coding tool attribution in commits or pull requests.

## Decisions

A question that needs the project lead's decision is a decision request.

- A progress report only says that decisions are open. The requests go in a
  separate message, one per message or all of them grouped in one.
- Every request has a number that never changes and is never reused, and a
  self describing name, for example `D12 GlobalSamePackageDeclarationDecision`.
  The lead can answer by number.
- Each request states what exists now with real names and files, asks one
  question, gives the options as full sentences that each say what changes,
  and ends with a recommendation and its reason.
- An unanswered request that the lead leaves to us takes the recommended
  option, and the report says so.
- The answer is recorded on the matching issue, or in the pull request that
  carries it out.
