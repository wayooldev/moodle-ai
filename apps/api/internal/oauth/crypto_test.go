package oauth

import "testing"

func TestPKCERoundtrip(t *testing.T) {
	verifier := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~"
	sumChallenge := SHA256Hex(verifier) // not used; keep hash helper live
	_ = sumChallenge
	okVerifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	// RFC 7636 appendix B
	if !VerifyPKCES256(okVerifier, "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM") {
		t.Fatal("expected valid PKCE")
	}
	if VerifyPKCES256("wrong-verifier-value-wrong-verifier-value-xxxx", "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM") {
		t.Fatal("expected invalid PKCE")
	}
}
