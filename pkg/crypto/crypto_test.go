package crypto

import "testing"

func TestRoundTrip(t *testing.T) {
	c, err := New("secret")
	if err != nil {
		t.Fatal(err)
	}
	enc, err := c.Encrypt([]byte("ghp_token"))
	if err != nil {
		t.Fatal(err)
	}
	dec, err := c.Decrypt(enc)
	if err != nil || string(dec) != "ghp_token" {
		t.Fatalf("dec = %q, err = %v", dec, err)
	}
}

func TestWrongKey(t *testing.T) {
	a, _ := New("one")
	b, _ := New("two")
	enc, _ := a.Encrypt([]byte("x"))
	if _, err := b.Decrypt(enc); err == nil {
		t.Fatal("want error")
	}
}
