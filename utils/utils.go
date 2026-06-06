package utils

func SafeToString(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func SafeToUint(v interface{}) uint {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case float64:
		if val < 0 {
			return 0
		}
		return uint(val)
	case float32:
		if val < 0 {
			return 0
		}
		return uint(val)
	case int:
		if val < 0 {
			return 0
		}
		return uint(val)
	case int64:
		if val < 0 {
			return 0
		}
		return uint(val)
	case uint:
		return val
	case uint64:
		return uint(val)
	default:
		return 0
	}
}
