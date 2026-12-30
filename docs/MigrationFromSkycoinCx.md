# Moving from skycoin/cx to skycoin/skycoin-cx

[skycoin/cx](https://github.com/skycoin/cx) is deprecated. Its last commit is
from November 2022 and its last release, 0.8.0, from March 2021. CX continues in
[skycoin/skycoin-cx](https://github.com/skycoin/skycoin-cx), which started
from the last commit of its `develop` branch, 0c08a443, and has its history.

## Install

Remove the old `cx` from your `PATH` first, because both programs have the
same name. Then follow [Install](../README.md#install). `cx version` prints a
version that starts with v0.9 or is newer.

## Change a program

Run the program with the new `cx`. The compiler lists every place that must
change, and most messages name the new form. Of the 26 programs directly in
`tests/examples` of skycoin/cx, 2 run unchanged. This is a program for 0.8.0.

```
package main

var counter i32

func add(n i32) {
	counter = counter + n
}

func main() {
	add(2)
	str.print(str.concat("counter ", i32.str(counter)))
}
```

The new `cx` answers

```
error: old.cx:6:12 function 'add' uses global 'counter' without declaring it, add global counter at the top of its body
error: old.cx:11:2 str.print was renamed to string.PrintLine in language version 2611200002, import "sys/string"
error: old.cx:11:12 str.concat was renamed to string.StringsConcatenateFof in language version 2612290005, import "sys/string"
error: old.cx:11:43 function 'main' uses global 'counter' without declaring it, add global counter at the top of its body
```

With these four changes it runs and prints `counter 2`.

```
package main

import "sys/string"

var counter i32

func add(n i32) {
	global counter
	counter = counter + n
}

func main() {
	global counter
	add(2)
	string.PrintLine(string.StringsConcatenateFof("counter ", i32.str(counter)))
}
```

## What is different

| In skycoin/cx | In skycoin/skycoin-cx |
|---|---|
| A built-in library is imported by its name, such as `"os"`, or not at all. | It is imported with `sys/`, such as `"sys/os"`. |
| `str.print`, `str.concat` and other short names | Longer names. The error message gives the new one. |
| `==`, `<` and `+` work on `str`. | They are compile errors. The message names the function to use. |
| A function uses any global. | It lists the globals it uses in a `global` statement at its top. |
| A local may have the name of a global, a package or a type. | It is a compile error. |
| Files and the network are always available. | A run enables them, as in `cx --enable=file,net program.cx`, and files stay below the working directory. |
| `http` and `tcp` | Removed. `sys/net` has TCP and UDP sockets. |
| `json` | Removed from the language. |
| `gl`, `glfw` | `sys/gl` and `sys/glfw`, in a `cx` built with `make build-gui`. |

A program that `cx` serialized with 0.8.0 must be compiled again from its
source. The README lists the additions
([The language today](../README.md#the-language-today)), and every language version is in
[LanguageGuide.md](../LanguageGuide.md#language-versions).

## Change a Go program that imports CX

The module is `github.com/skycoin/skycoin-cx`, and its packages have other
names and other exported functions. There is no compatibility layer.

## Projects around CX

| Old | New |
|---|---|
| [cx-chains](https://github.com/skycoin/cx-chains) | [cx-chain](https://github.com/skycoin/cx-chain) and [skycoin-cx-fiber](https://github.com/skycoin/skycoin-cx-fiber) |

## Issues and pull requests

Open them in [skycoin/skycoin-cx](https://github.com/skycoin/skycoin-cx/issues).
Open issues of skycoin/cx that still applied in November 2026 were filed
again there, each with a link to the original.
