// Package javascript is sys/js, the JavaScript values of the page for a CX
// program that runs in a browser. It wraps syscall/js of Go as functions a
// js/wasm host registers with t2-cx-built-in-package-go-functions-callable-from-cx, gated by --enable=js.
// A program holds a JavaScript value as an i32 reference into a table, see
// docs/JavascriptLibrary.md. Outside js/wasm the package is empty.
package javascript
