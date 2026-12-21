package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeploymentRequiresTLSAndAccount(t *testing.T) {
	env := map[string]string{"ONELEFT_ORIGIN": "https://library.example.org", "ONELEFT_ACCOUNT": "https://account.example.org",
		"ONELEFT_ISSUER": "https://id.example.org/auth/v1", "ONELEFT_GROUP": "oneleft", "ONELEFT_CLIENT_ID": "id", "ONELEFT_CLIENT_SECRET": "secret", "ONELEFT_KEY": strings.Repeat("ab", 32)}
	get := func(k string) string { return env[k] }
	cfg, addr, err := configuration("", get)
	if err != nil || addr != ":3477" || cfg.DB != "/data/oneleft.db" {
		t.Fatal("hosted configuration")
	}
	for key, original := range env {
		env[key] = ""
		if _, _, err := configuration("", get); err == nil {
			t.Error("missing", key)
		}
		if strings.HasPrefix(original, "https:") {
			for _, unsafe := range []string{"http://127.0.0.1:9000", "http://id.example.org", "https://user@id.example.org", original + "?x", original + "/"} {
				env[key] = unsafe
				if _, _, err := configuration("", get); err == nil {
					t.Error("invalid", key, unsafe)
				}
			}
		}
		env[key] = original
	}
}

func TestFileIsPrivateAndLoopbackOnly(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	for _, origin := range []string{"https://library.example.org", "http://0.0.0.0:3000", "http://127.0.0.1:3000"} {
		if e := os.WriteFile(file, []byte(`{"Origin":"`+origin+`"}`), 0600); e != nil {
			t.Fatal(e)
		}
		_, addr, e := configuration(file, os.Getenv)
		if origin == "http://127.0.0.1:3000" {
			if e != nil || addr != "127.0.0.1:3000" {
				t.Fatal("local mode")
			}
		} else if e == nil {
			t.Error("file accepted", origin)
		}
	}
	if err := os.Chmod(file, 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, e := configuration(file, os.Getenv); e == nil {
		t.Error("public config")
	}
}
func TestLocalIGDBOptIn(t *testing.T) {
	file := filepath.Join(t.TempDir(), "local.json")
	if err := os.WriteFile(file, []byte(`{"Origin":"http://127.0.0.1:3000","IGDBClient":"ignored","IGDBSecret":"ignored"}`), 0600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"ONELEFT_IGDB_CLIENT_ID": "id", "ONELEFT_IGDB_CLIENT_SECRET": "secret"}
	get := func(k string) string { return env[k] }
	cfg, _, err := configuration(file, get)
	if err != nil || cfg.IGDBClient != "" || cfg.IGDBSecret != "" {
		t.Fatal("local provider requires opt-in")
	}
	env["ONELEFT_LOCAL_IGDB"] = "1"
	cfg, _, err = configuration(file, get)
	if err != nil || cfg.IGDBClient != "id" || cfg.IGDBSecret != "secret" {
		t.Fatal("opt-in failed")
	}
	delete(env, "ONELEFT_IGDB_CLIENT_ID")
	if _, _, err = configuration(file, get); err == nil {
		t.Fatal("incomplete opt-in")
	}
}
