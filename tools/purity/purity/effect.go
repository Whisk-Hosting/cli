package purity

import "strings"

type Effect uint32

const (
	IO Effect = 1 << iota
	Clock
	Random
	Env
	Concurrency
	GlobalRead
	GlobalWrite
	Unsafe
	Order
	Dynamic
	Outside
)

type kind struct {
	effect Effect
	code   string
	does   string
	fix    string
}

var kinds = []kind{
	{IO, "PURE_IO", "does I/O", "do the I/O in the caller and pass what it found in"},
	{Clock, "PURE_CLOCK", "reads the clock", "take the time as a parameter"},
	{Random, "PURE_RANDOM", "uses randomness", "take the random value as a parameter"},
	{Env, "PURE_ENV", "reads the machine's environment", "read it once in the caller and pass it in"},
	{Concurrency, "PURE_CONCURRENCY", "starts or waits on concurrent work", "run the work in the caller"},
	{GlobalRead, "PURE_GLOBAL_READ", "reads a package variable that changes", "pass the value in"},
	{GlobalWrite, "PURE_GLOBAL_WRITE", "changes a package variable", "return the new value"},
	{Unsafe, "PURE_UNSAFE", "uses unsafe or reflection to change memory", "use typed code"},
	{Order, "PURE_MAP_ORDER", "depends on a map's iteration order, which changes each run", "range over slices.Sorted(maps.Keys(m))"},
	{Dynamic, "PURE_UNKNOWN_CALL", "calls something the linter cannot see into", "call a concrete function or pass the function in"},
	{Outside, "PURE_OUTSIDE_WRITE", "changes memory it neither made nor was given", "return the change for the caller to make"},
}

func first(e Effect) kind {
	for _, k := range kinds {
		if e&k.effect != 0 {
			return k
		}
	}
	return kind{}
}

func rank(e Effect) int {
	for i, k := range kinds {
		if e&k.effect != 0 {
			return i
		}
	}
	return len(kinds)
}

func describe(e Effect) string {
	var parts []string
	for _, k := range kinds {
		if e&k.effect != 0 {
			parts = append(parts, k.does)
		}
	}
	return strings.Join(parts, ", ")
}
