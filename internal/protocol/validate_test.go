package protocol

import "testing"

func TestIsValidPath(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"/", true},
		{"/a.txt", true},
		{"/dir_1/sub-2/file.tar.gz", true},
		{"", false},        // empty string
		{"a.txt", false},   // does not start with '/'
		{"/a/", false},     // ending with '/'
		{"/a//b", false},   // empty segment
		{"/.", false},      // segment name "."
		{"/a/../b", false}, // segment name ".."
		{"/a b", false},    // whitespace
		{"/file_š", false}, // non-ASCII char
	}

	for _, tc := range tests {
		got := IsValidPath(tc.input)
		if got != tc.want {
			t.Errorf("IsValidPath(%q) = %v; want %v", tc.input, got, tc.want)
		}
	}
}

func TestIsValidID(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"k31", true},
		{"b17", true},
		{"abc09", true},
		{"", false},     // empty string
		{"K31", false},  // uppercase forbidden
		{"b_17", false}, // '_' forbidden
	}

	for _, tc := range tests {
		got := IsValidID(tc.input)
		if got != tc.want {
			t.Errorf("IsValidID(%q) = %v; want %v", tc.input, got, tc.want)
		}
	}
}

func TestIsValidSHA256(t *testing.T) {
	valid := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824" // hello
	upper := "2CF24DBA5FB0A30E26E83B2AC5B9E29E1B161E5C1FA7425E73043362938B9824"

	tests := []struct {
		input string
		want  bool
	}{
		{valid, true},
		{"", false},          // empty string
		{upper, false},       // uppercase forbidden
		{valid[:63], false},  // too short (shorter than 64 chars)
		{valid + "0", false}, // too long (longer than 64 chars)
	}

	for _, tc := range tests {
		got := IsValidSHA256(tc.input)
		if got != tc.want {
			t.Errorf("IsValidSHA256(%q) = %v; want %v", tc.input, got, tc.want)
		}
	}
}

func TestIsValidAddress(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"10.0.0.2:4001", true},
		{"localhost:8080", true},
		{"[::1]:4001", true},
		{"", false},                            // empty string
		{"localhost", false},                   // no port
		{":4001", false},                       // no ip address
		{"localhost:0", false},                 // port smaller than 1
		{"localhost:70000", false},             // port bigger than 65535
		{"10.0.0.2:4001,10.0.0.3:4001", false}, // double address
		{"10.0.0.2: 4001", false},              // whitespace
	}

	for _, tc := range tests {
		got := IsValidAddress(tc.input)
		if got != tc.want {
			t.Errorf("IsValidAddress(%q) = %v; want %v", tc.input, got, tc.want)
		}
	}
}
