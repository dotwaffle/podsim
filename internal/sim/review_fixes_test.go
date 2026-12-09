package sim

import (
	"math"
	"strings"
	"testing"
)

func TestClaimLocalDeterministicOrder(t *testing.T) {
	t.Parallel()
	net := Network{
		Nodes: []Node{
			{ID: "e1", Position: Point{X: 0, Y: 0}},
			{ID: "b1", Position: Point{X: 20, Y: 20}},
			{ID: "x1", Position: Point{X: 40, Y: 0}},
			{ID: "e2", Position: Point{X: 0, Y: 60}},
			{ID: "x2", Position: Point{X: 40, Y: 60}},
		},
		Lanes: []Lane{
			{ID: "through-1", From: "e1", To: "x1", SpeedLimit: 12, StationID: "hub", StationRole: StationThroughRole},
			{ID: "in-1", From: "e1", To: "b1", SpeedLimit: 12, StationID: "hub", StationRole: StationBerthAccessRole},
			{ID: "out-1", From: "b1", To: "x1", SpeedLimit: 12, StationID: "hub", StationRole: StationDepartureRole},
			{ID: "through-2", From: "e2", To: "x2", SpeedLimit: 12, StationID: "hub", StationRole: StationThroughRole},
			{ID: "in-2", From: "e2", To: "b1", SpeedLimit: 12, StationID: "hub", StationRole: StationBerthAccessRole},
			{ID: "out-2", From: "b1", To: "x2", SpeedLimit: 12, StationID: "hub", StationRole: StationDepartureRole},
			{ID: "shared-in", From: "e2", To: "b1", SpeedLimit: 12, StationID: "hub", StationRole: StationBerthAccessRole},
		},
		Stations: []Station{{
			ID: "hub", Name: "Hub", Entry: "e1", Exit: "x1",
			Berths: []Berth{{ID: "hub-b1", Node: "b1"}},
			Banks: []StationBank{
				{ID: "bank-1", Entry: "e1", Exit: "x1", BerthIDs: []string{"hub-b1"}},
				{ID: "bank-2", Entry: "e2", Exit: "x2", BerthIDs: []string{"hub-b1"}},
			},
		}},
	}
	first := net.ValidateStationBanks()
	if first == nil {
		t.Fatal("expected bank conflict error")
	}
	for range 100 {
		got := net.ValidateStationBanks()
		if got == nil || got.Error() != first.Error() {
			t.Fatalf("nondeterministic bank error: got %v, want %v", got, first)
		}
	}
}

func TestSetDemandWeightsSortedOverflowDeterministic(t *testing.T) {
	t.Parallel()
	s, err := NewFleet(Example(), demoFleet())
	if err != nil {
		t.Fatal(err)
	}
	weights := map[string]float64{
		"harbor": math.MaxFloat64 * 0.6,
		"market": math.MaxFloat64 * 0.6,
		"garden": 1.0,
	}
	for range 50 {
		err := s.SetDemandWeights(weights)
		if err == nil || !strings.Contains(err.Error(), "finite") {
			t.Fatalf("expected deterministic overflow error, got %v", err)
		}
	}
}

func TestStartDemoResetPreservesPolicies(t *testing.T) {
	t.Parallel()
	s, err := NewFleet(Example(), demoFleet())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPlatoonLimit(3); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSharedRidePartyLimit(4); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSharedRideMode(SharedRideDestination, 2); err != nil {
		t.Fatal(err)
	}
	s.SetPickupSwaps(true)
	if err := s.SetFaults(true, FaultSettings{}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetEmergencies(true); err != nil {
		t.Fatal(err)
	}
	if err := s.StartDemo(); err != nil {
		t.Fatal(err)
	}
	// Advance a few ticks, then reset and confirm every policy returned.
	for range 10 {
		s.Step()
	}
	s.Reset()
	if s.platooning != PlatooningVirtual || s.platoonLimit != 3 {
		t.Fatalf("platooning = (%v, %d), want (virtual, 3)", s.platooning, s.platoonLimit)
	}
	if s.sharedRidePartyLimit != 4 || s.sharedRideMode != SharedRideDestination || s.sharedRideMaxStops != 2 {
		t.Fatalf("shared ride = (%d, %v, %d)", s.sharedRidePartyLimit, s.sharedRideMode, s.sharedRideMaxStops)
	}
	if s.pickupSwaps == nil || !s.pickupSwaps.enabled {
		t.Fatal("pickup swaps not preserved across StartDemo -> Reset")
	}
	if s.faultsOn || s.emergenciesOn {
		t.Fatalf("faultsOn=%v emergenciesOn=%v, want both false after demo reset", s.faultsOn, s.emergenciesOn)
	}
}

func TestSetVehicleRouteRefreshesTravelingLaneOnPrefixZero(t *testing.T) {
	t.Parallel()
	net := Network{
		Nodes: []Node{
			{ID: "a-in", Position: Point{X: 0, Y: 0}},
			{ID: "a-b", Position: Point{X: 30, Y: 25}},
			{ID: "a-out", Position: Point{X: 60, Y: 0}},
			{ID: "b-in", Position: Point{X: 200, Y: 0}},
			{ID: "b-b", Position: Point{X: 230, Y: 25}},
			{ID: "b-out", Position: Point{X: 260, Y: 0}},
			{ID: "c-in", Position: Point{X: 200, Y: 120}},
			{ID: "c-b", Position: Point{X: 230, Y: 95}},
			{ID: "c-out", Position: Point{X: 260, Y: 120}},
		},
		Lanes: []Lane{
			{ID: "a-entry", From: "a-in", To: "a-b", SpeedLimit: 12, StationID: "a", StationRole: StationBerthAccessRole},
			{ID: "a-dep-b", From: "a-b", To: "b-in", SpeedLimit: 12},
			{ID: "a-dep-c", From: "a-b", To: "c-in", SpeedLimit: 12},
			{ID: "a-dep", From: "a-b", To: "a-out", SpeedLimit: 12, StationID: "a", StationRole: StationDepartureRole},
			{ID: "a-thru", From: "a-in", To: "a-out", SpeedLimit: 12, StationID: "a", StationRole: StationThroughRole},
			{ID: "b-entry", From: "b-in", To: "b-b", SpeedLimit: 12, StationID: "b", StationRole: StationBerthAccessRole},
			{ID: "b-dep", From: "b-b", To: "b-out", SpeedLimit: 12, StationID: "b", StationRole: StationDepartureRole},
			{ID: "b-thru", From: "b-in", To: "b-out", SpeedLimit: 12, StationID: "b", StationRole: StationThroughRole},
			{ID: "b-back", From: "b-out", To: "a-in", Control: &Point{X: 130, Y: -80}, SpeedLimit: 12},
			{ID: "c-entry", From: "c-in", To: "c-b", SpeedLimit: 12, StationID: "c", StationRole: StationBerthAccessRole},
			{ID: "c-dep", From: "c-b", To: "c-out", SpeedLimit: 12, StationID: "c", StationRole: StationDepartureRole},
			{ID: "c-thru", From: "c-in", To: "c-out", SpeedLimit: 12, StationID: "c", StationRole: StationThroughRole},
			{ID: "c-back", From: "c-out", To: "a-in", Control: &Point{X: 130, Y: 280}, SpeedLimit: 12},
		},
		Stations: []Station{
			{ID: "a", Name: "A", Entry: "a-in", Exit: "a-out", Berths: []Berth{{ID: "a-1", Node: "a-b"}}},
			{ID: "b", Name: "B", Entry: "b-in", Exit: "b-out", Berths: []Berth{{ID: "b-1", Node: "b-b"}}},
			{ID: "c", Name: "C", Entry: "c-in", Exit: "c-out", Berths: []Berth{{ID: "c-1", Node: "c-b"}}},
		},
	}
	s, err := NewFleet(net, []Placement{{ID: "01", StationID: "a", BerthID: "a-1"}})
	if err != nil {
		t.Fatal(err)
	}
	v := &s.vehicles[0]
	routeB, err := s.routeForClass("a-b", "b-b", CompactClass)
	if err != nil {
		t.Fatal(err)
	}
	routeC, err := s.routeForClass("a-b", "c-b", CompactClass)
	if err != nil {
		t.Fatal(err)
	}
	v.Pod.Activity = Traveling
	v.origin = Berth{ID: "a-1", Node: "a-b"}
	v.reservedThrough = -1
	v.blockIndex = 0
	v.distance = 0
	s.setVehicleRoute(v, routeB)
	if v.Pod.LaneID != "a-dep-b" {
		t.Fatalf("initial lane = %q, want a-dep-b", v.Pod.LaneID)
	}
	s.redirect(v, redirection{route: routeC, berth: Berth{ID: "c-1", Node: "c-b"}, station: "c"})
	if v.Pod.LaneID != "a-dep-c" || v.Pod.LaneDistance != 0 {
		t.Fatalf("redirected pod has lane %q distance %g, want a-dep-c at 0", v.Pod.LaneID, v.Pod.LaneDistance)
	}
}

func TestPickupSwapCooldownPruned(t *testing.T) {
	t.Parallel()
	s, err := NewFleet(Example(), demoFleet())
	if err != nil {
		t.Fatal(err)
	}
	s.SetPickupSwaps(true)
	s.pickupSwaps.cooldown["old-1"] = 10
	s.pickupSwaps.cooldown["old-2"] = 100
	s.pickupSwaps.cooldown["active"] = 500
	s.tick = 100
	s.pickupSwaps.nextTick = 100
	s.swapPickups()
	if _, ok := s.pickupSwaps.cooldown["old-1"]; ok {
		t.Fatal("expired cooldown old-1 was not pruned")
	}
	if _, ok := s.pickupSwaps.cooldown["old-2"]; ok {
		t.Fatal("boundary expired cooldown old-2 was not pruned")
	}
	if s.pickupSwaps.cooldown["active"] != 500 {
		t.Fatal("active cooldown was wrongly pruned")
	}
}
