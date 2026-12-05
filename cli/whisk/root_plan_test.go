package whisk

import (
	"reflect"
	"testing"
)

func TestTerminalEnvKeepsEveryField(t *testing.T) {
	var env Env
	v := reflect.ValueOf(&env).Elem()
	for i := range v.NumField() {
		f := v.Field(i)
		if f.Kind() == reflect.Interface {
			continue
		}
		switch f.Kind() {
		case reflect.String:
			f.SetString("x")
		case reflect.Bool:
			f.SetBool(true)
		case reflect.Func:
			f.Set(reflect.MakeFunc(f.Type(), func([]reflect.Value) []reflect.Value { return nil }))
		default:
			t.Fatalf("Env.%s is a %s; give terminalEnv a case for it and set it here", v.Type().Field(i).Name, f.Kind())
		}
	}
	got := reflect.ValueOf(terminalEnv(env))
	for i := range v.NumField() {
		name := v.Type().Field(i).Name
		if v.Field(i).Kind() == reflect.Interface {
			continue
		}
		if v.Field(i).Kind() == reflect.Func {
			if got.Field(i).IsNil() {
				t.Errorf("terminalEnv drops Env.%s", name)
			}
			continue
		}
		if !reflect.DeepEqual(got.Field(i).Interface(), v.Field(i).Interface()) {
			t.Errorf("terminalEnv drops Env.%s", name)
		}
	}
}
