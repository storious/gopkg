package assert

import (
	"reflect"
)

type testingT interface {
	Helper()
	Fatal(args ...any)
	Fatalf(format string, args ...any)
}

// Assert .
func Assert(t testingT, cond bool, val ...any) {
	t.Helper()
	if !cond {
		if len(val) > 0 {
			val = append([]any{"assertion failed:"}, val...)
			t.Fatal(val...)
		} else {
			t.Fatal("assertion failed")
		}
	}
}

// Assertf .
func Assertf(t testingT, cond bool, format string, val ...any) {
	t.Helper()
	if !cond {
		t.Fatalf(format, val...)
	}
}

// DeepEqual .
func DeepEqual(t testingT, expected, actual any) {
	t.Helper()
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("assertion failed, unexpected: %v, expected: %v", actual, expected)
	}
}

func isNil(rv reflect.Value) bool {
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer,
		reflect.UnsafePointer, reflect.Interface, reflect.Slice:
		if rv.IsNil() {
			return true
		}
	default:
	}
	return false
}

func Nil(t testingT, data any) {
	t.Helper()
	if data == nil || isNil(reflect.ValueOf(data)) {
		return
	}
	t.Fatalf("assertion failed, unexpected: %v, expected: nil", data)
}

func NotNil(t testingT, data any) {
	t.Helper()
	if data == nil || isNil(reflect.ValueOf(data)) {
		t.Fatalf("assertion failed, unexpected: %v, expected: not nil", data)
	}
}

// NotEqual .
func NotEqual(t testingT, expected, actual any) {
	t.Helper()
	if expected == nil || actual == nil {
		if expected == actual {
			t.Fatalf("assertion failed: %v == %v", actual, expected)
		}
	}

	if reflect.DeepEqual(actual, expected) {
		t.Fatalf("assertion failed: %v == %v", actual, expected)
	}
}

func True(t testingT, obj any) {
	t.Helper()
	DeepEqual(t, true, obj)
}

func False(t testingT, obj any) {
	t.Helper()
	DeepEqual(t, false, obj)
}

// Panic .
func Panic(t testingT, fn func()) {
	t.Helper()
	defer func() {
		if err := recover(); err == nil {
			t.Fatal("assertion failed: did not panic")
		}
	}()
	fn()
}

// NotPanic .
func NotPanic(t testingT, fn func()) {
	t.Helper()
	defer func() {
		if err := recover(); err != nil {
			t.Fatal("assertion failed: panicked")
		}
	}()
	fn()
}
