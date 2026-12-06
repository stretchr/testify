package mock

import (
	"fmt"
	"reflect"

	"github.com/stretchr/testify/internal/spew"
)

// argumentSpew formats values whose fmt %v would call String or Error.
// DisableMethods keeps that call from re-entering a mock while Diff holds its mutex.
var argumentSpew = spew.ConfigState{
	DisableMethods:          true,
	DisablePointerAddresses: true,
	DisableCapacities:       true,
	SortKeys:                true,
	MaxDepth:                10,
}

func displayArg(v interface{}) string {
	if _, ok := v.(missingArgument); ok {
		return missing.String()
	}
	if v == nil || !callsUserStringer(reflect.ValueOf(v), map[uintptr]struct{}{}) {
		return fmt.Sprintf("(%[1]T=%[1]v)", v)
	}
	return fmt.Sprintf("(%T=%s)", v, argumentSpew.Sprintf("%v", v))
}

func callsUserStringer(v reflect.Value, seen map[uintptr]struct{}) bool {
	if !v.IsValid() {
		return false
	}
	if v.Kind() == reflect.Interface {
		if v.IsNil() {
			return false
		}
		return callsUserStringer(v.Elem(), seen)
	}
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return false
		}
		if _, ok := seen[v.Pointer()]; ok {
			return false
		}
		seen[v.Pointer()] = struct{}{}
	}
	if isOwnedStringer(v) {
		return false
	}
	if isUserStringer(v) {
		return true
	}
	switch v.Kind() {
	case reflect.Ptr:
		return callsUserStringer(v.Elem(), seen)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if callsUserStringer(v.Field(i), seen) {
				return true
			}
		}
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return false
		}
		for i := 0; i < v.Len(); i++ {
			if callsUserStringer(v.Index(i), seen) {
				return true
			}
		}
	case reflect.Map:
		if v.IsNil() {
			return false
		}
		for _, key := range v.MapKeys() {
			if callsUserStringer(key, seen) || callsUserStringer(v.MapIndex(key), seen) {
				return true
			}
		}
	}
	return false
}

func isOwnedStringer(v reflect.Value) bool {
	if !v.IsValid() || !v.CanInterface() {
		return false
	}
	switch v.Interface().(type) {
	case argumentMatcher, *FunctionalOptionsArgument, missingArgument, *Mock:
		return true
	}
	return methodIsMockString(v)
}

func isUserStringer(v reflect.Value) bool {
	if !v.IsValid() || !v.CanInterface() || isOwnedStringer(v) {
		return false
	}
	_, isStringer := v.Interface().(fmt.Stringer)
	_, isError := v.Interface().(error)
	return isStringer || isError
}

func methodIsMockString(v reflect.Value) bool {
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return false
	}
	m, ok := v.Type().MethodByName("String")
	if !ok {
		return false
	}
	return m.Func.Pointer() == reflect.ValueOf((*Mock).String).Pointer()
}
