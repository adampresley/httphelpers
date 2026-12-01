package requests

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func assertParameterValue[T RequestTypes](t *testing.T, values []string, expected T) {
	t.Helper()

	for _, source := range []struct {
		name string
		get  func(*http.Request, string) T
	}{
		{"query", GetQuery[T]},
		{"post", GetPost[T]},
		{"path", GetPath[T]},
	} {
		t.Run(fmt.Sprintf("%s/%T/%q", source.name, expected, values), func(t *testing.T) {
			// Every other source has a conflicting value, including when the
			// selected source is missing or contains an invalid value.
			query := url.Values{"value": {"42"}}
			form := url.Values{"value": {"43"}}
			path := "44"

			if _, ok := any(expected).(bool); ok {
				query["value"] = []string{"true"}
				form["value"] = []string{"true"}
				path = "true"
			}

			switch source.name {
			case "query":
				query["value"] = values
			case "post":
				form["value"] = values
			case "path":
				path = strings.Join(values, ",")
			}

			r := httptest.NewRequest(http.MethodPost, "/?"+query.Encode(), strings.NewReader(form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.SetPathValue("value", path)

			if got := source.get(r, "value"); !reflect.DeepEqual(got, expected) {
				t.Errorf("got %#v, want %#v", got, expected)
			}
		})
	}
}

func TestGetParametersScalarTypes(t *testing.T) {
	assertParameterValue(t, []string{"hello"}, "hello")
	assertParameterValue(t, []string{"hello,world"}, "hello,world")
	assertParameterValue(t, []string{"true"}, true)
	assertParameterValue(t, []string{"false"}, false)
	assertParameterValue(t, []string{"-12"}, int(-12))
	assertParameterValue(t, []string{"-12"}, int32(-12))
	assertParameterValue(t, []string{"-12"}, int64(-12))
	assertParameterValue(t, []string{"12"}, uint(12))
	assertParameterValue(t, []string{"12"}, uint32(12))
	assertParameterValue(t, []string{"12"}, uint64(12))
	assertParameterValue(t, []string{"1.25"}, float32(1.25))
	assertParameterValue(t, []string{"1.25"}, float64(1.25))
}

func TestGetParametersSliceTypes(t *testing.T) {
	assertParameterValue(t, []string{"alpha", "", "beta"}, []string{"alpha", "", "beta"})
	assertParameterValue(t, []string{"1", "bad", "-2"}, []int{1, -2})
	assertParameterValue(t, []string{"1", "bad", "-2"}, []int32{1, -2})
	assertParameterValue(t, []string{"1", "bad", "-2"}, []int64{1, -2})
	assertParameterValue(t, []string{"1", "-2", "bad", "3"}, []uint{1, 3})
	assertParameterValue(t, []string{"1", "-2", "bad", "3"}, []uint32{1, 3})
	assertParameterValue(t, []string{"1", "-2", "bad", "3"}, []uint64{1, 3})
	assertParameterValue(t, []string{"1.25", "bad", "-2.5"}, []float32{1.25, -2.5})
	assertParameterValue(t, []string{"1.25", "bad", "-2.5"}, []float64{1.25, -2.5})
}

func TestGetParametersMissingAndInvalidValues(t *testing.T) {
	for _, values := range [][]string{nil, {""}} {
		assertParameterValue(t, values, "")
	}

	for _, values := range [][]string{nil, {""}, {"bad"}} {
		assertParameterValue(t, values, false)
		assertParameterValue(t, values, int(0))
		assertParameterValue(t, values, int32(0))
		assertParameterValue(t, values, int64(0))
		assertParameterValue(t, values, uint(0))
		assertParameterValue(t, values, uint32(0))
		assertParameterValue(t, values, uint64(0))
		assertParameterValue(t, values, float32(0))
		assertParameterValue(t, values, float64(0))
		assertParameterValue(t, values, []int{})
		assertParameterValue(t, values, []int32{})
		assertParameterValue(t, values, []int64{})
		assertParameterValue(t, values, []uint{})
		assertParameterValue(t, values, []uint32{})
		assertParameterValue(t, values, []uint64{})
		assertParameterValue(t, values, []float32{})
		assertParameterValue(t, values, []float64{})
	}

	assertParameterValue(t, nil, []string(nil))
	assertParameterValue(t, []string{"TRUEish"}, false)
}

func TestGetParametersOverflow(t *testing.T) {
	signedOverflow := "9223372036854775808"
	unsignedOverflow := "18446744073709551616"

	if strconv.IntSize == 32 {
		signedOverflow = "2147483648"
		unsignedOverflow = "4294967296"
	}

	assertParameterValue(t, []string{signedOverflow}, int(0))
	assertParameterValue(t, []string{"2147483648"}, int32(0))
	assertParameterValue(t, []string{"9223372036854775808"}, int64(0))
	assertParameterValue(t, []string{unsignedOverflow}, uint(0))
	assertParameterValue(t, []string{"4294967296"}, uint32(0))
	assertParameterValue(t, []string{"18446744073709551616"}, uint64(0))
	assertParameterValue(t, []string{"1e39"}, float32(0))
	assertParameterValue(t, []string{"1e309"}, float64(0))
	assertParameterValue(t, []string{"1", signedOverflow}, []int{1})
	assertParameterValue(t, []string{"1", "2147483648"}, []int32{1})
	assertParameterValue(t, []string{"1", "9223372036854775808"}, []int64{1})
	assertParameterValue(t, []string{"1", unsignedOverflow}, []uint{1})
	assertParameterValue(t, []string{"1", "4294967296"}, []uint32{1})
	assertParameterValue(t, []string{"1", "18446744073709551616"}, []uint64{1})
	assertParameterValue(t, []string{"1", "1e39"}, []float32{1})
	assertParameterValue(t, []string{"1", "1e309"}, []float64{1})
}

func TestGetQueryAndPostFirstValue(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/?id=1&id=2&empty=&empty=later", strings.NewReader("id=3&id=4&empty=&empty=later"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if got := GetQuery[int](r, "id"); got != 1 {
		t.Errorf("GetQuery got %d, want 1", got)
	}

	if got := GetPost[int](r, "id"); got != 3 {
		t.Errorf("GetPost got %d, want 3", got)
	}

	if got := GetQuery[string](r, "empty"); got != "" {
		t.Errorf("GetQuery got %q, want empty string", got)
	}

	if got := GetPost[string](r, "empty"); got != "" {
		t.Errorf("GetPost got %q, want empty string", got)
	}

	if got := GetQuery[[]string](r, "empty"); !reflect.DeepEqual(got, []string{"", "later"}) {
		t.Errorf("GetQuery got %#v, want empty and later", got)
	}

	if got := GetPost[[]string](r, "empty"); !reflect.DeepEqual(got, []string{"", "later"}) {
		t.Errorf("GetPost got %#v, want empty and later", got)
	}
}

func TestGetPostFormMethods(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch} {
		t.Run(method, func(t *testing.T) {
			r := httptest.NewRequest(method, "/?id=9", strings.NewReader("id=1&id=2"))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")

			for i := 0; i < 2; i++ {
				if got := GetPost[[]int](r, "id"); !reflect.DeepEqual(got, []int{1, 2}) {
					t.Errorf("got %v, want [1 2]", got)
				}
			}
		})
	}
}

func TestGetPostMultipart(t *testing.T) {
	for _, preparse := range []string{"none", "form", "multipart"} {
		t.Run(preparse, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)

			for _, value := range []string{"one", "two"} {
				if err := writer.WriteField("name", value); err != nil {
					t.Fatal(err)
				}
			}

			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}

			r := httptest.NewRequest(http.MethodPost, "/?name=query&queryOnly=yes", &body)
			r.Header.Set("Content-Type", writer.FormDataContentType())
			r.SetPathValue("name", "path")

			t.Cleanup(func() {
				if r.MultipartForm != nil {
					if err := r.MultipartForm.RemoveAll(); err != nil {
						t.Error(err)
					}
				}
			})

			switch preparse {
			case "form":
				if err := r.ParseForm(); err != nil {
					t.Fatal(err)
				}
			case "multipart":
				if err := r.ParseMultipartForm(32 << 20); err != nil {
					t.Fatal(err)
				}
			}

			if got := GetPost[[]string](r, "name"); !reflect.DeepEqual(got, []string{"one", "two"}) {
				t.Errorf("got %v, want [one two]", got)
			}

			if got := GetPost[string](r, "name"); got != "one" {
				t.Errorf("got %q, want one", got)
			}

			if got := GetPost[string](r, "queryOnly"); got != "" {
				t.Errorf("got %q from query, want empty string", got)
			}

			if got := Get[string](r, "name"); got != "query" {
				t.Errorf("Get got %q, want legacy multipart precedence (query)", got)
			}
		})
	}
}

func TestGetPostMalformedForm(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/?id=9", strings.NewReader("id=%ZZ"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.SetPathValue("id", "8")

	if got := GetPost[int](r, "id"); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
}

func TestGetQueryAndPathDoNotConsumeBody(t *testing.T) {
	body := "id=3"
	r := httptest.NewRequest(http.MethodPost, "/?id=1", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.SetPathValue("id", "2")

	if got := GetQuery[int](r, "id"); got != 1 {
		t.Errorf("GetQuery got %d, want 1", got)
	}

	if got := GetPath[int](r, "id"); got != 2 {
		t.Errorf("GetPath got %d, want 2", got)
	}

	if r.Form != nil || r.PostForm != nil {
		t.Fatal("request form was parsed")
	}

	remaining, err := io.ReadAll(r.Body)

	if err != nil || string(remaining) != body {
		t.Fatalf("request body changed: got %q, error %v", remaining, err)
	}
}

func TestGetLegacyFallback(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/?number=12&text=query&flag=true&queryonly=5", strings.NewReader("number=invalid&text=&flag=invalid&emptyflag="))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.SetPathValue("number", "34")
	r.SetPathValue("text", "path")
	r.SetPathValue("flag", "true")
	r.SetPathValue("emptyflag", "true")

	if got := Get[int](r, "number"); got != 34 {
		t.Errorf("Get numeric fallback got %d, want 34", got)
	}

	if got := Get[string](r, "text"); got != "path" {
		t.Errorf("Get empty string fallback got %q, want path", got)
	}

	if Get[bool](r, "flag") {
		t.Error("Get unexpectedly used path fallback for invalid bool")
	}

	if !Get[bool](r, "emptyflag") {
		t.Error("Get did not use path fallback for empty bool")
	}

	if got := Get[int](r, "queryonly"); got != 5 {
		t.Errorf("Get query fallback got %d, want 5", got)
	}
}

func TestGetLegacySlices(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/?id=3&id=4", strings.NewReader("id=1&id=bad&id=2"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.SetPathValue("id", "5,6")
	r.SetPathValue("pathonly", "7,8")

	if got := Get[[]string](r, "id"); got != nil {
		t.Errorf("Get parsed string slice automatically: %v", got)
	}

	if got := Get[[]int64](r, "id"); got != nil {
		t.Errorf("Get parsed numeric slice automatically: %v", got)
	}

	if got := Get[[]int](r, "id"); got == nil || len(got) != 0 {
		t.Errorf("Get got %#v, want non-nil empty slice", got)
	}

	if r.Form != nil {
		t.Fatal("Get parsed form automatically for a slice")
	}

	if err := r.ParseForm(); err != nil {
		t.Fatal(err)
	}

	if got := Get[[]int](r, "id"); !reflect.DeepEqual(got, []int{1, 2, 3, 4}) {
		t.Errorf("Get got %v, want [1 2 3 4]", got)
	}

	if got := Get[[]string](r, "pathonly"); got != nil {
		t.Errorf("Get unexpectedly used path slice: %v", got)
	}

	for _, got := range []any{Get[[]int64](r, "missing"), Get[[]uint64](r, "missing"), Get[[]float64](r, "missing")} {
		if !reflect.ValueOf(got).IsNil() {
			t.Errorf("Get got %#v, want nil slice", got)
		}
	}

	for _, got := range []any{Get[[]int](r, "missing"), Get[[]int32](r, "missing"), Get[[]uint](r, "missing"), Get[[]uint32](r, "missing"), Get[[]float32](r, "missing")} {
		if value := reflect.ValueOf(got); value.IsNil() || value.Len() != 0 {
			t.Errorf("Get got %#v, want non-nil empty slice", got)
		}
	}
}
