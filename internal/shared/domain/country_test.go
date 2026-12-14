package shareddomain

import "testing"

func TestNewCountry(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		wantCode string
		wantName string
		wantErr bool
	}{
		{name: "uppercase ISO alpha-2", code: "US", wantCode: "US", wantName: "United States"},
		{name: "lowercase ISO alpha-2", code: "ng", wantCode: "NG", wantName: "Nigeria"},
		{name: "empty code", code: "", wantErr: true},
		{name: "three-letter code", code: "USA", wantErr: true},
		{name: "non-letter code", code: "U1", wantErr: true},
		{name: "unknown code", code: "ZZ", wantErr: true},
		{name: "region group", code: "EU", wantErr: true},
		{name: "non-canonical alias", code: "UK", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			country, err := NewCountry(tt.code)
			if tt.wantErr {
				if err != ErrInvalidCountry {
					t.Errorf("NewCountry() error = %v, want %v", err, ErrInvalidCountry)
				}
				if country != nil {
					t.Errorf("NewCountry() = %v, want nil", country)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewCountry() unexpected error = %v", err)
			}
			if country.Code() != tt.wantCode {
				t.Errorf("Code() = %q, want %q", country.Code(), tt.wantCode)
			}
			if country.Name() != tt.wantName {
				t.Errorf("Name() = %q, want %q", country.Name(), tt.wantName)
			}
		})
	}
}

func TestCountryIsZeroAndEquals(t *testing.T) {
	country, err := NewCountry("US")
	if err != nil {
		t.Fatalf("NewCountry() unexpected error = %v", err)
	}
	equivalent, err := NewCountry("us")
	if err != nil {
		t.Fatalf("NewCountry() unexpected error = %v", err)
	}
	different, err := NewCountry("CA")
	if err != nil {
		t.Fatalf("NewCountry() unexpected error = %v", err)
	}

	if country.IsZero() || !(&Country{}).IsZero() {
		t.Error("Country.IsZero() returned an unexpected result")
	}
	if !country.Equals(equivalent) || country.Equals(different) || !country.Equals(country) {
		t.Error("Country.Equals() returned an unexpected result")
	}

	var nilCountry *Country
	if !nilCountry.IsZero() || nilCountry.Code() != "" || nilCountry.Name() != "" ||
		nilCountry.Equals(country) || !nilCountry.Equals(nil) {
		t.Error("nil Country methods returned an unexpected result")
	}
}