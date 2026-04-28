package utils

import "testing"

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		name     string
		input    uint64
		expected string
	}{
		{"zero", 0, "0 B"},
		{"bytes small", 512, "512 B"},
		{"exact KB", 1024, "1.00 KB"},
		{"MB", 1536000, "1.46 MB"},
		{"GB", 1073741824, "1.00 GB"},
		{"TB", 1099511627776, "1.00 TB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatBytes(tt.input)
			if result != tt.expected {
				t.Errorf("FormatBytes(%d) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}
