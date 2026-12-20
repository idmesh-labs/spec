// Generates token-validation conformance vectors with a fixed Ed25519 key.
//
// The key is a public test key: never use it outside tests.
//
// Usage:
//
//	go run tools/gen_token_vectors.go conformance/vectors/token-validation.json
//
// Every SDK vendors a copy of the generated file and runs it in CI.
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"os"
)

func b64(data []byte) string { return base64.RawURLEncoding.EncodeToString(data) }

func sign(priv ed25519.PrivateKey, header, claims map[string]any) string {
	h, _ := json.Marshal(header)
	c, _ := json.Marshal(claims)
	input := b64(h) + "." + b64(c)
	return input + "." + b64(ed25519.Sign(priv, []byte(input)))
}

func main() {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 1)
	}
	priv := ed25519.NewKeyFromSeed(seed)
	pub := priv.Public().(ed25519.PublicKey)
	kid := "k-conformance"
	issuer := "idm:s1.corp"
	audience := "s2.corp"
	now := int64(1766000000)

	header := map[string]any{"alg": "EdDSA", "typ": "JWT", "kid": kid}
	base := func(overrides map[string]any) map[string]any {
		claims := map[string]any{
			"iss": issuer, "aud": audience, "sub": "alice@s1.corp",
			"exp": now + 3600, "iat": now - 60,
		}
		for key, value := range overrides {
			claims[key] = value
		}
		return claims
	}

	valid := sign(priv, header, base(nil))
	parts := split3(valid)

	vectors := []map[string]any{
		{"name": "valid", "token": valid, "expect": map[string]any{"valid": true}},
		{"name": "expired", "token": sign(priv, header, base(map[string]any{"exp": now - 3600})), "expect": map[string]any{"valid": false, "error": "expired"}},
		{"name": "wrong-audience", "token": sign(priv, header, base(map[string]any{"aud": "other"})), "expect": map[string]any{"valid": false, "error": "audience"}},
		{"name": "wrong-issuer", "token": sign(priv, header, base(map[string]any{"iss": "idm:evil"})), "expect": map[string]any{"valid": false, "error": "issuer"}},
		{"name": "not-yet-valid", "token": sign(priv, header, base(map[string]any{"nbf": now + 3600})), "expect": map[string]any{"valid": false, "error": "not yet valid"}},
		{"name": "missing-exp", "token": sign(priv, header, base(map[string]any{"exp": nil})), "expect": map[string]any{"valid": false, "error": "missing exp"}},
		{"name": "tampered-payload", "token": parts[0] + "." + b64([]byte(`{"iss":"idm:s1.corp","aud":"s2.corp","sub":"mallory@s1.corp","exp":1766003600}`)) + "." + parts[2], "expect": map[string]any{"valid": false, "error": "signature"}},
		{"name": "unknown-kid", "token": sign(priv, map[string]any{"alg": "EdDSA", "typ": "JWT", "kid": "other"}, base(nil)), "expect": map[string]any{"valid": false, "error": "no signing key"}},
		{"name": "unsupported-alg", "token": b64([]byte(`{"alg":"HS256"}`)) + "." + b64([]byte(`{"iss":"idm:s1.corp","exp":1766003600}`)) + ".c2ln", "expect": map[string]any{"valid": false, "error": "unsupported"}},
		{"name": "issued-in-future", "token": sign(priv, header, base(map[string]any{"iat": now + 3600})), "expect": map[string]any{"valid": false, "error": "future"}},
	}

	document := map[string]any{
		"description":        "Token validation vectors shared by every idmesh SDK. The key is a public test key; never use it.",
		"issuer":             issuer,
		"audience":           audience,
		"now":                now,
		"clock_skew_seconds": 0,
		"jwks": map[string]any{"keys": []map[string]any{{
			"kty": "OKP", "crv": "Ed25519", "kid": kid, "use": "sig", "alg": "EdDSA", "x": b64(pub),
		}}},
		"vectors": vectors,
	}
	out, _ := json.MarshalIndent(document, "", "  ")
	out = append(out, '\n')
	for _, path := range os.Args[1:] {
		if err := os.WriteFile(path, out, 0o644); err != nil {
			panic(err)
		}
	}
}

func split3(token string) [3]string {
	var parts [3]string
	index := 0
	start := 0
	for i := 0; i < len(token) && index < 2; i++ {
		if token[i] == '.' {
			parts[index] = token[start:i]
			index++
			start = i + 1
		}
	}
	parts[2] = token[start:]
	return parts
}
