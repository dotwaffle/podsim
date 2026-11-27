package sim

import (
	"errors"
	"math"
	"slices"
	"testing"
)

func TestRecoveryDriveEligibility(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		purpose opPurpose
		owner   serviceHold
		faults  []faultRecord
		want    bool
	}{
		{"cleared recovery", opEmptyRecovery, faultHold, nil, true},
		{"another purpose", opRefuge, faultHold, nil, false},
		{"another owner", opEmptyRecovery, emergencyHold, nil, false},
		{"active pod fault", opEmptyRecovery, faultHold, []faultRecord{{kind: podFault, pod: 0}}, false},
		{"other faults", opEmptyRecovery, faultHold, []faultRecord{{kind: debrisFault}, {kind: podFault, pod: 1}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := Simulation{vehicles: make([]vehicle, 2), faults: tc.faults}
			v := &s.vehicles[0]
			v.Pod.ID, v.destination.ID = "recovering", "berth"
			v.op = operationalDestination{purpose: tc.purpose, owner: tc.owner}
			v.withdrawn = faultHold | emergencyHold
			v.Route, v.routeLengths = []Lane{{SpeedLimit: 10}}, []float64{1}
			drives, err := s.RecoveryDrivesForTest()
			var want []RecoveryDriveForTest
			if tc.want {
				want = []RecoveryDriveForTest{{VehicleID: v.Pod.ID, BaselineTicks: 3}}
			}
			if err != nil || !slices.Equal(drives, want) {
				t.Fatalf("drives %v, error %v, want %v", drives, err, want)
			}
		})
	}
}

func TestRecoveryDriveRequiresEmptyPod(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		occupied bool
		riders   []Request
		want     int
	}{
		{"occupied", true, nil, 0},
		{"riders aboard", false, []Request{{}}, 0},
		{"completed riders", false, []Request{{Completed: true}}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := Simulation{vehicles: make([]vehicle, 1)}
			v := &s.vehicles[0]
			v.Pod.ID, v.destination.ID = "pod", "berth"
			v.Pod.Occupied, v.Riders = tc.occupied, tc.riders
			v.withdrawn = faultHold
			v.op = operationalDestination{purpose: opEmptyRecovery, owner: faultHold}
			drives, err := s.RecoveryDrivesForTest()
			if err != nil || len(drives) != tc.want {
				t.Fatalf("drives %v, error %v, want %d drives", drives, err, tc.want)
			}
		})
	}
}

func TestRecoveryDriveTicks(t *testing.T) {
	t.Parallel()
	// The slow berth is closer. The compact-only berth is faster than both.
	network := Network{
		Nodes: []Node{{ID: "entry"}, {ID: "slow", Position: Point{X: 4}}, {ID: "fast", Position: Point{X: 6.2}}, {ID: "compact", Position: Point{X: 1}}},
		Lanes: []Lane{
			{ID: "slow", From: "entry", To: "slow", SpeedLimit: 1},
			{ID: "fast", From: "entry", To: "fast", SpeedLimit: 10},
			{ID: "compact", From: "entry", To: "compact", SpeedLimit: 20, VehicleClasses: mustClassSet("compact")},
		},
		Stations: []Station{{ID: "s", Entry: "entry", Berths: []Berth{{ID: "slow", Node: "slow"}, {ID: "fast", Node: "fast"}, {ID: "compact", Node: "compact"}}}},
	}
	for _, tc := range []struct {
		name        string
		destination string
		blocked     []bool
		blockBerth  bool
		wantTicks   int
		wantErr     bool
	}{
		{"assigned berth", "berth", nil, false, 95, false},
		{"fastest compatible suffix", "", nil, false, 113, false},
		{"blocked lane", "", []bool{false, true, false}, false, 215, false},
		{"blocked berth", "", nil, true, 215, false},
		{"unreachable", "", []bool{true, true, false}, false, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			indexes := &networkIndexes{network: network, graph: newRouteGraph(network), stationForbidden: network.stationForbidden()}
			s := Simulation{networkIndexes: indexes, vehicles: make([]vehicle, 1)}
			s.blocked.lanes = tc.blocked
			if tc.blockBerth {
				s.blocked.berths = map[resource]bool{{kind: berthResource, id: "fast"}: true}
			}
			v := &s.vehicles[0]
			v.Pod.ID = "pod"
			v.op = operationalDestination{purpose: opEmptyRecovery, owner: faultHold}
			v.withdrawn = faultHold
			v.destinationStation, v.destination.ID = "s", tc.destination
			v.Route = []Lane{{SpeedLimit: 1}, {SpeedLimit: 6}, {SpeedLimit: 3, To: "entry"}}
			// The road takes (10 - 3.16)/6 + 6/3 seconds, or 94.2 ticks.
			// The faster suffix adds 18.6 ticks before rounding.
			v.routeLengths, v.distance = []float64{2, 10, 6}, 5.16
			drives, err := s.RecoveryDrivesForTest()
			if tc.wantErr {
				if !errors.Is(err, ErrUnreachable) {
					t.Fatalf("error %v, want unreachable berth", err)
				}
				return
			}
			want := []RecoveryDriveForTest{{VehicleID: "pod", BaselineTicks: tc.wantTicks}}
			if err != nil || !slices.Equal(drives, want) {
				t.Fatalf("drives %v, error %v, want %v", drives, err, want)
			}
		})
	}
}

func TestRecoveryDriveBankSuffix(t *testing.T) {
	t.Parallel()
	network := bankEntryCostNetwork()
	var want float64
	for i := range network.Lanes {
		lane := &network.Lanes[i]
		switch lane.ID {
		case "b-arrive":
			lane.Control = &Point{X: 500, Y: 400}
		case "b-in":
		default:
			continue
		}
		want += network.Length(*lane) / lane.SpeedLimit
	}
	indexes := &networkIndexes{network: network, graph: newRouteGraph(network), stationForbidden: network.stationForbidden()}
	s := Simulation{networkIndexes: indexes, vehicles: make([]vehicle, 1)}
	v := &s.vehicles[0]
	v.op = operationalDestination{purpose: opEmptyRecovery, owner: faultHold}
	v.withdrawn, v.destinationStation = faultHold, "t"
	v.Route, v.routeLengths, v.distance = []Lane{{To: "b-entry", SpeedLimit: 10}}, []float64{50}, 50
	drives, err := s.RecoveryDrivesForTest()
	if err != nil || len(drives) != 1 || drives[0].BaselineTicks != int(math.Ceil(want*TicksPerSecond)) {
		t.Fatalf("drives %v, error %v, want %.4f seconds from bank b", drives, err, want)
	}
	if s.routeWork != nil || s.routes != nil || s.searchCounters != (searchCounters{}) {
		t.Fatal("observer changed simulation search state")
	}
}

func TestRecoveryDriveArrival(t *testing.T) {
	t.Parallel()
	s, v, release := laneRecoveryShapes()[1].prepare(t)
	id := startFault(t, s, v, 0)
	stepUntil(t, s, "evacuation", func() bool { return v.RidersAboard() == 0 })
	release()
	if err := s.clearFault(id); err != nil {
		t.Fatal(err)
	}
	stepUntil(t, s, "physical recovery arrival", func() bool {
		arrived, held := s.RecoveryDriveStateForTest(v.Pod.ID)
		if !held || arrived != (v.Pod.BerthID != "") {
			t.Fatalf("tick %d, berth %q, observed arrival %t and hold %t", s.tick, v.Pod.BerthID, arrived, held)
		}
		return arrived
	})
	s.Step()
	if _, held := s.RecoveryDriveStateForTest(v.Pod.ID); held {
		t.Fatal("fault hold remains after arrival")
	}
	// A pod that departs empty still names its origin berth.
	v.Pod.Activity = DepartingEmpty
	if arrived, _ := s.RecoveryDriveStateForTest(v.Pod.ID); arrived {
		t.Fatal("origin berth counted as arrival")
	}
}
