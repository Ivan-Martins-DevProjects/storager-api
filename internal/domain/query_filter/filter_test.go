package queryfilter

import "testing"

func TestParseValueDateAcceptsCommonLayouts(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "dd-mm-yyyy", input: "26-06-2000", want: "2000-06-26"},
		{name: "dd/mm/yyyy", input: "26/06/2000", want: "2000-06-26"},
		{name: "iso yyyy-mm-dd", input: "2000-06-26", want: "2000-06-26"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseValue(tt.input, DateType)
			if err != nil {
				t.Fatalf("parseValue(%q, DateType) retornou erro: %v", tt.input, err)
			}

			if got != tt.want {
				t.Errorf("parseValue(%q, DateType) = %v, quer %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseValueDateRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"26-06-2000 12:00", "2000/06/26", "31-02-2000", ""} {
		t.Run(input, func(t *testing.T) {
			if _, err := parseValue(input, DateType); err == nil {
				t.Errorf("parseValue(%q, DateType) deveria retornar erro", input)
			}
		})
	}
}
