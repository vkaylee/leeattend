package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

type snapshotBeginFailure struct {
	*fakeDBTX
	options pgx.TxOptions
	err     error
}

func (db *snapshotBeginFailure) BeginTx(_ context.Context, options pgx.TxOptions) (pgx.Tx, error) {
	db.options = options
	return nil, db.err
}

func TestMonitorQueueSnapshotUsesReadOnlyRepeatableRead(t *testing.T) {
	want := errors.New("transaction unavailable")
	db := &snapshotBeginFailure{fakeDBTX: &fakeDBTX{}, err: want}
	_, err := (MonitorRepository{DB: db}).GetQueueSnapshot(context.Background(), time.Now())
	if !errors.Is(err, want) {
		t.Fatalf("begin error: %v", err)
	}
	if db.options.IsoLevel != pgx.RepeatableRead || db.options.AccessMode != pgx.ReadOnly {
		t.Fatalf("transaction options: %+v", db.options)
	}
}
