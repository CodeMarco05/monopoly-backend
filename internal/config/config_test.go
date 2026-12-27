package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		dataDir string
		dbPath  string
		want    string
	}{
		{name: "defaults", want: "data/monopoly.db"},
		{name: "data dir", dataDir: "/var/lib/app", want: "/var/lib/app/monopoly.db"},
		{name: "database path wins", dataDir: "/var/lib/app", dbPath: "/tmp/x.db", want: "/tmp/x.db"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DATA_DIR", tt.dataDir)
			t.Setenv("DATABASE_PATH", tt.dbPath)

			if got := Load().DatabasePath; got != tt.want {
				t.Errorf("DatabasePath = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadAddr(t *testing.T) {
	for _, tt := range []struct{ host, port, want string }{
		{want: ":8080"},
		{port: "9000", want: ":9000"},
		{host: "127.0.0.1", port: "9000", want: "127.0.0.1:9000"},
	} {
		t.Setenv("HOST", tt.host)
		t.Setenv("PORT", tt.port)
		if got := Load().Addr; got != tt.want {
			t.Errorf("Addr = %q, want %q", got, tt.want)
		}
	}
}
