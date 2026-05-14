package hexbin

import "testing"

func TestConvertAnnotations(t *testing.T) {
	// convertAnnotations scans s for (hex) and (bin) tokens and replaces
	// each token together with the word immediately before it with the
	// decimal representation of that word parsed in base 16 or 2.
	// Words are defined as whitespace-separated tokens.
	// If the word before the annotation is not a valid number in the
	// given base, both the word and the annotation are left unchanged.
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"1. hex mid-sentence", "1E (hex) files were added", "30 files were added"},
		{"2. bin mid-sentence", "It has been 100 (bin) years since you arrived", "It has been 4 years since you arrived"},
		{"3. not valid bin", "Ade is 22 (bin) years old", "Ade is 22 (bin) years old"},
		{"4. not valid hex", "He has a very good rate of GH (hex)", "He has a very good rate of GH (hex)"},
		{"5. not valid hex and bin", "With such weight of 4AY (hex) he can carry 013 (bin) pounds", "With such weight of 4AY (hex) he can carry 013 (bin) pounds"},
		{"6. hex-bin", "Prove that 1E (hex) plus 100 (bin) is not 34", "Prove that 30 plus 4 is not 34"},
		{"7. hex-bin", "If life gives you 40 (bin) add it to your 1E (hex)", "If life gives you 40 (bin) add it to your 30"},
		// TODO: add at least 5 more cases
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convertAnnotations(tt.input)
			if got != tt.want {
				t.Errorf("%q -- got %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}
