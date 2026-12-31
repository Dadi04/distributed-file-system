package server

import "testing"

func TestParseConfigValid(t *testing.T) {
	args := []string{"8080", "./data", "2", "1048576", "30", "15", "60", "3", "4", "100"}
	cfg, err := ParseConfig(args)
	if err != nil {
		t.Fatalf("ParseConfig unexpected error: %v", err)
	}
	if cfg.Port != 8080 || cfg.DataDir != "./data" || cfg.R != 2 || cfg.B != 1048576 {
		t.Errorf("unexpected parsed config: %+v", cfg)
	}
	if cfg.T != 30 || cfg.X != 15 || cfg.M != 60 || cfg.K != 3 || cfg.N != 4 || cfg.C != 100 {
		t.Errorf("unexpected parsed config: %+v", cfg)
	}
}

func TestParseConfigInvalid(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"too few arguments", []string{"8080", "./data"}},
		{"too many arguments", []string{"8080", "./data", "2", "1024", "30", "15", "60", "3", "4", "100", "extra"}},
		{"port 0", []string{"0", "./data", "2", "1024", "30", "15", "60", "3", "4", "100"}},
		{"port over 65535", []string{"70000", "./data", "2", "1024", "30", "15", "60", "3", "4", "100"}},
		{"empty dir", []string{"8080", "   ", "2", "1024", "30", "15", "60", "3", "4", "100"}},
		{"R = 0", []string{"8080", "./data", "0", "1024", "30", "15", "60", "3", "4", "100"}},
		{"B negative", []string{"8080", "./data", "2", "-5", "30", "15", "60", "3", "4", "100"}},
		{"t not an int", []string{"8080", "./data", "2", "1024", "abc", "15", "60", "3", "4", "100"}},
		{"c = 0", []string{"8080", "./data", "2", "1024", "30", "15", "60", "3", "4", "0"}},
	}

	for _, tc := range tests {
		_, err := ParseConfig(tc.args)
		if err == nil {
			t.Errorf("test case %q: expected error, got nil", tc.name)
		}
	}
}
