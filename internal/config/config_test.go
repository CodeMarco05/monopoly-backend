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
