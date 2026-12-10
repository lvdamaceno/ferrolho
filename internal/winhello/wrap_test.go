package winhello

import "testing"

func TestWrapUnwrap(t *testing.T) {
	secret := []byte("signature-bytes-from-the-key-store")
	blob, err := wrap(secret, "senha mestra ÚNICA 123!")
	if err != nil {
		t.Fatal(err)
	}
	pw, err := unwrap(secret, blob)
	if err != nil || pw != "senha mestra ÚNICA 123!" {
		t.Fatalf("roundtrip: %q %v", pw, err)
	}
	if _, err := unwrap([]byte("another secret"), blob); err == nil {
		t.Fatal("a different Hello secret must not open the blob")
	}
	blob[len(blob)-1] ^= 1
	if _, err := unwrap(secret, blob); err == nil {
		t.Fatal("tampered blob must fail")
	}
	if _, err := unwrap(secret, []byte("short")); err == nil {
		t.Fatal("short blob must fail")
	}
}

func TestStubOffWindows(t *testing.T) {
	if Supported() {
		t.Skip("windows")
	}
	if Enabled("x.db") || Enable("x.db", "p") == nil {
		t.Fatal("must be unavailable")
	}
}
