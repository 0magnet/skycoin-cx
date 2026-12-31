# Naming workflow

This is the working procedure for names in skycoin-cx and the repositories
that follow it, such as skycoin-cx-agents. The rules and their sources are in
[NamingStandard.md](NamingStandard.md) (R1 to R10). The plan for the renames
still to do is in [NamingPlan.md](NamingPlan.md). This page says how to apply
them to each kind of name, and how to check and normalize.

## Names by kind

Every name follows R1 to R10. What changes by kind is the last word and where
the verb goes.

| Kind | Form | Example |
|---|---|---|
| Go package folder | `t<N>-cx-<system>-<subject>`, the tier first | `t0-cx-runtime-value-types-in-memory` |
| Go file | lower case words joined by hyphens, named after the one type it declares, so the files of a system sort together. Methods and `<Type>...` functions sit beside the type (`make check-go-file-one-type`) | `ir-opcode.go` |
| Go file with functions of one object | `<object>_fon.go` for functions that write to it, `<object>_fof.go` for functions that only read it (R29) | `cx-abi-host-state_fon.go` |
| CX project folder | `t<N>-<project>-cx`, the tier first | `t0-cxtui-cx` |
| CX file | `N` and five digits, the system times 100 plus the object, then `-<project>-<system>-<object>.cx`. Systems are numbered in import order, one type per file | `N00202-tui-terminal-input-line-read.cx` |
| Struct or class, Go type | noun phrase, subject first, no verb (R4, R5) | `AgentChatReplyQueue` |
| One-field text type | noun phrase ending in a representation word (R6) | `AgentChatUserRequestText` |
| Function or method | object, verb, information (R5) | `FileDescriptorWriteI64`, `SocketClose` |
| Constructor | `<Type>New` | `CXProgramNew` |
| Field | what it holds and its representation (R6, R7) | `TimeoutMilliseconds`, `AgentName` |
| Variable or parameter | the same as a field. A receiver or loop index keeps its short name | `sandboxName`, not `name` |
| Constant or code set | the set as subject, the member last | `CommandCodeQuit` |
| Boolean | a state with no `is` or `has` prefix | `connected` |

Two rules apply to every kind. No word from the R2 noise list appears, and
`Value`, `Result`, `Object`, `Tool` and `Name` appear only with what they belong
to. Nothing that leaves the process is renamed (R10). That covers CX keywords,
opcode and library names, JSON keys, flags and file formats. Such a word is
held in a typed value whose own name follows the rules.

## Check

`make check-names` checks every Go name outside tests against the rules that
a tool can decide. These are the noise words, the bare `Value`, `Result`,
`Object`, `Tool` and `Name`, the bare `Get`, the `is` and `has` prefixes, verb
first exported functions, the package name repeated, underscores and short
abbreviations at package level, and the package folder pattern. For R6 it
reports a type, field, variable, constant, parameter or result whose last
word is a representation outside the closed list, such as `Str`, `String`,
`Id`, `Uri`, `Json`, `Num`, `Number`, `Len`, `Length`, `Size`, `Ms` and
`Sec`, or a time quantity with no unit, such as `Timeout`, `Duration`,
`Delay` and `Interval`. The check is the Go test `TestIntegrationNames` of
`tests/source-checks`.

```
make check-names
```

A finding is keyed as `file|kind|parent|name`, without the line, so an edit
elsewhere in the file does not move it. `scripts-check/naming-rule-exceptions.txt` lists the
findings that are left, each with its reason in a comment. The check fails on
a finding that is not listed and on a listed entry that is fixed, so the
allowlist only shrinks. Never add a new name to it. Rename the name instead.

The tool cannot decide meaning. R3 (one word per concept), R7 (the kind and
the owner) and R8 (every word in the glossary) are checked by a person, using
the three questions in the procedure of NamingStandard.md. The tool also does
not know types, so whether a value name that ends in another word needs a
representation word is a person's check too.

## Uses of a name

Before a name changes, every use of it has to be known. gopls lists them with
their positions, for a Go name at `file:line:column`. For a CX name, or a name
in text and comments, `git grep -nw` lists the lines.

```
gopls references t1-cx-compiler-program-syntax-tree/cx-program_def.go:15:6
git grep -nw CXProgramRun
```

## Normalize

A rename batch goes as follows.

1. Take the findings for one package or one tier from `make check-names`.
2. Find every use of each name (Uses of a name above).
3. Propose the new name and list the rules it satisfies, for example
   `Agent.Name -> AgentName (R2, R6)`. Pick words already in the glossary and
   in use in the repository.
4. Post the batch table to the dev group before it merges. An objection is
   either a broken rule, so the name is fixed, or a missing rule, so
   NamingStandard.md is amended with the objection's wording. A name is never
   just renamed again.
5. Rename. A Go struct field keeps its JSON tag, and a field without a tag
   gets one with its old name, so the JSON stays the same. Regenerate any
   generated code, such as the jsoncodec methods.
6. Run `make check`. The allowlist shrinks by the renamed entries.
7. Open one pull request per batch, with the old to new table in its
   description.
