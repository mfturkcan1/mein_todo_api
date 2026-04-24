package util

import (
	"encoding/json"
)

func MapToStruct[A any](dict map[string]interface{}) (*A, error) {
	jsonBody, err := json.Marshal(dict)
	if err != nil {
		return nil, err
	}

	var a A
	if err := json.Unmarshal(jsonBody, &a); err != nil {
		return nil, err
	}

	return &a, nil
}
