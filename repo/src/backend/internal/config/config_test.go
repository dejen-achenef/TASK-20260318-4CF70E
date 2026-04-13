package config

import "testing"

func TestValidate_AllowsDevDefaults(t *testing.T) {
	cfg := Config{
		AppEnv:      "dev",
		FieldEncKey: "change-me-32-byte-encryption-key!!",
		IndexPepper: "change-me-index-pepper",
		TokenPepper: "change-me-token-pepper",
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected dev defaults to pass, got %v", err)
	}
}

func TestValidate_RejectsWeakSecretsInProd(t *testing.T) {
	cfg := Config{
		AppEnv:      "prod",
		FieldEncKey: "change-me-32-byte-encryption-key!!",
		IndexPepper: "change-me-index-pepper",
		TokenPepper: "change-me-token-pepper",
	}
	if err := cfg.Validate(); err == nil {
		t.Fatalf("expected weak prod secrets to fail validation")
	}
}
