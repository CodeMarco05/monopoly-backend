package service

import (
	"strings"
	"testing"
)

func TestJoinCode(t *testing.T) {
	ctx := t.Context()
	s, u := setup(t, 4)
	owner, friend, other, third := u[0], u[1], u[2], u[3]
	game, err := s.Create(ctx, owner, NewGame{Name: "g", Password: "secret", MaxPlayers: 2, MapID: newMap(t, s, owner)})
	wantErr(t, err, nil)

	detail, err := s.Get(ctx, game.ID, owner)
	wantErr(t, err, nil)
	code := detail.JoinCode
	if len(code) != codeLength {
		t.Fatalf("code %q", code)
	}
	invite, err := s.Invite(ctx, code)
	wantErr(t, err, nil)
	if invite.ID != game.ID || invite.PlayerCount != 1 {
		t.Fatalf("invite %+v", invite)
	}

	// No password needed, and case and dashes do not matter.
	_, err = s.JoinByCode(ctx, strings.ToLower(code[:4]+"-"+code[4:]), friend)
	wantErr(t, err, nil)
	_, err = s.JoinByCode(ctx, code, other)
	wantErr(t, err, ErrGameFull)

	_, err = s.NewCode(ctx, game.ID, friend)
	wantErr(t, err, ErrForbidden)
	next, err := s.NewCode(ctx, game.ID, owner)
	wantErr(t, err, nil)
	_, err = s.JoinByCode(ctx, code, third)
	wantErr(t, err, ErrNotFound)
	_, err = s.JoinByCode(ctx, next, friend) // rejoin
	wantErr(t, err, nil)

	// Others never see the code of a public game.
	public, err := s.Create(ctx, owner, NewGame{Name: "p", MapID: newMap(t, s, owner)})
	wantErr(t, err, nil)
	seen, err := s.Get(ctx, public.ID, other)
	wantErr(t, err, nil)
	if seen.JoinCode != "" {
		t.Fatal("code shown to a stranger")
	}
}
