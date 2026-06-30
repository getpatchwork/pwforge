// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 Robin Jarry <robin@jarry.cc>

package config

import (
	"fmt"
	"io"
	"reflect"
	"strings"
)

func Generate(cfg *Config, w io.Writer) error {
	v := reflect.ValueOf(*cfg)
	t := v.Type()

	fmt.Fprintln(w, "# Pwforge configuration file.")

	for i := range t.NumField() {
		field := t.Field(i)

		if field.Tag.Get("kong") == "-" {
			continue
		}
		if field.Type.Kind() == reflect.Slice {
			continue
		}

		if _, ok := field.Tag.Lookup("embed"); ok {
			prefix := strings.TrimSuffix(field.Tag.Get("prefix"), "-")
			fmt.Fprintf(w, "\n[%s]\n", prefix)
			writeSection(w, field.Type, v.Field(i))
			continue
		}

		writeField(w, t.Name(), field, v.Field(i), "\n")
	}

	fmt.Fprintln(w, "\n# Per-project overrides.")
	fmt.Fprintln(w, "#[[project]]")
	fmt.Fprintln(w, `#name = "my-project"`)
	fmt.Fprintln(w, `#owner = ""`)
	fmt.Fprintln(w, `#repo = ""`)
	fmt.Fprintln(w, `#fork-owner = ""`)
	fmt.Fprintln(w, `#fork-repo = ""`)
	fmt.Fprintln(w, `#subject-prefix = ""`)

	return nil
}

func writeSection(w io.Writer, t reflect.Type, v reflect.Value) {
	for i := range t.NumField() {
		writeField(w, t.Name(), t.Field(i), v.Field(i), "")
	}
}

func camelToKebab(s string) string {
	var buf strings.Builder
	for i := range len(s) {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			lower := c + ('a' - 'A')
			if i > 0 && s[i-1] >= 'a' && s[i-1] <= 'z' {
				buf.WriteByte('-')
			} else if i > 0 && i+1 < len(s) && s[i+1] >= 'a' && s[i+1] <= 'z' {
				buf.WriteByte('-')
			}
			buf.WriteByte(lower)
		} else {
			buf.WriteByte(c)
		}
	}
	return buf.String()
}

func writeField(w io.Writer, _ string, field reflect.StructField, val reflect.Value, prefix string) {
	name := field.Tag.Get("name")
	if name == "" {
		name = camelToKebab(field.Name)
	}

	help := field.Tag.Get("help")
	if help != "" {
		fmt.Fprintf(w, "%s# %s\n", prefix, help)
	} else if prefix != "" {
		fmt.Fprint(w, prefix)
	}

	active := ""

	if !val.IsZero() {
		active = fmt.Sprint(val.Interface())
	} else if def := field.Tag.Get("default"); def != "" {
		active = def
	}

	if active != "" {
		fmt.Fprintf(w, "%s = %s\n", name, formatValue(field.Type, active))
	} else {
		fmt.Fprintf(w, "#%s = %s\n", name, zeroValue(field.Type))
	}
}

func formatValue(t reflect.Type, val string) string {
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int64:
		return val
	default:
		return fmt.Sprintf("%q", val)
	}
}

func zeroValue(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Bool:
		return "false"
	case reflect.Int, reflect.Int64:
		return "0"
	default:
		return `""`
	}
}
