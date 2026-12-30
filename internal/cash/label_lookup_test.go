package cash

import (
	"context"
	"errors"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/project"
	"github.com/google/uuid"
)

type partyLabelSpy struct {
	calls []int
	fail  error
}

func (p *partyLabelSpy) PartyLabelsInTx(_ context.Context, _ db.Tx, _ uuid.UUID, ids []uuid.UUID) ([]PartyLabel, error) {
	p.calls = append(p.calls, len(ids))
	if p.fail != nil {
		return nil, p.fail
	}
	labels := make([]PartyLabel, len(ids))
	for i, id := range ids {
		labels[i] = PartyLabel{ID: id, Name: "label"}
	}
	return labels, nil
}
func (*partyLabelSpy) LockPartyReferenceInTx(context.Context, db.Tx, uuid.UUID, uuid.UUID) (PartyLabel, error) {
	return PartyLabel{}, nil
}

type projectLabelSpy struct{}

func (*projectLabelSpy) ProjectLabelsInTx(context.Context, db.Tx, uuid.UUID, []uuid.UUID) ([]ProjectLabel, error) {
	return nil, nil
}
func (*projectLabelSpy) LockCostProjectsInTx(context.Context, db.Tx, authz.Principal, []uuid.UUID) ([]references.CostProject, error) {
	return nil, nil
}
func (*projectLabelSpy) CoversLinksOf(project.LinkSource) bool { return true }

// T-006-B201 (C10, C11): references are deduplicated and resolved in bounded batches; a failed batch fails the whole lookup.
func TestPartyLabelLookupDeduplicatesBatchesAndFailsClosed(t *testing.T) {
	ids := make([]uuid.UUID, 1002)
	for i := range ids {
		ids[i] = uuid.New()
	}
	ids = append(ids, ids[0], ids[1000])
	provider := &partyLabelSpy{}
	service := &Service{labels: LabelProviders{Parties: provider, Projects: &projectLabelSpy{}}}
	labels, err := service.partyLabelsInTx(context.Background(), nil, uuid.New(), ids)
	if err != nil || len(labels) != 1002 || len(provider.calls) != 2 || provider.calls[0] != 1000 || provider.calls[1] != 2 {
		t.Fatalf("labels=%d calls=%v err=%v; want 1002 labels and [1000 2]", len(labels), provider.calls, err)
	}
	failure := errors.New("provider unavailable")
	provider = &partyLabelSpy{fail: failure}
	service.labels.Parties = provider
	if labels, err := service.partyLabelsInTx(context.Background(), nil, uuid.New(), ids); !errors.Is(err, failure) || labels != nil {
		t.Fatalf("failed lookup labels=%v err=%v; want nil and provider error", labels, err)
	}
}
