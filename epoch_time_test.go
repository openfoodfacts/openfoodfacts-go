// Copyright © 2019 OpenFoodFacts. All rights reserved.
// Use of this source code is governed by the MIT license which can be found in the LICENSE.txt file.

package openfoodfacts

import (
	"encoding/json"
	"testing"
)

func TestEpochTimeJSONRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "unset", input: "null"},
		{name: "before nanosecond range", input: "-11676096000"},
		{name: "before epoch", input: "-1"},
		{name: "epoch", input: "0"},
		{name: "product timestamp", input: "1457680652"},
		{name: "after nanosecond range", input: "10413792000"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var timestamp EpochTime
			if err := json.Unmarshal([]byte(test.input), &timestamp); err != nil {
				t.Fatal(err)
			}

			for _, value := range []interface{}{timestamp, &timestamp} {
				encoded, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				if string(encoded) != test.input {
					t.Errorf("round trip for %T = %s, want %s", value, encoded, test.input)
				}
			}
		})
	}
}

func TestProductTimestampJSONRoundTrip(t *testing.T) {
	const input = `{"code":"3017620422003","created_t":1457680652,"last_image_t":1793573243,"last_modified_t":1796071156}`
	var product Product
	if err := json.Unmarshal([]byte(input), &product); err != nil {
		t.Fatal(err)
	}

	encoded, err := json.Marshal(product)
	if err != nil {
		t.Fatal(err)
	}
	var timestamps struct {
		Created      int64 `json:"created_t"`
		LastImage    int64 `json:"last_image_t"`
		LastModified int64 `json:"last_modified_t"`
	}
	if err := json.Unmarshal(encoded, &timestamps); err != nil {
		t.Fatal(err)
	}
	if timestamps.Created != 1457680652 || timestamps.LastImage != 1793573243 || timestamps.LastModified != 1796071156 {
		t.Errorf("product timestamps changed after encoding: %+v", timestamps)
	}
}
