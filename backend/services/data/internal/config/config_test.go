package config

import "testing"

func TestNewRequiresDBURI(t *testing.T) {
	t.Setenv("DB_URI", "")
	if _, err := New(); err == nil {
		t.Fatal("expected error when DB_URI is empty")
	}
}

func TestNewDefaultsAddrs(t *testing.T) {
	t.Setenv("DB_URI", "mongodb://localhost:27017")
	t.Setenv("GRPC_ADDR", "")
	t.Setenv("HTTP_ADDR", "")
	cfg, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBURI != "mongodb://localhost:27017" {
		t.Fatalf("DBURI=%q", cfg.DBURI)
	}
	if cfg.GRPCAddr != ":50052" || cfg.HTTPAddr != ":8080" {
		t.Fatalf("unexpected addrs: %+v", cfg)
	}
}
