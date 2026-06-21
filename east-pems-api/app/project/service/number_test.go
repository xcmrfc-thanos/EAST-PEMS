package service

import (
	"testing"
	"time"
)

func TestBuildAutoCode(t *testing.T) {
	fixedTime := time.Date(2026, 6, 20, 13, 14, 15, 0, time.Local)

	got := buildAutoCode("GC", fixedTime, 0)
	want := "GC_20260620131415"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildAutoCodeWithSuffix(t *testing.T) {
	fixedTime := time.Date(2026, 6, 20, 13, 14, 15, 0, time.Local)

	got := buildAutoCode("BA", fixedTime, 3)
	want := "BA_20260620131415_03"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
