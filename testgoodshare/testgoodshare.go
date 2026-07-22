package testgoodshare

import (
	"reflect"

	deepcopy "golang.design/x/reflect"
)

// ValidateUpdater checks if the updater function is valid.
// WRITE A TEST that calls this with your updater function and checks the result.
func ValidateUpdater[T any](initial T, f func(old T) T) bool {
	// Deep copy initial as 'backup'
	backup := deepcopy.DeepCopy(initial)
	// Apply the updater function
	result := f(initial)

	// walk initial recursively with result to see if they share any memory.
	// IF they do AND the value does not match backup, then the updater function is not valid.
	return walkValue(reflect.ValueOf(initial), reflect.ValueOf(result), reflect.ValueOf(backup))
}

func walkValue(init, result, backup reflect.Value) bool {
	init = unwrap(init)
	result = unwrap(result)
	backup = unwrap(backup)

	if !init.IsValid() || !result.IsValid() {
		return true
	}

	switch init.Kind() {
	case reflect.Pointer:
		if result.Kind() != reflect.Pointer || init.IsNil() || result.IsNil() {
			return true
		}
		if init.Pointer() == result.Pointer() {
			// Shared pointer: invalid only if the pointed-to value was mutated.
			return valuesEqual(init, backup)
		}
		return walkValue(init.Elem(), result.Elem(), elemOf(backup))

	case reflect.Slice:
		if result.Kind() == reflect.Slice && init.Pointer() != 0 && init.Pointer() == result.Pointer() {
			// Shared backing array: invalid only if contents were mutated.
			return valuesEqual(init, backup)
		}
		// Distinct headers may still share nested references (e.g. []*T).
		n := init.Len()
		if result.Kind() == reflect.Slice && result.Len() < n {
			n = result.Len()
		}
		for i := 0; i < n && result.Kind() == reflect.Slice; i++ {
			if !walkValue(init.Index(i), result.Index(i), indexOf(backup, i)) {
				return false
			}
		}
		return true

	case reflect.Map:
		if result.Kind() != reflect.Map || init.IsNil() || result.IsNil() {
			return true
		}
		if init.Pointer() == result.Pointer() {
			// Shared map: invalid only if contents were mutated.
			return valuesEqual(init, backup)
		}
		for _, key := range init.MapKeys() {
			rv := result.MapIndex(key)
			if !rv.IsValid() {
				continue
			}
			if !walkValue(init.MapIndex(key), rv, mapIndexOf(backup, key)) {
				return false
			}
		}
		return true

	case reflect.Struct:
		if result.Kind() != reflect.Struct {
			return true
		}
		for i := 0; i < init.NumField(); i++ {
			var b reflect.Value
			if backup.IsValid() && backup.Kind() == reflect.Struct && i < backup.NumField() {
				b = backup.Field(i)
			}
			if !walkValue(init.Field(i), result.Field(i), b) {
				return false
			}
		}
		return true

	case reflect.Array:
		if result.Kind() != reflect.Array {
			return true
		}
		for i := 0; i < init.Len(); i++ {
			if !walkValue(init.Index(i), result.Index(i), indexOf(backup, i)) {
				return false
			}
		}
		return true
	}

	return true
}

func unwrap(v reflect.Value) reflect.Value {
	for v.IsValid() && v.Kind() == reflect.Interface {
		v = v.Elem()
	}
	return v
}

func elemOf(v reflect.Value) reflect.Value {
	if v.IsValid() && v.Kind() == reflect.Pointer && !v.IsNil() {
		return v.Elem()
	}
	return reflect.Value{}
}

func indexOf(v reflect.Value, i int) reflect.Value {
	if v.IsValid() && (v.Kind() == reflect.Slice || v.Kind() == reflect.Array) && i < v.Len() {
		return v.Index(i)
	}
	return reflect.Value{}
}

func mapIndexOf(v reflect.Value, key reflect.Value) reflect.Value {
	if v.IsValid() && v.Kind() == reflect.Map {
		return v.MapIndex(key)
	}
	return reflect.Value{}
}

// valuesEqual reports whether v still matches backup (no mutation of shared memory).
func valuesEqual(v, backup reflect.Value) bool {
	if !backup.IsValid() {
		return false
	}
	if v.CanInterface() && backup.CanInterface() {
		return reflect.DeepEqual(v.Interface(), backup.Interface())
	}
	// Unexported fields: compare via reflect without Interface().
	return deepEqualValues(v, backup)
}

func deepEqualValues(a, b reflect.Value) bool {
	a = unwrap(a)
	b = unwrap(b)
	if !a.IsValid() || !b.IsValid() {
		return a.IsValid() == b.IsValid()
	}
	if a.Type() != b.Type() {
		return false
	}
	switch a.Kind() {
	case reflect.Bool:
		return a.Bool() == b.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return a.Int() == b.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return a.Uint() == b.Uint()
	case reflect.Float32, reflect.Float64:
		return a.Float() == b.Float()
	case reflect.Complex64, reflect.Complex128:
		return a.Complex() == b.Complex()
	case reflect.String:
		return a.String() == b.String()
	case reflect.Pointer, reflect.UnsafePointer:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		if a.Pointer() == b.Pointer() {
			return true
		}
		return deepEqualValues(a.Elem(), b.Elem())
	case reflect.Array, reflect.Slice:
		if a.Len() != b.Len() {
			return false
		}
		if a.Kind() == reflect.Slice && a.IsNil() != b.IsNil() {
			return false
		}
		for i := 0; i < a.Len(); i++ {
			if !deepEqualValues(a.Index(i), b.Index(i)) {
				return false
			}
		}
		return true
	case reflect.Map:
		if a.IsNil() != b.IsNil() {
			return false
		}
		if a.Len() != b.Len() {
			return false
		}
		for _, key := range a.MapKeys() {
			av, bv := a.MapIndex(key), b.MapIndex(key)
			if !bv.IsValid() || !deepEqualValues(av, bv) {
				return false
			}
		}
		return true
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			if !deepEqualValues(a.Field(i), b.Field(i)) {
				return false
			}
		}
		return true
	case reflect.Chan, reflect.Func:
		return a.Pointer() == b.Pointer()
	default:
		return false
	}
}
