// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import "testing"

func TestIndexSummaryNonReplicaAndReplicaStoreSplit(t *testing.T) {
	idx := IndexSummary{StoreSizeBytes: 3 << 20, PriStoreSizeBytes: 1 << 20}
	if got := idx.NonReplicaStoreSizeBytes(); got != 1<<20 {
		t.Errorf("NonReplicaStoreSizeBytes = %d, want %d", got, 1<<20)
	}
	if got := idx.PrimaryStoreSizeBytes(); got != 1<<20 {
		t.Errorf("PrimaryStoreSizeBytes = %d, want %d", got, 1<<20)
	}
	if got := idx.ReplicaStoreSizeBytes(); got != 2<<20 {
		t.Errorf("ReplicaStoreSizeBytes = %d, want %d", got, 2<<20)
	}
	// Zero replicas: total equals primary.
	noReplica := IndexSummary{StoreSizeBytes: 2 << 20, PriStoreSizeBytes: 2 << 20}
	if got := noReplica.ReplicaStoreSizeBytes(); got != 0 {
		t.Errorf("no-replica ReplicaStoreSizeBytes = %d, want 0", got)
	}
	// Legacy / incomplete responses without pri.store.size keep total as
	// non-replica storage instead of showing zero primary bytes.
	legacy := IndexSummary{StoreSizeBytes: 5 << 20}
	if got := legacy.NonReplicaStoreSizeBytes(); got != 5<<20 {
		t.Errorf("legacy NonReplicaStoreSizeBytes = %d, want %d", got, 5<<20)
	}
	if got := legacy.ReplicaStoreSizeBytes(); got != 0 {
		t.Errorf("legacy ReplicaStoreSizeBytes = %d, want 0", got)
	}
}
