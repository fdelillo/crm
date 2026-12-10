package httpx

import "testing"

// T-004-B102 (plan 9.1): a repeated member at any depth, however its case, and an unknown field are refused.
func TestDecodeStrict(t *testing.T) {
	type body struct {
		Name  string `json:"name"`
		Inner *struct {
			N int `json:"n"`
		} `json:"inner"`
	}
	for _, tc := range []struct {
		name, in string
		ok       bool
	}{
		{"plain", `{"name":"a","inner":{"n":1}}`, true},
		{"repeated", `{"name":"a","name":"b"}`, false},
		{"repeated with other case", `{"name":"a","NAME":"b"}`, false},
		{"repeated nested", `{"inner":{"n":1,"n":2}}`, false},
		{"unknown", `{"other":1}`, false},
	} {
		var b body
		if err := DecodeStrict([]byte(tc.in), &b); (err == nil) != tc.ok {
			t.Errorf("%s: err = %v, want ok=%v", tc.name, err, tc.ok)
		}
	}
}
