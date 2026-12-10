package musicbrainz

import (
	"context"
	"errors"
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
