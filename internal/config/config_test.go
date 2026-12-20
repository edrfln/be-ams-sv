package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		wantPort string
		wantTLS  bool
		wantErr  bool
	}{
		{name: "defaults", env: map[string]string{"DB_PASSWORD": "x"}, wantPort: "8080"},
		{name: "APP_PORT", env: map[string]string{"DB_PASSWORD": "x", "APP_PORT": "9000"}, wantPort: "9000"},
		{name: "PORT wins over APP_PORT", env: map[string]string{"DB_PASSWORD": "x", "APP_PORT": "9000", "PORT": "10000"}, wantPort: "10000"},
		{name: "TLS on", env: map[string]string{"DB_PASSWORD": "x", "DB_TLS": "true"}, wantPort: "8080", wantTLS: true},
		{name: "invalid TLS value", env: map[string]string{"DB_PASSWORD": "x", "DB_TLS": "yes please"}, wantErr: true},
		{name: "missing password", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range []string{"PORT", "APP_PORT", "DB_PASSWORD", "DB_TLS"} {
				t.Setenv(key, tt.env[key])
			}
			cfg, err := Load()
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if cfg.AppPort != tt.wantPort || cfg.DBTLS != tt.wantTLS {
				t.Errorf("port = %q, TLS = %v; want %q, %v", cfg.AppPort, cfg.DBTLS, tt.wantPort, tt.wantTLS)
			}
		})
	}
}
