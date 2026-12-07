package access

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type fakeChecker struct {
	firms    map[uuid.UUID]uuid.UUID
	assigned map[[2]uuid.UUID]bool
}

func (f fakeChecker) IsAssigned(_ context.Context, c, u uuid.UUID) (bool, error) {
	return f.assigned[[2]uuid.UUID{c, u}], nil
}

func (f fakeChecker) ClientFirm(_ context.Context, c uuid.UUID) (uuid.UUID, error) {
	id, ok := f.firms[c]
	if !ok {
		return uuid.Nil, ErrNotFound
	}
	return id, nil
}

func TestCapabilityMatrix(t *testing.T) {
	tests := []struct {
		role Role
		cap  Capability
		want bool
	}{
		{Berater, CapFirmSettings, true},
		{Berater, CapObjectionsApprove, true},
		{Berater, CapPortal, false},
		{Sachbearbeiter, CapReview, true},
		{Sachbearbeiter, CapExport, true},
		{Sachbearbeiter, CapUsersManage, false},
		{Sachbearbeiter, CapFeesManage, false},
		{Sachbearbeiter, CapObjectionsApprove, false},
		{Sekretariat, CapRequests, true},
		{Sekretariat, CapBookingsRead, false},
		{Sekretariat, CapReview, false},
		{Sekretariat, CapExport, false},
		{Sekretariat, CapAssistant, false},
		{Mandant, CapPortal, true},
		{Mandant, CapClientsRead, false},
		{Mandant, CapDocumentsRead, false},
		{Role("hacker"), CapPortal, false},
	}
	for _, tt := range tests {
		p := Principal{Role: tt.role}
		if got := p.Can(tt.cap); got != tt.want {
			t.Errorf("%s can %s = %v, want %v", tt.role, tt.cap, got, tt.want)
		}
	}
}

func TestCheckClient(t *testing.T) {
	firmA, firmB := uuid.New(), uuid.New()
	c1, c2, cOther := uuid.New(), uuid.New(), uuid.New()
	clerk := uuid.New()
	chk := fakeChecker{
		firms:    map[uuid.UUID]uuid.UUID{c1: firmA, c2: firmA, cOther: firmB},
		assigned: map[[2]uuid.UUID]bool{{c1, clerk}: true},
	}
	ctx := context.Background()
	tests := []struct {
		name   string
		p      Principal
		client uuid.UUID
		want   error
	}{
		{"berater own firm", Principal{FirmID: firmA, Role: Berater}, c2, nil},
		{"berater other firm", Principal{FirmID: firmA, Role: Berater}, cOther, ErrNotFound},
		{"unknown client", Principal{FirmID: firmA, Role: Berater}, uuid.New(), ErrNotFound},
		{"clerk assigned", Principal{FirmID: firmA, Role: Sachbearbeiter, UserID: clerk}, c1, nil},
		{"clerk not assigned", Principal{FirmID: firmA, Role: Sachbearbeiter, UserID: clerk}, c2, ErrForbidden},
		{"sekretariat any client", Principal{FirmID: firmA, Role: Sekretariat}, c2, nil},
		{"mandant own", Principal{FirmID: firmA, Role: Mandant, ClientID: &c1}, c1, nil},
		{"mandant other", Principal{FirmID: firmA, Role: Mandant, ClientID: &c1}, c2, ErrForbidden},
		{"mandant without client", Principal{FirmID: firmA, Role: Mandant}, c1, ErrForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := CheckClient(ctx, chk, tt.p, tt.client); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestRestrictUser(t *testing.T) {
	uid := uuid.New()
	if (Principal{Role: Sachbearbeiter, UserID: uid}).RestrictUser() == nil {
		t.Error("clerk must be restricted")
	}
	if (Principal{Role: Berater, UserID: uid}).RestrictUser() != nil {
		t.Error("berater must not be restricted")
	}
}
