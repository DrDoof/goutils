// Package config provides environment-based configuration loading with struct tags.
package config

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"time"
)

// Parse populates a struct from environment variables using struct tags.
// Supported tags: env (var name), default (fallback), required (must be set), sensitive (mask in logs).
func Parse(cfg interface{}) error {
	v := reflect.ValueOf(cfg).Elem()
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		envKey := field.Tag.Get("env")
		if envKey == "" {
			continue
		}
		val := os.Getenv(envKey)
		if val == "" {
			val = field.Tag.Get("default")
		}
		if val == "" && field.Tag.Get("required") == "true" {
			return fmt.Errorf("required env var %s is not set", envKey)
		}
		if val == "" {
			continue
		}
		if err := setField(v.Field(i), val); err != nil {
			return fmt.Errorf("config %s: %w", envKey, err)
		}
	}
	return nil
}

func setField(field reflect.Value, val string) error {
	switch field.Kind() {
	case reflect.String:
		field.SetString(val)
	case reflect.Int, reflect.Int64:
		if field.Type() == reflect.TypeOf(time.Duration(0)) {
			d, err := time.ParseDuration(val)
			if err != nil {
				return err
			}
			field.Set(reflect.ValueOf(d))
		} else {
			n, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				return err
			}
			field.SetInt(n)
		}
	case reflect.Bool:
		b, err := strconv.ParseBool(val)
		if err != nil {
			return err
		}
		field.SetBool(b)
	}
	return nil
}
