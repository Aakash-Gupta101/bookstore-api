package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    Config
		wantErr string
	}{
		{
			name: "all values set",
			env: map[string]string{
				"PORT":         "9090",
				"DATABASE_URL": "postgres://u:p@localhost:5435/db",
				"JWT_SECRET":   "secret",
				"LOG_LEVEL":    "debug",
			},
			want: Config{Port: "9090", DatabaseURL: "postgres://u:p@localhost:5435/db", JWTSecret: "secret", LogLevel: "debug"},
		},
		{
			name: "defaults for port and log level",
			env: map[string]string{
				"PORT":         "",
				"DATABASE_URL": "postgres://u:p@localhost:5435/db",
				"JWT_SECRET":   "",
				"LOG_LEVEL":    "",
			},
			want: Config{Port: "8080", DatabaseURL: "postgres://u:p@localhost:5435/db", LogLevel: "info"},
		},
		{
			name: "missing database url",
			env: map[string]string{
				"PORT":         "9090",
				"DATABASE_URL": "",
				"JWT_SECRET":   "secret",
				"LOG_LEVEL":    "debug",
			},
			wantErr: "DATABASE_URL is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for key, value := range tt.env {
				t.Setenv(key, value)
			}

			got, err := Load()
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
