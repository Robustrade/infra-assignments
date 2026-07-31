package model

import "testing"

func TestConfig_Validate(t *testing.T) {
	cases := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: Config{
				ID: "cfg_1", Host: "localhost", Port: 8080,
				AppName: "config-service", LogLevel: "INFO",
			},
			wantErr: false,
		},
		{
			name:    "missing id",
			cfg:     Config{Host: "localhost", Port: 8080, AppName: "svc", LogLevel: "INFO"},
			wantErr: true,
		},
		{
			name:    "invalid port",
			cfg:     Config{ID: "cfg_1", Host: "localhost", Port: 70000, AppName: "svc", LogLevel: "INFO"},
			wantErr: true,
		},
		{
			name:    "invalid log level",
			cfg:     Config{ID: "cfg_1", Host: "localhost", Port: 8080, AppName: "svc", LogLevel: "VERBOSE"},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := tc.cfg.Validate()
			gotErr := len(errs) > 0
			if gotErr != tc.wantErr {
				t.Fatalf("Validate() errs=%v, wantErr=%v", errs, tc.wantErr)
			}
		})
	}
}
