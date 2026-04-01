package utils

import (
	"encoding/json"
	"fmt"
)

// ToJSON converts an object to JSON string
func ToJSON(v interface{}) (string, error) {
	bytes, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// ToJSONPretty converts an object to pretty-printed JSON string
func ToJSONPretty(v interface{}) (string, error) {
	bytes, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// FromJSON parses JSON string to object
func FromJSON(jsonStr string, v interface{}) error {
	return json.Unmarshal([]byte(jsonStr), v)
}

// FromJSONBytes parses JSON bytes to object
func FromJSONBytes(jsonBytes []byte, v interface{}) error {
	return json.Unmarshal(jsonBytes, v)
}

// MergeJSON merges two JSON objects
func MergeJSON(json1, json2 string) (string, error) {
	var map1, map2 map[string]interface{}

	if err := FromJSON(json1, &map1); err != nil {
		return "", fmt.Errorf("invalid json1: %w", err)
	}

	if err := FromJSON(json2, &map2); err != nil {
		return "", fmt.Errorf("invalid json2: %w", err)
	}

	// Merge map2 into map1
	for k, v := range map2 {
		map1[k] = v
	}

	return ToJSON(map1)
}

// IsValidJSON checks if a string is valid JSON
func IsValidJSON(jsonStr string) bool {
	var js interface{}
	return json.Unmarshal([]byte(jsonStr), &js) == nil
}

// GetJSONField extracts a field from JSON string
func GetJSONField(jsonStr, field string) (interface{}, error) {
	var data map[string]interface{}
	if err := FromJSON(jsonStr, &data); err != nil {
		return nil, err
	}
	return data[field], nil
}
