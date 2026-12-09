package shareddomain

import "testing"

func Test_NewPhoneNumber(t *testing.T) {
	tests := []struct {
		name       string
		code       string
		number     string
		wantCode   string
		wantNumber string
		wantValue  string
		wantErr    bool
	}{
		{
			name:       "valid Nigerian number",
			code:       "234",
			number:     "8012345678",
			wantCode:   "234",
			wantNumber: "8012345678",
			wantValue:  "+2348012345678",
		},
		{
			name:       "code with plus",
			code:       "+234",
			number:     "8012345678",
			wantCode:   "234",
			wantNumber: "8012345678",
			wantValue:  "+2348012345678",
		},
		{
			name:       "number with separators",
			code:       "+234",
			number:     "801 234 5678",
			wantCode:   "234",
			wantNumber: "8012345678",
			wantValue:  "+2348012345678",
		},
		{
			name:       "surrounding whitespace",
			code:       " 234 ",
			number:     " 8012345678 ",
			wantCode:   "234",
			wantNumber: "8012345678",
			wantValue:  "+2348012345678",
		},
		{
			name:       "single digit country code at minimum length",
			code:       "1",
			number:     "2345678",
			wantCode:   "1",
			wantNumber: "2345678",
			wantValue:  "+12345678",
		},
		{
			name:       "maximum total length",
			code:       "123",
			number:     "123456789012",
			wantCode:   "123",
			wantNumber: "123456789012",
			wantValue:  "+123123456789012",
		},
		{name: "empty code", code: "", number: "8012345678", wantErr: true},
		{name: "empty number", code: "234", number: "", wantErr: true},
		{name: "code starting with zero", code: "0234", number: "8012345678", wantErr: true},
		{name: "code in letters", code: "ABC", number: "8012345678", wantErr: true},
		{name: "code too long", code: "1234", number: "8012345678", wantErr: true},
		{name: "number in letters", code: "234", number: "80123abc78", wantErr: true},
		{name: "number too short", code: "234", number: "123", wantErr: true},
		{name: "total number too short", code: "1", number: "234567", wantErr: true},
		{name: "total number too long", code: "123", number: "1234567890123", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			phone, err := NewPhoneNumber(tt.code, tt.number)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("NewPhoneNumber() error = nil, wantErr %v", tt.wantErr)
				}
				if phone != nil {
					t.Errorf("NewPhoneNumber() = %v, want nil", phone)
				}
				if err != ErrInvalidPhoneNumber {
					t.Errorf("NewPhoneNumber() error = %v, want %v", err, ErrInvalidPhoneNumber)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewPhoneNumber() unexpected error = %v", err)
			}
			if phone == nil {
				t.Fatal("NewPhoneNumber() = nil, want valid phone")
			}
			if phone.CountryCode() != tt.wantCode {
				t.Errorf("CountryCode() = %q, want %q", phone.CountryCode(), tt.wantCode)
			}
			if phone.Number() != tt.wantNumber {
				t.Errorf("Number() = %q, want %q", phone.Number(), tt.wantNumber)
			}
			if phone.Value() != tt.wantValue {
				t.Errorf("Value() = %q, want %q", phone.Value(), tt.wantValue)
			}
		})
	}
}

func Test_PhoneNumber_IsZeroAndEquals(t *testing.T) {
	t.Parallel()

	var nilPhone *PhoneNumber
	if !nilPhone.IsZero() {
		t.Error("nil PhoneNumber should be zero")
	}
	if nilPhone.Value() != "" {
		t.Errorf("nil PhoneNumber Value() = %q, want empty", nilPhone.Value())
	}
	if nilPhone.CountryCode() != "" || nilPhone.Number() != "" {
		t.Error("nil PhoneNumber parts should be empty")
	}
	if !(&PhoneNumber{}).IsZero() {
		t.Error("zero-value PhoneNumber should be zero")
	}

	a, err := NewPhoneNumber("234", "8012345678")
	if err != nil {
		t.Fatalf("NewPhoneNumber() unexpected error = %v", err)
	}
	b, err := NewPhoneNumber("+234", "801 234 5678")
	if err != nil {
		t.Fatalf("NewPhoneNumber() unexpected error = %v", err)
	}
	c, err := NewPhoneNumber("1", "4155551234")
	if err != nil {
		t.Fatalf("NewPhoneNumber() unexpected error = %v", err)
	}

	if a.IsZero() {
		t.Error("PhoneNumber.IsZero() = true, want false")
	}
	if !a.Equals(b) {
		t.Error("expected equivalent numbers to be equal")
	}
	if a.Equals(c) {
		t.Error("expected different numbers not to be equal")
	}
	if !a.Equals(a) {
		t.Error("expected a number to equal itself")
	}
	if nilPhone.Equals(a) {
		t.Error("nil PhoneNumber should not equal a value")
	}
	if a.Equals(nil) {
		t.Error("PhoneNumber should not equal nil")
	}
}

func Test_PhoneNumber_String(t *testing.T) {
	t.Parallel()

	phone, err := NewPhoneNumber("234", "8012345678")
	if err != nil {
		t.Fatalf("NewPhoneNumber() unexpected error = %v", err)
	}

	if got, want := phone.String(), "+2348012345678"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
