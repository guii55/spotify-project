package musicbrainz

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

func TestWait(t *testing.T) {
	c := New("teste")
	ctx := context.Background()

	if err := c.wait(ctx); err != nil {
		t.Fatalf("primeira chamada: %v", err)
	}

	start := time.Now()
	if err := c.wait(ctx); err != nil {
		t.Fatalf("segunda chamada: %v", err)
	}
	elapsed := time.Since(start)

	if elapsed < 900*time.Millisecond {
		t.Errorf("tempo menor que esperado: %v", elapsed)
	}
}

func TestWaitCanceled(t *testing.T) {
	c := New("teste")
	if err := c.wait(context.Background()); err != nil {
		t.Fatalf("primeira chamada: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	err := c.wait(ctx)
	elapsed := time.Since(start)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("erro = %v, esperado context.Canceled", err)
	}
	if elapsed > 500*time.Millisecond {
		t.Errorf("esperou %v mesmo com o contexto cancelado", elapsed)
	}
}
func TestGenres(t *testing.T) {

	ua := os.Getenv("MUSICBRAINZ_USER_AGENT")
	if ua == "" {
		t.Skip("MUSICBRAINZ_USER_AGENT nao definida, pulando teste d integracao")
	}
	c := New(ua)

	got, err := c.Genres(context.Background(), "GBAYE9200070")
	if err != nil {
		t.Fatalf("chamada: %v", err)
	}
	if len(got) != 5 {
		t.Fatalf("tamanho da len: %v, lista: %v", len(got), got)
	}
	if got[0] != "alternative rock" {
		t.Errorf("erro: %v, esperado: alternative rock", got[0])
	}

}
