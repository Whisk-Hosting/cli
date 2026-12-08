# purity

A Go linter that infers which functions are pure from what they do, with no annotations, and
rejects the rest. It needs no configuration.

```
purity ./...                 check every function
purity -since main ./...     check only the functions changed since main, uncommitted work included
go vet -vettool=$(which purity) ./...
```

Run on packages, purity runs itself as `go vet`'s tool: each package is analysed in a process
of its own from the facts its imports left in Go's build cache, so a run over a large repository
needs the memory of its largest package, and an unchanged package is not analysed again.

A function is pure when the same arguments always give the same result and nothing outside it
can tell it ran. purity reads every package's SSA form, the standard library and dependencies
included, and follows each call to everything it reaches. A finding names the first effect and
the chain of calls that leads to it:

```
plan.go:42:6: PURE_CLOCK: Plan is not pure: it reads the clock (score → time.Now). Fix: take the
time as a parameter, or move it into a file that starts //purity:shell.
```

| Code | Rejects |
|---|---|
| `PURE_MUTATION` | any change: a variable reassigned (`=`, `+=`, `++`, a reused `:=` other than `err`), a write into a field, element or map, `append` onto a slice that is not new, `copy`, `clear`, `delete`, or a call that changes an argument. A zero value declared with `var` may be filled by one call, such as a decoder's |
| `PURE_IO`, `PURE_CLOCK`, `PURE_RANDOM`, `PURE_ENV`, `PURE_CONCURRENCY`, `PURE_GLOBAL_READ`, `PURE_GLOBAL_WRITE`, `PURE_UNSAFE`, `PURE_MAP_ORDER`, `PURE_UNKNOWN_CALL`, `PURE_OUTSIDE_WRITE` | a function outside a shell file that reaches outside its arguments, directly or through anything it calls |
| `PURE_SHELL_DECIDES` | a function in a shell file that decides: a condition other than an error check, a nil check or a value already decided, or a loop with a condition |
| `PURE_TRUSTED_METHOD` | an `Error` or `String` method that is not pure, or a `Write([]byte)` method that changes its bytes, even in a shell file: callers holding only an interface trust them |
| `PURE_SHELL_PURE` | a shell file with nothing in it that reaches outside its arguments |

A shell file has a `//purity:shell` line above its package clause. It is the only place a
function may reach the outside world, and there it may only call, check errors and run steps;
every decision lives in a pure function. A shell may change what it was given, such as a client, a
connection or the server it wires, by a call or by writing its fields, since that is the effect;
what the shell builds itself, and package variables, it never changes.
Loops that build values go through iterators (`slices.Collect`, `slices.Sorted`,
`maps.Collect`) or a library such as `github.com/samber/lo`, whose `Map`, `Filter` and
`Reduce` pass as pure.

`purity/catalogue.go` covers only what source cannot show: the runtime, system calls, and the
few standard library functions whose caches and pools no caller can see. Tests and generated
files are not checked. `PURITY_STATS=DIR` leaves each checked function's verdict in a file per
package.
