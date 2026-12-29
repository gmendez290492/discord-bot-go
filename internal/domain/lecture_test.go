package domain_test

import (
	"errors"
	"testing"
	"time"

	"github.com/gmendez290492/discord-bot-go/internal/domain"
)

func TestLectureSession_LifecycleAndClone(t *testing.T) {
	t.Parallel()

	if _, err := domain.NewLectureSession("", "c1", "u1", nil, nil, time.Now()); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}

	s, err := domain.NewLectureSession("g1", "c1", "host", []string{"u1", ""}, []string{"r1", ""}, time.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !s.IsAllowed("host", nil) || !s.IsAllowed("u1", nil) || !s.IsAllowed("u2", []string{"r1"}) {
		t.Fatal("expected host, allowed user, and allowed role to be permitted")
	}
	if s.IsAllowed("u3", []string{"r2"}) {
		t.Fatal("expected unlisted user to be denied")
	}

	s.AllowUser("")
	s.AllowUser("u3")
	if !s.IsAllowed("u3", nil) {
		t.Fatal("expected u3 to be allowed after AllowUser")
	}
	s.RevokeUser("u3")
	if s.IsAllowed("u3", nil) {
		t.Fatal("expected u3 to be denied after RevokeUser")
	}

	s.MarkMutedByBot("u4")
	if !s.WasMutedByBot("u4") {
		t.Fatal("expected u4 marked muted by bot")
	}

	clone := s.Clone()
	clone.UnmarkMutedByBot("u4")
	if !s.WasMutedByBot("u4") {
		t.Fatal("mutating clone must not mutate original session")
	}

	var nilSession *domain.LectureSession
	if nilSession.Clone() != nil {
		t.Fatal("expected nil clone for nil session")
	}
}
