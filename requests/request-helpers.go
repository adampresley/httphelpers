package requests

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
)

/*
AuthorizationBearer returns the token portion of a Bearer authorization header.
If the header is missing or malformed, an error is returned.
*/
func AuthorizationBearer(r *http.Request) (string, error) {
	authHeader := r.Header.Get("Authorization")
	bearerParts := strings.Fields(authHeader)

	if len(bearerParts) != 2 || strings.ToLower(bearerParts[0]) != "bearer" {
		return "", fmt.Errorf("invalid bearer authorization header")
	}

	return bearerParts[1], nil
}

/*
Body reads the body content from an http.Request. It attempts to
determine the content type and parse the body accordingly. If the type
is unknown, it returns an error.
*/
func Body[T any](r *http.Request) (T, error) {
	var (
		err    error
		b      []byte
		result T
	)

	if b, err = io.ReadAll(r.Body); err != nil {
		return result, fmt.Errorf("error reading request body: %w", err)
	}

	switch r.Header.Get("Content-Type") {
	case "application/json":
		if err = json.Unmarshal(b, &result); err != nil {
			return result, fmt.Errorf("error unmarshaling body to destination: %w, contents: %s", err, string(b))
		}

	case "application/xml":
		if err = xml.Unmarshal(b, &result); err != nil {
			return result, fmt.Errorf("error unmarshaling body to destination: %w, contents: %s", err, string(b))
		}

	default:
		return result, fmt.Errorf("unsupported content type: %s", r.Header.Get("Content-Type"))
	}

	return result, nil
}

func Bytes(r *http.Request) ([]byte, error) {
	var (
		err error
		b   []byte
	)

	if b, err = io.ReadAll(r.Body); err != nil {
		return b, fmt.Errorf("error reading request body: %w", err)
	}

	return b, nil
}

/*
Get retrieves a value from the request's form, query, or path parameters.
Scalar types use FormValue and fall back to PathValue. Slice types use
the already-parsed form values without falling back to path parameters.
It supports the following types:

  - string, []string
  - bool
  - int, int32, int64, uint, uint32, uint64, []int, []int32, []int64, []uint, []uint32, []uint64
  - float32, float64, []float32, []float64
*/
func Get[T RequestTypes](r *http.Request, name string) T {
	// Preserve the original slice behavior: only use already-parsed form values.
	if isSliceType[T]() {
		return convertRequestValue[T](r.Form[name], "", true)
	}

	return convertRequestValue[T]([]string{r.FormValue(name)}, r.PathValue(name), true)
}

// GetQuery retrieves a typed value exclusively from URL query parameters.
// Slice types use repeated parameters. Missing or invalid scalars return a zero value.
func GetQuery[T RequestTypes](r *http.Request, name string) T {
	return convertRequestValue[T](r.URL.Query()[name], "", false)
}

// GetPost retrieves a typed value exclusively from form body parameters.
// It parses URL-encoded and multipart forms as needed, ignoring parsing errors.
// Slice types use repeated parameters. Missing or invalid scalars return a zero value.
func GetPost[T RequestTypes](r *http.Request, name string) T {
	if r.MultipartForm == nil {
		// Match net/http's default multipart memory limit.
		_ = r.ParseMultipartForm(32 << 20)
	}

	return convertRequestValue[T](r.PostForm[name], "", false)
}

// GetPath retrieves a typed value exclusively from a path parameter.
// Slice types split the path value on commas. Missing or invalid scalars return a zero value.
func GetPath[T RequestTypes](r *http.Request, name string) T {
	value := r.PathValue(name)

	if value == "" {
		return convertRequestValue[T](nil, "", false)
	}

	if isSliceType[T]() {
		return convertRequestValue[T](strings.Split(value, ","), "", false)
	}

	return convertRequestValue[T]([]string{value}, "", false)
}

/*
IsHtmx returns true if the request came from the Htmx library.
*/
func IsHtmx(r *http.Request) bool {
	return r.Header.Get("Hx-Request") != ""
}

/*
StringListFromRequest returns a string slice from a delimited string on
form or query param.
*/
func StringListFromRequest(r *http.Request, name, seperator string) []string {
	var (
		value []string
	)

	values := r.FormValue(name)
	value = strings.Split(values, seperator)
	return value
}
