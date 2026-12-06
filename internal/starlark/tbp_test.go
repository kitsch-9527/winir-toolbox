package starlark

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestBundleV2_JSONRoundTripWithStdlib(t *testing.T) {
	b := Bundle{
		Version:   2,
		Entry:     "//main.star",
		Files:     map[string]string{"//main.star": base64.StdEncoding.EncodeToString([]byte("!sky-entry"))},
		Stdlib:    map[string]string{"@std//lib/reg.star": base64.StdEncoding.EncodeToString([]byte("!sky-reg"))},
		CreatedAt: "2026-07-31T00:00:00Z",
	}

	data, err := json.Marshal(b)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	var restored Bundle
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if restored.Version != 2 {
		t.Errorf("Version = %d, want 2", restored.Version)
	}
	if restored.Entry != "//main.star" {
		t.Errorf("Entry = %q, want //main.star", restored.Entry)
	}
	if restored.Stdlib["@std//lib/reg.star"] == "" {
		t.Error("Stdlib field not round-tripped")
	}
	dec, err := base64.StdEncoding.DecodeString(restored.Files["//main.star"])
	if err != nil {
		t.Fatalf("decode Files base64: %v", err)
	}
	if string(dec) != "!sky-entry" {
		t.Errorf("Files decoded = %q, want !sky-entry", dec)
	}
}

func TestTBP_EncodeDecodePlaintext(t *testing.T) {
	b := &Bundle{Version: 2, Entry: "//main.star", Files: map[string]string{"//main.star": "AA=="}}
	data, err := EncodeTBP(b)
	if err != nil {
		t.Fatalf("EncodeTBP failed: %v", err)
	}
	if !strings.HasPrefix(string(data), "TBP2") {
		t.Fatalf("data = %q, want TBP2 magic prefix", data)
	}
	restored, encrypted, err := DecodeTBP(data)
	if err != nil {
		t.Fatalf("DecodeTBP failed: %v", err)
	}
	if encrypted {
		t.Error("plaintext should not be marked encrypted")
	}
	if restored == nil || restored.Entry != "//main.star" {
		t.Errorf("restored = %+v, want entry //main.star", restored)
	}
}

func TestTBP_VersionGate(t *testing.T) {
	old := &Bundle{Version: 1, Entry: "//main.star", Files: map[string]string{}}
	data, err := EncodeTBP(old)
	if err != nil {
		t.Fatalf("EncodeTBP failed: %v", err)
	}
	if _, _, err := DecodeTBP(data); err == nil || !strings.Contains(err.Error(), "version") {
		t.Fatalf("expected version error, got %v", err)
	}
}

func TestTBP_EncryptDecrypt(t *testing.T) {
	b := &Bundle{Version: 2, Entry: "//main.star", Files: map[string]string{"//main.star": "AA=="}}
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}

	data, err := EncryptTBP(b, key)
	if err != nil {
		t.Fatalf("EncryptTBP failed: %v", err)
	}
	if !strings.HasPrefix(string(data), "TBP2E") {
		t.Fatalf("data = %q, want TBP2E magic prefix", data)
	}
	_, encrypted, err := DecodeTBP(data)
	if err != nil {
		t.Fatalf("DecodeTBP failed: %v", err)
	}
	if !encrypted {
		t.Error("encrypted bundle should be marked encrypted")
	}

	restored, err := DecryptTBP(data, key)
	if err != nil {
		t.Fatalf("DecryptTBP failed: %v", err)
	}
	if restored == nil || restored.Entry != "//main.star" {
		t.Errorf("restored = %+v, want entry //main.star", restored)
	}
}

func TestTBP_DecryptWrongKey(t *testing.T) {
	b := &Bundle{Version: 2, Entry: "//main.star", Files: map[string]string{}}
	key := make([]byte, 32)
	key[0] = 0xAA
	data, err := EncryptTBP(b, key)
	if err != nil {
		t.Fatalf("EncryptTBP failed: %v", err)
	}
	wrongKey := make([]byte, 32)
	if _, err := DecryptTBP(data, wrongKey); err == nil {
		t.Fatal("expected error for wrong key, got nil")
	}
}

func TestTBP_NoMagic(t *testing.T) {
	if _, _, err := DecodeTBP([]byte("garbage-not-tbp")); err == nil {
		t.Fatal("expected error for missing magic, got nil")
	}
}

func TestBundle_RoleNeeds_RoundTrip(t *testing.T) {
	// 能力 profile 字段（role/needs）经封套序列化往返无损。
	b := &Bundle{
		Version: 2,
		Entry:   "//main.star",
		Files:   map[string]string{"//main.star": "AA=="},
		Role:    string(RoleEngage),
		Needs:   []string{"out_json", "finalize_manifest"},
	}
	data, err := EncodeTBP(b)
	if err != nil {
		t.Fatalf("EncodeTBP: %v", err)
	}
	restored, encrypted, err := DecodeTBP(data)
	if err != nil {
		t.Fatalf("DecodeTBP: %v", err)
	}
	if encrypted {
		t.Fatal("plaintext should not be encrypted")
	}
	if restored.Role != string(RoleEngage) {
		t.Errorf("Role = %q, want %q", restored.Role, RoleEngage)
	}
	if len(restored.Needs) != 2 || restored.Needs[0] != "out_json" || restored.Needs[1] != "finalize_manifest" {
		t.Errorf("Needs = %v, want [out_json finalize_manifest]", restored.Needs)
	}
}

func TestBundle_RoleAbsent_DefaultsUnknown(t *testing.T) {
	// 遗留 bundle（无 role/needs 字段）decodable，Role 缺省空（未知）→ 运行时保守 engage。
	b := &Bundle{Version: 2, Entry: "//main.star", Files: map[string]string{"//main.star": "AA=="}}
	data, err := EncodeTBP(b)
	if err != nil {
		t.Fatalf("EncodeTBP: %v", err)
	}
	restored, _, err := DecodeTBP(data)
	if err != nil {
		t.Fatalf("DecodeTBP: %v", err)
	}
	if restored.Role != "" || len(restored.Needs) != 0 {
		t.Errorf("Role=%q Needs=%v, want empty (unknown)", restored.Role, restored.Needs)
	}
	if !IsEngageRole(restored.Role) {
		t.Errorf("IsEngageRole(\"\") = false, want true (conservative)")
	}
}

func TestCanonicalKey(t *testing.T) {
	cases := []struct {
		repo, path, want string
	}{
		{"", "helpers/x.star", "//helpers/x.star"},
		{"", "main.star", "//main.star"},
		{StdlibRepo, "lib/reg.star", "@std//lib/reg.star"},
		{StdlibRepo, "tools/out.star", "@std//tools/out.star"},
	}
	for _, c := range cases {
		if got := CanonicalKey(c.repo, c.path); got != c.want {
			t.Errorf("CanonicalKey(%q, %q) = %q, want %q", c.repo, c.path, got, c.want)
		}
	}
}

func TestTBP_InvalidJSONPayload(t *testing.T) {
	data := append([]byte(MagicPlaintext), []byte("{not-json")...)
	if _, _, err := DecodeTBP(data); err == nil {
		t.Fatal("expected unmarshal error for invalid JSON payload, got nil")
	}
}

func TestTBP_DecryptPlaintext(t *testing.T) {
	b := &Bundle{Version: BundleVersion, Entry: "//main.star", Files: map[string]string{}}
	data, err := EncodeTBP(b)
	if err != nil {
		t.Fatalf("EncodeTBP: %v", err)
	}
	if _, err := DecryptTBP(data, make([]byte, 32)); err == nil {
		t.Fatal("DecryptTBP on plaintext should fail, got nil")
	} else if !strings.Contains(err.Error(), "not encrypted") {
		t.Fatalf("error = %q, want 'not encrypted'", err)
	}
}

func TestTBP_EncryptBadKeyLength(t *testing.T) {
	b := &Bundle{Version: BundleVersion, Entry: "//main.star", Files: map[string]string{}}
	if _, err := EncryptTBP(b, []byte("short-key")); err == nil {
		t.Fatal("EncryptTBP with non-32-byte key should fail, got nil")
	}
}
