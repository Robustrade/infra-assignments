package domain

import "testing"

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		cfg     Config
		wantErr error
	}{
		{"valid", Config{ID: "cfg_1", Host: "localhost", Port: 8080, AppName: "svc", LogLevel: "info"}, nil},
		{"empty id", Config{ID: "", Host: "localhost", Port: 8080, AppName: "svc", LogLevel: "INFO"}, ErrInvalidID},
		{"empty host", Config{ID: "cfg_1", Host: "", Port: 8080, AppName: "svc", LogLevel: "INFO"}, ErrInvalidHost},
		{"port zero", Config{ID: "cfg_1", Host: "localhost", Port: 0, AppName: "svc", LogLevel: "INFO"}, ErrInvalidPort},
		{"port too big", Config{ID: "cfg_1", Host: "localhost", Port: 70000, AppName: "svc", LogLevel: "INFO"}, ErrInvalidPort},
		{"empty app_name", Config{ID: "cfg_1", Host: "localhost", Port: 8080, AppName: "", LogLevel: "INFO"}, ErrInvalidAppName},
		{"bad log level", Config{ID: "cfg_1", Host: "localhost", Port: 8080, AppName: "svc", LogLevel: "VERBOSE"}, ErrInvalidLogLevel},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if err != tc.wantErr {
				t.Fatalf("Validate() error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestValidate_NormalizesLogLevel(t *testing.T) {
	cfg := Config{ID: "cfg_1", Host: "localhost", Port: 8080, AppName: "svc", LogLevel: "debug"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.LogLevel != "DEBUG" {
		t.Fatalf("expected normalized log level DEBUG, got %q", cfg.LogLevel)
	}
}
