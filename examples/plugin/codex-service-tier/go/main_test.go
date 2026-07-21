package main

import (
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v7/sdk/pluginapi"
)

func TestShouldSetPriorityServiceTier(t *testing.T) {
	fastEnabled.Store(true)
	fastModels.Store(defaultFastModels)

	cases := []struct {
		name     string
		toFormat string
		model    string
		want     bool
	}{
		{"gpt-5.5 codex", "codex", "gpt-5.5", true},
		{"gpt-5.6-sol codex", "codex", "gpt-5.6-sol", true},
		{"gpt-5.6-sol case-insensitive", "Codex", "GPT-5.6-SOL", true},
		{"unlisted model", "codex", "gpt-4.1", false},
		{"non-codex format", "openai", "gpt-5.6-sol", false},
	}
	for _, tc := range cases {
		got := shouldSetPriorityServiceTier(pluginapi.RequestTransformRequest{ToFormat: tc.toFormat, Model: tc.model})
		if got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}

	fastEnabled.Store(false)
	if shouldSetPriorityServiceTier(pluginapi.RequestTransformRequest{ToFormat: "codex", Model: "gpt-5.6-sol"}) {
		t.Error("fast disabled must not match")
	}
}

func TestDecodeFastConfigModels(t *testing.T) {
	cfg, err := decodeFastConfig([]byte("fast: true\nmodels:\n  - gpt-5.6-sol\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Fast || len(cfg.Models) != 1 || cfg.Models[0] != "gpt-5.6-sol" {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
	cfg2, err := decodeFastConfig([]byte("fast: true\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg2.Models) != 0 {
		t.Fatalf("expected empty models, got %+v", cfg2.Models)
	}
}

func TestSetPriorityServiceTier(t *testing.T) {
	out, ok := setPriorityServiceTier([]byte(`{"model":"gpt-5.6-sol","service_tier":"default"}`))
	if !ok {
		t.Fatal("setPriorityServiceTier failed")
	}
	want := `{"model":"gpt-5.6-sol","service_tier":"priority"}`
	if string(out) != want {
		t.Fatalf("got %s want %s", out, want)
	}
}
