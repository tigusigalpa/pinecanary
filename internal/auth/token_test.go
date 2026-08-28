package auth

import "testing"

func TestTokenHashingComparison(t *testing.T) {
	token, hash, err := Generate()
	if err != nil || !Matches(token, hash) || Matches(token+"x", hash) {
		t.Fatal("token matching failed")
	}
}
