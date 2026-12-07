package main

import "testing"

// Sementara: membuktikan CI gagal bila ada test gagal. Akan di-revert.
func TestCIHarusGagal(t *testing.T) { t.Fatal("uji pipeline: test sengaja gagal") }
