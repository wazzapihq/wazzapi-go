package wazzapi

import (
	"bytes"
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Object is an untyped JSON object, used where the API shape is open.
type Object = map[string]any

// Ptr returns a pointer to v. Use it for optional request fields, for
// example ValidatePhone: wazzapi.Ptr(false).
func Ptr[T any](v T) *T { return &v }

// Time decodes the timestamp formats that the API emits: RFC 3339 with a
// zone, and ISO 8601 without a zone (read as UTC).
type Time struct{ time.Time }

var timeLayouts = []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05.999999999Z07:00", "2006-01-02"}

func (t *Time) UnmarshalJSON(raw []byte) error {
	if bytes.Equal(raw, []byte("null")) {
		return nil
	}
	value, err := strconv.Unquote(string(raw))
	if err != nil {
		return fmt.Errorf("wazzapi: time %s is not a JSON string", raw)
	}
	for _, layout := range timeLayouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			t.Time = parsed
			return nil
		}
	}
	return fmt.Errorf("wazzapi: cannot parse time %q", value)
}

func (t Time) MarshalJSON() ([]byte, error) {
	return []byte(strconv.Quote(t.UTC().Format(time.RFC3339Nano))), nil
}

// PathSegment escapes one path parameter. It rejects values that would
// change the request path, such as "", "..", or a value with "/".
func PathSegment(name, value string) (string, error) {
	if value == "" || value == "." || value == ".." || strings.ContainsAny(value, `/\`) {
		return "", fmt.Errorf("wazzapi: %s %q is not a valid path segment", name, value)
	}
	return url.PathEscape(value), nil
}

// path builds an API path from a template with {name} placeholders and
// name/value pairs.
func path(template string, pairs ...string) (string, error) {
	for i := 0; i+1 < len(pairs); i += 2 {
		segment, err := PathSegment(pairs[i], pairs[i+1])
		if err != nil {
			return "", err
		}
		template = strings.Replace(template, "{"+pairs[i]+"}", segment, 1)
	}
	return template, nil
}

// query encodes an options struct. Fields use `url:"name"` tags; zero
// values and nil pointers are omitted, so use a pointer to send false or 0.
func query(options any) url.Values {
	values := url.Values{}
	v := reflect.ValueOf(options)
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return values
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return values
	}
	for i := range v.NumField() {
		field := v.Type().Field(i)
		name := strings.Split(field.Tag.Get("url"), ",")[0]
		if name == "" || name == "-" {
			continue
		}
		value := v.Field(i)
		if value.Kind() == reflect.Pointer {
			if value.IsNil() {
				continue
			}
			value = value.Elem()
		} else if value.IsZero() {
			continue
		}
		if value.Kind() == reflect.Slice {
			for j := range value.Len() {
				values.Add(name, fmt.Sprint(value.Index(j).Interface()))
			}
			continue
		}
		if t, ok := value.Interface().(time.Time); ok {
			values.Set(name, t.UTC().Format(time.RFC3339))
			continue
		}
		values.Set(name, fmt.Sprint(value.Interface()))
	}
	return values
}
