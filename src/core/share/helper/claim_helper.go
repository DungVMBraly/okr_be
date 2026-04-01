package helper

// GetClaimString lấy claim theo key và trả về string.
// Nếu claim không tồn tại hoặc không phải string, trả về empty string và false.
func GetClaimString(claims map[string]interface{}, key string) (string, bool) {
	if claims == nil {
		return "", false
	}
	val, exists := claims[key]
	if !exists {
		return "", false
	}
	if str, ok := val.(string); ok {
		return str, true
	}
	return "", false
}

// GetClaimStringList lấy claim theo key và trả về []string.
// Hỗ trợ các kiểu: []string, []interface{} (chứa string), string (convert thành []string với 1 phần tử).
// Nếu claim không tồn tại hoặc không thể convert, trả về nil và false.
func GetClaimStringList(claims map[string]interface{}, key string) ([]string, bool) {
	if claims == nil {
		return nil, false
	}
	val, exists := claims[key]
	if !exists {
		return nil, false
	}

	// Nếu là []string
	if strList, ok := val.([]string); ok {
		return strList, true
	}

	// Nếu là []interface{}
	if interfaceList, ok := val.([]interface{}); ok {
		result := make([]string, 0, len(interfaceList))
		for _, item := range interfaceList {
			if str, ok := item.(string); ok {
				result = append(result, str)
			} else {
				// Nếu có phần tử không phải string, return false
				return nil, false
			}
		}
		return result, true
	}

	// Nếu là string, convert thành []string với 1 phần tử
	if str, ok := val.(string); ok {
		return []string{str}, true
	}

	return nil, false
}

// GetClaimValue tự động xử lý logic: thử lấy string trước, nếu không được thì tự động thử lấy list string.
// Trả về (value, isList, exists):
// - value: giá trị (string hoặc []string)
// - isList: true nếu là list string, false nếu là string
// - exists: true nếu claim tồn tại và có thể convert
func GetClaimValue(claims map[string]interface{}, key string) (interface{}, bool, bool) {
	if claims == nil {
		return nil, false, false
	}
	val, exists := claims[key]
	if !exists {
		return nil, false, false
	}

	// Thử lấy string trước
	if str, ok := val.(string); ok {
		return str, false, true
	}

	// Nếu không phải string, thử lấy list string
	if strList, ok := GetClaimStringList(claims, key); ok {
		return strList, true, true
	}

	// Nếu không thể convert, trả về giá trị gốc
	return val, false, true
}
