package address

import "testing"

func TestFormat(t *testing.T) {
	got := Format(Tile{Column: 42, Row: 1200})
	want := "GW-000042-001200"
	if got != want {
		t.Fatalf("Format() = %q, want %q", got, want)
	}
}

func TestParse(t *testing.T) {
	tests := map[string]Tile{
		"GW-000042-001200": {Column: 42, Row: 1200},
		"42, 1200":         {Column: 42, Row: 1200},
		"x=42 y=1200":      {Column: 42, Row: 1200},
	}

	for input, want := range tests {
		got, err := Parse(input)
		if err != nil {
			t.Fatalf("Parse(%q) returned error: %v", input, err)
		}
		if got != want {
			t.Fatalf("Parse(%q) = %+v, want %+v", input, got, want)
		}
	}
}

func TestParseInvalid(t *testing.T) {
	for _, input := range []string{"", "GW", "10", "10 20 30"} {
		if _, err := Parse(input); err == nil {
			t.Fatalf("Parse(%q) returned nil error", input)
		}
	}
}

func TestValidate(t *testing.T) {
	if err := Validate(Tile{Column: 99, Row: 49}, 100, 50); err != nil {
		t.Fatalf("Validate() returned error: %v", err)
	}

	if err := Validate(Tile{Column: 100, Row: 49}, 100, 50); err == nil {
		t.Fatal("Validate() returned nil error for out-of-bounds column")
	}
}

func TestClamp(t *testing.T) {
	got := Clamp(Tile{Column: -5, Row: 80}, 100, 50)
	want := Tile{Column: 0, Row: 49}
	if got != want {
		t.Fatalf("Clamp() = %+v, want %+v", got, want)
	}
}
