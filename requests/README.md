# Requests

## AuthorizationBearer

**AuthorizationBearer** returns the token portion of a Bearer authorization
header. If the header is missing or malformed, an error is returned.

```go
token, err := requests.AuthorizationBearer(r)
```

## Get

**Get** attempts to retrieve a scalar value from an HTTP request from multiple
sources. It follows the standard library's `FormValue` order of precedence:

1. URL-encoded POST, PUT, or PATCH form data
2. URL query parameters
3. Multipart form data

Strings and booleans fall back to path parameters when the form value is empty.
Numbers fall back to path parameters when the form value cannot be parsed.
Slice types use the already-parsed `r.Form` values without path fallback.

This method uses generics for the type that should be returned. It supports
the following data types: `int, int32, int64, []int, []int32, []int64, uint, uint32, uint64, []uint, []uint32, []uint64, float32, float64, []float32, []float64, string, []string, bool`.
If a scalar value is not found, its zero value is returned.

Here is a small sample:

```go
// r is *http.Request
age := requests.Get[int](r, "age")
// The scalar lookup above parses the form before retrieving a slice.
names := requests.Get[[]string](r, "names")
```

## GetQuery, GetPost, GetPath

Use these helpers when the parameter source is known. All three support the
same types as `Get`, but never fall back to another source.

- **GetQuery** reads URL query parameters without parsing the request body.
- **GetPost** reads form body fields, including URL-encoded POST, PUT, and
  PATCH submissions and multipart forms. It parses the form as needed and
  does not return query parameters or file parts.
- **GetPath** reads path parameters, such as those set by `http.ServeMux` or
  `SetPathValue`, without parsing the request body.

```go
// URL: /users/42?page=2&tag=go&tag=http
page := requests.GetQuery[int](r, "page")     // 2
tags := requests.GetQuery[[]string](r, "tag") // ["go", "http"]

// Form body: name=Alice&name=Bob
names := requests.GetPost[[]string](r, "name") // ["Alice", "Bob"]

// Route: /users/{id}
id := requests.GetPath[int](r, "id") // 42

// Route: /users/{ids}, URL: /users/10,20,30
ids := requests.GetPath[[]int](r, "ids") // [10, 20, 30]
```

Scalar types use the first query or form value and return the type's zero value
when the selected parameter is missing or invalid. Slice types use repeated
query or form values, or split a path value on commas without trimming whitespace.
Numeric slices skip invalid elements and preserve the order of valid values.
Missing string slices return `nil`, and missing or entirely invalid numeric
slices return empty, non-nil slices. An empty path value is treated as missing.
Form parsing errors are ignored; any available parsed form values are still used.

## StringListFromRequest

**StringListFromRequest** takes a delimited string from FORM or URL and
returns a split string slice of values.

```go
// Example URL: /?input=1,5,10
inputs := requests.StringListFromRequest(r, "input", ",")

// result is []string{"1", "5", "10"}
```

## IsHtmx

**IsHtmx** returns true if the request came from the HTMX library.

```go
// r is a *http.Request struct
isHTMX := requests.IsHtmx(r)
```

## Body

**Body** reads the body content from an http.Request and unmarshals it
into a struct. It attempts to determine the correct MIME type. Currently, this
supports JSON and XML.

```go
type Person struct {
   Name string
   Age int
}

// r is an http.Request
person, err := requests.Body[Person](r)
```
