package types

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestUUIDArray_ValueScanRoundTrip(t *testing.T) {
	original := UUIDArray{uuid.New(), uuid.New(), uuid.New()}

	encoded, err := original.Value()
	if err != nil {
		t.Fatalf("Value() error: %v", err)
	}

	var decoded UUIDArray
	if err := decoded.Scan(encoded); err != nil {
		t.Fatalf("Scan() error: %v", err)
	}

	if len(decoded) != len(original) {
		t.Fatalf("length changed across the round trip: got %d, want %d", len(decoded), len(original))
	}
	for i := range original {
		if decoded[i] != original[i] {
			t.Errorf("index %d = %s, want %s", i, decoded[i], original[i])
		}
	}
}

func TestUUIDArray_Value(t *testing.T) {
	first := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	second := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	tests := []struct {
		name  string
		input UUIDArray
		want  string
	}{
		{
			// The column is NOT NULL on several tables, so an empty array has to
			// encode as "{}" rather than "" or NULL.
			name:  "empty array becomes empty braces",
			input: UUIDArray{},
			want:  "{}",
		},
		{
			name:  "nil behaves like empty",
			input: nil,
			want:  "{}",
		},
		{
			name:  "a single element is quoted",
			input: UUIDArray{first},
			want:  `{"11111111-1111-1111-1111-111111111111"}`,
		},
		{
			name:  "several elements are comma separated and keep their order",
			input: UUIDArray{first, second},
			want:  `{"11111111-1111-1111-1111-111111111111","22222222-2222-2222-2222-222222222222"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.input.Value()
			if err != nil {
				t.Fatalf("Value() error: %v", err)
			}
			if got != tc.want {
				t.Errorf("Value() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestUUIDArray_ScanValid(t *testing.T) {
	first := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	second := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	tests := []struct {
		name  string
		input interface{}
		want  UUIDArray
	}{
		{
			name:  "[]byte input",
			input: []byte(`{"11111111-1111-1111-1111-111111111111"}`),
			want:  UUIDArray{first},
		},
		{
			name:  "string input",
			input: `{"11111111-1111-1111-1111-111111111111"}`,
			want:  UUIDArray{first},
		},
		{
			name:  "unquoted elements",
			input: `{11111111-1111-1111-1111-111111111111,22222222-2222-2222-2222-222222222222}`,
			want:  UUIDArray{first, second},
		},
		{
			name:  "spaces after the comma are trimmed",
			input: `{"11111111-1111-1111-1111-111111111111", "22222222-2222-2222-2222-222222222222"}`,
			want:  UUIDArray{first, second},
		},
		{
			name:  "empty array becomes an empty slice, not nil",
			input: "{}",
			want:  UUIDArray{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got UUIDArray
			if err := got.Scan(tc.input); err != nil {
				t.Fatalf("Scan() error: %v", err)
			}

			if got == nil {
				t.Fatal("Scan() produced nil, want a non-nil slice")
			}
			if len(got) != len(tc.want) {
				t.Fatalf("length = %d, want %d (got %v)", len(got), len(tc.want), got)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Errorf("index %d = %s, want %s", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestUUIDArray_ScanInvalid(t *testing.T) {
	tests := []struct {
		name        string
		input       interface{}
		wantErrPart string
	}{
		{
			name:        "unsupported type",
			input:       12345,
			wantErrPart: "unsupport data type",
		},
		{
			// Known gap: a NULL column arrives as nil and errors instead of
			// scanning into an empty slice.
			name:        "nil is not a recognized type",
			input:       nil,
			wantErrPart: "unsupport data type",
		},
		{
			name:        "a malformed uuid is rejected",
			input:       `{"not-a-uuid"}`,
			wantErrPart: "Invalid UUID",
		},
		{
			name:        "one malformed uuid aborts the whole array",
			input:       `{"11111111-1111-1111-1111-111111111111","broken"}`,
			wantErrPart: "Invalid UUID",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got UUIDArray
			err := got.Scan(tc.input)
			if err == nil {
				t.Fatalf("Scan(%v) succeeded, want an error", tc.input)
			}
			if !strings.Contains(err.Error(), tc.wantErrPart) {
				t.Errorf("error = %q, want it to contain %q", err.Error(), tc.wantErrPart)
			}
		})
	}
}

func TestUUIDArray_GormDataType(t *testing.T) {
	if got := (UUIDArray{}).GormDataType(); got != "uuid[]" {
		t.Errorf("GormDataType() = %q, want %q", got, "uuid[]")
	}
}
