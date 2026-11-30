package spotify

import (
	"context"
	"os"
	"testing"
)

func TestGetToken(t *testing.T) {
	id := os.Getenv("SPOTIFY_CLIENT_ID")
	secret := os.Getenv("SPOTIFY_CLIENT_SECRET")
	if id == "" || secret == "" {
		t.Skip("SPOTIFY_CLIENT_ID ou SPOTIFY_CLIENT_SECRET nao definidas; pulando teste de integracao")
	}
	c := New(id, secret)

	first, err := c.getToken(context.Background())
	if err != nil {
		t.Fatalf("getToken: %v", err)
	}
	if first == "" {
		t.Fatal("getToken devolveu token vazio")
	}
	second, err := c.getToken(context.Background())
	if err != nil {
		t.Fatalf("getToken (segunda chamada): %v", err)
	}
	if second != first {
		t.Error("segunda chamada nao usou o cache: token diferente")
	}

}
