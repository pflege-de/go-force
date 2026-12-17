package sobjects

import "testing"

func TestConvertFieldNames(t *testing.T) {
	type custom struct {
		BaseSObject
		Active  bool   `json:"active,omitempty" force:"Active__c,omitempty"`
		Plain   string // neither tag: field name is used on both sides
		Hidden  string `json:"-" force:"Hidden__c"`
		NoForce string `json:"noForce" force:"-"`
	}

	tests := []struct{ name, in, want string }{
		{"empty", "", ""},
		{"tagged, untagged and base fields", "active,Plain,Id", "Active__c,Plain,Id"},
		{"unknown and excluded fields are dropped", "nope,Hidden,noForce,,active", "Active__c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ConvertFieldNames(custom{}, tt.in); got != tt.want {
				t.Errorf("ConvertFieldNames(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
