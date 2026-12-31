# sys/js

sys/js gives a CX program that runs in a browser the JavaScript values of
the page: the DOM, Web Audio, getUserMedia, WebGL and anything else the page
can reach. It wraps `syscall/js` of Go. It is in a cx built for js/wasm only,
and a run calls it only under `--enable=js`.

## Why wrap syscall/js and not write a new binding

Go already moves values between wasm and JavaScript, with a reference table
on the JavaScript side (`wasm_exec.js`). sys/js reuses it, so it adds no
JavaScript file of its own and works with the `wasm_exec.js` the playground
already loads. The library is a Go package,
[t2-cx-built-in-package-js-bindings](../t2-cx-built-in-package-js-bindings), registered through
[t2-cx-built-in-package-go-functions-callable-from-cx](../t2-cx-built-in-package-go-functions-callable-from-cx), so it needs no opcode
rows and costs a desktop build nothing.

## Values are references

A CX program holds a JavaScript value as an `i32` reference into a table of
`js.Value`. Reference 0 is `undefined`, 1 is `null` and 2 is `globalThis`, and
those never change. Every other function that returns a value adds it to the
table and returns a new reference. `js.ValueRelease` forgets one so its slot is
reused, and the table is emptied at the end of each run. A program that makes
values every frame should release them, or the table grows until the run
ends.

## Functions

| function | does |
|---|---|
| `js.Global() i32` | `globalThis` |
| `js.PropertyGet(object i32, name str) i32`, `js.PropertySet(object i32, name str, value i32)` | `object[name]` |
| `js.IndexGet(object i32, index i32) i32`, `js.IndexSet(object i32, index i32, value i32)` | `object[index]` |
| `js.MethodCall(object i32, name str, args []i32) (i32, bool)` | `object[name](...args)` |
| `js.FunctionInvoke(function i32, args []i32) (i32, bool)` | `function(...args)` |
| `js.ConstructorNew(constructor i32, args []i32) (i32, bool)` | `new constructor(...args)` |
| `js.ValueOfF64`, `ValueOfI32`, `ValueOfStr`, `ValueOfBool` | a CX value as a JavaScript value |
| `js.ValueOfF32Slice([]f32) i32`, `js.ValueOfUI8Slice([]ui8) i32` | a copy as a `Float32Array` or `Uint8Array` |
| `js.ValueF64`, `ValueI32`, `ValueStr`, `ValueBool` | a JavaScript value as a CX value, `NaN`, 0, `String(value)` and truthiness |
| `js.ValueF32Slice(i32) []f32`, `js.ValueUI8Slice(i32) []ui8` | a copy of a typed array |
| `js.ValueTypeCode(i32) i32` | `js.Type` of Go: 0 undefined, 1 null, 2 boolean, 3 number, 4 string, 5 symbol, 6 object, 7 function |
| `js.ValueLengthCount(i32) i32` | the `length` property, 0 when there is none |
| `js.ValueEqual(i32, i32) bool` | `===` |
| `js.ValueRelease(i32)` | forget a reference |
| `js.FunctionMake() i32`, `js.FunctionCallNext(function i32) (i32, bool)` | a callback for the page, see below |
| `js.PromiseAwait(promise i32) (i32, bool)` | wait for a promise, true when it fulfilled |
| `js.FrameWait() f64` | wait for the next animation frame, its time in ms |
| `js.WebglContext() i32`, `js.WebglTexture(texture i32) i32` | the WebGL2 context of sys/gl and the `WebGLTexture` of a name of `gl.GenTextures` |

A call that throws does not end the run. Its second output is `true` and the
first is the exception. A property of `undefined` or `null` reads as
`undefined` instead of throwing.

## Callbacks are queues

`syscall/js` runs a `js.FuncOf` on the goroutine the page calls it from, in
the middle of whatever the CX program is doing. The CX runtime is not
reentrant, so a callback cannot run CX code. `js.FunctionMake` returns a
JavaScript function that keeps the arguments of each call, as an array, and
returns `undefined`. The program takes them with `js.FunctionCallNext` in its
own loop, as it reads input events with `glfw.PollEvents`. A queue keeps the
newest 1024 calls. `js.FrameWait` and `js.PromiseAwait` let the page run, so
the calls arrive while the program waits.

## Gating, #822

sys/js reaches the page and through it the network, the camera and the
microphone, so it is a system library and is off unless `--enable=js`
names it. It gives a program everything the page can do, the `Function`
constructor included, so it is a whole other host and not a narrow one.
Nothing is recorded, and a run that uses it is not deterministic. It is
discouraged in the same way as `clock` and `graphics`, and it is for
programs that run in a browser on purpose. It does not load outside code
into cx: the code it calls is the page's, which the browser already runs.

A desktop cx has no sys/js. A program that imports it there fails to compile
as with any unknown package.
