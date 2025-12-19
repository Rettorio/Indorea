package main

import (
	"encoding/json"
	"reflect"
	"rettorio/indorea/internal/db"
	"testing"
)

func TestPersonJSONMarshalUnmarshal(t *testing.T) {
	// 2.931094803160483,97.48458404258515,23773
	original := db.MetaArea{
		Lat:  2.931094803160483,
		Long: 97.48458404258515,
		Post: "23773",
	}

	// Marshal
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	// Unmarshal
	var decoded db.MetaArea
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	// Compare
	if !reflect.DeepEqual(original, decoded) {
		t.Errorf("expected %+v, got %+v", original, decoded)
	}
}
