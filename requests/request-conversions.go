package requests

import "strconv"

func isSliceType[T RequestTypes]() bool {
	var zero T

	switch any(zero).(type) {
	case []string, []int, []int32, []int64, []uint, []uint32, []uint64, []float32, []float64:
		return true
	default:
		return false
	}
}

// convertRequestValue converts raw values without inspecting the request.
// Legacy mode preserves Get's 64-bit parsing of int and uint and its nil wide numeric slices.
func convertRequestValue[T RequestTypes](values []string, fallback string, legacy bool) T {
	var (
		zero  T
		value string
	)

	if len(values) > 0 {
		value = values[0]
	}

	intSize := strconv.IntSize

	if legacy {
		intSize = 64
	}

	switch any(zero).(type) {
	case string:
		if value == "" {
			value = fallback
		}

		return any(value).(T)

	case []string:
		return any(values).(T)

	case bool:
		if value == "" {
			value = fallback
		}

		result, _ := strconv.ParseBool(value)
		return any(result).(T)

	case int:
		return any(int(parseNumber(value, fallback, intSize, parseInt))).(T)
	case int32:
		return any(int32(parseNumber(value, fallback, 32, parseInt))).(T)
	case int64:
		return any(parseNumber(value, fallback, 64, parseInt)).(T)
	case uint:
		return any(uint(parseNumber(value, fallback, intSize, parseUint))).(T)
	case uint32:
		return any(uint32(parseNumber(value, fallback, 32, parseUint))).(T)
	case uint64:
		return any(parseNumber(value, fallback, 64, parseUint)).(T)
	case float32:
		return any(float32(parseNumber(value, fallback, 32, strconv.ParseFloat))).(T)
	case float64:
		return any(parseNumber(value, fallback, 64, strconv.ParseFloat)).(T)

	case []int:
		return any(parseNumberSlice[int](values, intSize, parseInt, false)).(T)
	case []int32:
		return any(parseNumberSlice[int32](values, 32, parseInt, false)).(T)
	case []int64:
		return any(parseNumberSlice[int64](values, 64, parseInt, legacy)).(T)
	case []uint:
		return any(parseNumberSlice[uint](values, intSize, parseUint, false)).(T)
	case []uint32:
		return any(parseNumberSlice[uint32](values, 32, parseUint, false)).(T)
	case []uint64:
		return any(parseNumberSlice[uint64](values, 64, parseUint, legacy)).(T)
	case []float32:
		return any(parseNumberSlice[float32](values, 32, strconv.ParseFloat, false)).(T)
	case []float64:
		return any(parseNumberSlice[float64](values, 64, strconv.ParseFloat, legacy)).(T)
	default:
		return zero
	}
}

type number interface {
	int | int32 | int64 | uint | uint32 | uint64 | float32 | float64
}

func parseInt(value string, size int) (int64, error) {
	return strconv.ParseInt(value, 10, size)
}

func parseUint(value string, size int) (uint64, error) {
	return strconv.ParseUint(value, 10, size)
}

func parseNumber[N number](value, fallback string, size int, parse func(string, int) (N, error)) N {
	if result, err := parse(value, size); err == nil {
		return result
	}

	if result, err := parse(fallback, size); err == nil {
		return result
	}

	return 0
}

func parseNumberSlice[T number, N number](values []string, size int, parse func(string, int) (N, error), nilWhenEmpty bool) []T {
	var result []T

	if !nilWhenEmpty {
		result = []T{}
	}

	for _, value := range values {
		if parsed, err := parse(value, size); err == nil {
			result = append(result, T(parsed))
		}
	}

	return result
}
