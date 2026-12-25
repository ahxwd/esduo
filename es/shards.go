// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// ShardRef identifies a shard for POST _cluster/allocation/explain.
type ShardRef struct {
	Index   string `json:"index"`
	Shard   int    `json:"shard"`
	Primary bool   `json:"primary"`
}

// Key uniquely identifies the shard.
func (r ShardRef) Key() string {
	kind := "r"
	if r.Primary {
		kind = "p"
	}
	return r.Index + ":" + fmt.Sprintf("%d", r.Shard) + ":" + kind
}

// UnassignedInfo mirrors unassigned_info in an allocation explanation: why a
// shard is unassigned and how many allocation attempts have failed.
type UnassignedInfo struct {
	Reason                   string
	At                       string
	LastAllocationStatus     string
	Details                  string
	FailedAllocationAttempts []string
	Delayed                  bool
	AllocateAttempts         int
	HasAllocateAttempts      bool
}

// DeciderDecision mirrors one entry of node_allocation_decisions[].deciders.
type DeciderDecision struct {
	Decider     string
	Decision    string // YES | NO | THROTTLE
	Explanation string
}

// NodeAllocationDecision mirrors one entry of node_allocation_decisions.
type NodeAllocationDecision struct {
	NodeID           string
	NodeName         string
	TransportAddress string
	NodeAttributes   map[string]string
	NodeDecision     string // yes | no | throttle / throttled | worse_balance | awaiting_info | allocation_failed
	Weight           float64
	HasWeight        bool
	Explanation      string
	Deciders         []DeciderDecision
}

// AllocationExplanation is the parsed response of
// POST _cluster/allocation/explain. For an unassigned shard it carries
// CanAllocate / AllocateExplanation and the per-node decisions; for an
// assigned shard it carries CanRemainOnCurrentNode / CanMoveToOtherNode and
// MoveExplanation.
type AllocationExplanation struct {
	Index        string
	Shard        int
	Primary      bool
	CurrentState string

	UnassignedInfo *UnassignedInfo

	CanAllocate            string // yes | no | throttle
	AllocateExplanation    string
	CanRemainOnCurrentNode string
	CanMoveToOtherNode     string
	CanRebalanceCluster    string
	MoveExplanation        string
	RebalanceExplanation   string
	NodeDecisions          []NodeAllocationDecision

	RawJSON string
}

// ExplainAllocation asks the cluster why a shard is unassigned or, for a
// started shard, whether it can remain / move (POST _cluster/allocation/explain).
func ExplainAllocation(ctx context.Context, c *Client, ref ShardRef) (*AllocationExplanation, error) {
	if strings.TrimSpace(ref.Index) == "" {
		return nil, fmt.Errorf("缺少索引名称")
	}
	body := ShardRef{Index: strings.TrimSpace(ref.Index), Shard: ref.Shard, Primary: ref.Primary}
	resp, err := c.JSON(ctx, "POST", "/_cluster/allocation/explain", body, nil)
	if err != nil {
		return nil, err
	}
	exp, err := ParseAllocationExplanation(resp.Body)
	if err != nil {
		return nil, err
	}
	return exp, nil
}

// ParseAllocationExplanation parses an allocation explain response. The raw
// response is kept (pretty printed when valid JSON) for the diagnostic panel.
func ParseAllocationExplanation(raw []byte) (*AllocationExplanation, error) {
	var payload struct {
		Index          string `json:"index"`
		Shard          int    `json:"shard"`
		Primary        bool   `json:"primary"`
		CurrentState   string `json:"current_state"`
		UnassignedInfo *struct {
			Reason                   string   `json:"reason"`
			At                       string   `json:"at"`
			LastAllocationStatus     string   `json:"last_allocation_status"`
			Details                  string   `json:"details"`
			FailedAllocationAttempts []string `json:"failed_allocation_attempts"`
			Delayed                  bool     `json:"delayed"`
			AllocateAttempts         *int     `json:"allocate_attempts"`
		} `json:"unassigned_info"`
		CanAllocate            string `json:"can_allocate"`
		AllocateExplanation    string `json:"allocate_explanation"`
		CanRemainOnCurrentNode string `json:"can_remain_on_current_node"`
		CanMoveToOtherNode     string `json:"can_move_to_other_node"`
		CanRebalanceCluster    string `json:"can_rebalance_cluster"`
		MoveExplanation        string `json:"move_explanation"`
		RebalanceExplanation   string `json:"rebalance_explanation"`
		NodeDecisions          []struct {
			NodeID           string         `json:"node_id"`
			NodeName         string         `json:"node_name"`
			TransportAddress string         `json:"transport_address"`
			NodeAttributes   map[string]any `json:"node_attributes"`
			NodeDecision     string         `json:"node_decision"`
			WeightRanking    *float64       `json:"weight_ranking"`
			Explanation      string         `json:"explanation"`
			Deciders         []struct {
				Decider     string `json:"decider"`
				Decision    string `json:"decision"`
				Explanation string `json:"explanation"`
			} `json:"deciders"`
		} `json:"node_allocation_decisions"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("解析分配诊断失败：%w", err)
	}
	exp := &AllocationExplanation{
		Index:                  payload.Index,
		Shard:                  payload.Shard,
		Primary:                payload.Primary,
		CurrentState:           payload.CurrentState,
		CanAllocate:            payload.CanAllocate,
		AllocateExplanation:    payload.AllocateExplanation,
		CanRemainOnCurrentNode: payload.CanRemainOnCurrentNode,
		CanMoveToOtherNode:     payload.CanMoveToOtherNode,
		CanRebalanceCluster:    payload.CanRebalanceCluster,
		MoveExplanation:        payload.MoveExplanation,
		RebalanceExplanation:   payload.RebalanceExplanation,
	}
	if payload.UnassignedInfo != nil {
		ui := &UnassignedInfo{
			Reason:                   payload.UnassignedInfo.Reason,
			At:                       payload.UnassignedInfo.At,
			LastAllocationStatus:     payload.UnassignedInfo.LastAllocationStatus,
			Details:                  payload.UnassignedInfo.Details,
			FailedAllocationAttempts: append([]string(nil), payload.UnassignedInfo.FailedAllocationAttempts...),
			Delayed:                  payload.UnassignedInfo.Delayed,
		}
		if payload.UnassignedInfo.AllocateAttempts != nil {
			ui.AllocateAttempts = *payload.UnassignedInfo.AllocateAttempts
			ui.HasAllocateAttempts = true
		}
		exp.UnassignedInfo = ui
	}
	for _, nd := range payload.NodeDecisions {
		decision := NodeAllocationDecision{
			NodeID:           nd.NodeID,
			NodeName:         nd.NodeName,
			TransportAddress: nd.TransportAddress,
			NodeDecision:     strings.ToLower(strings.TrimSpace(nd.NodeDecision)),
			Explanation:      nd.Explanation,
		}
		if nd.WeightRanking != nil {
			decision.Weight = *nd.WeightRanking
			decision.HasWeight = true
		}
		if len(nd.NodeAttributes) > 0 {
			decision.NodeAttributes = make(map[string]string, len(nd.NodeAttributes))
			for k, v := range nd.NodeAttributes {
				if v != nil {
					decision.NodeAttributes[k] = fmt.Sprint(v)
				}
			}
		}
		for _, d := range nd.Deciders {
			decision.Deciders = append(decision.Deciders, DeciderDecision{
				Decider:     d.Decider,
				Decision:    strings.ToUpper(strings.TrimSpace(d.Decision)),
				Explanation: d.Explanation,
			})
		}
		exp.NodeDecisions = append(exp.NodeDecisions, decision)
	}
	if pretty, ok := PrettyJSON(raw); ok {
		exp.RawJSON = pretty
	} else {
		exp.RawJSON = strings.TrimSpace(string(raw))
	}
	return exp, nil
}

// NodeDecisionSummary counts the per-node verdicts of an explanation.
func (e *AllocationExplanation) NodeDecisionSummary() (yes, no, throttled, other int) {
	if e == nil {
		return
	}
	for _, nd := range e.NodeDecisions {
		switch strings.ToLower(strings.TrimSpace(nd.NodeDecision)) {
		case "yes":
			yes++
		case "no":
			no++
		case "throttle", "throttled":
			throttled++
		default:
			other++
		}
	}
	return
}
