package scenarios

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"strings"
	"testing"

	"github.com/dotwaffle/podsim/internal/project"
	"github.com/dotwaffle/podsim/internal/sim"
)

// TestPresetOutputIsPinned pins the JSON form of each preset. A change to a
// generator that changes a preset must also change this test.
func TestPresetOutputIsPinned(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config func() project.Config
		sha256 string
	}{
		{name: "small", config: Small, sha256: "5fa9f29ffb06c3c6b3b3ab44d300dbee369062a960676c16b3a6e419a7ea196a"},
		{name: "busy", config: Busy, sha256: "36d3215166d3a023a8644222dcfc01e796bf3267e9f5a362ad8732e90c945a5a"},
		{name: "parking constrained", config: ParkingConstrained, sha256: "81ad8e19615e4bc4a2f878cc4bb72c7834cffa356a20d7da13fcc5dedb526841"},
		{name: "rail hub", config: RailHub, sha256: "3a6b4edf19c1cd81f8f1c287a6ae475b1e7f3e210261a1b962029ae7c38f0a9b"},
		{name: "rail hub incidents", config: RailHubIncidents, sha256: "75955523c01411ebba73597a1b1577fe9213bb2c7a648512bb6d9f2bfde9343f"},
		{name: "scale 100", config: Scale100, sha256: "cc2dc4cd73cb260e42242c79b19ca7accb8330a1088a203929133226fa8e82d2"},
		{name: "LondonCentral", config: LondonCentral, sha256: "75d01d2273e019867129a2a2839bdc87d63e9b1b1875651f404f78003491aa74"},
		{name: "LondonFull", config: LondonFull, sha256: "a2669dc0cf5eed9ea435e5b2905ea1b84ca781de23d5e0de3ff43f9cf7d12bad"},
		{name: "LondonFull Express", config: LondonFullExpress, sha256: "dec827c5d84d2bc5027203ae0d9720098310d32c5f40b34cb7f9bb2e37a1705d"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			data, err := jsonv2.Marshal(test.config(), json.DefaultOptionsV1())
			if err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(data)
			if got := hex.EncodeToString(sum[:]); got != test.sha256 {
				t.Fatalf("preset SHA-256 = %s, want %s", got, test.sha256)
			}
		})
	}
}

func TestAuditPresetsHaveNoHardConflicts(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config func() project.Config
	}{
		{name: "small", config: Small},
		{name: "busy", config: Busy},
		{name: "parking constrained", config: ParkingConstrained},
		{name: "rail hub", config: RailHub},
		{name: "rail hub incidents", config: RailHubIncidents},
		{name: "scale 100", config: Scale100},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			network := test.config().Network
			if err := layoutError(network, auditPlanarLayout(network)); err != nil {
				t.Fatal(err)
			}
		})
	}
	t.Run("London", func(t *testing.T) {
		t.Parallel()
		var source londonSource
		if err := decodeLondonSource(&source); err != nil {
			t.Fatal(err)
		}
		network := LondonCentral().Network
		conflicts := auditLondonLayout(network, newLondonAuditInput(source))
		if err := layoutError(network, conflicts); err != nil {
			t.Fatal(err)
		}
		// At station scale 1, each heading of Mansion House crosses a
		// guideway or puts its berths nearer to another station. The
		// smaller stations of the default scale clear them.
		if len(conflicts) != 0 {
			t.Fatalf("soft conflicts = %+v, want none", conflicts)
		}
	})
}

func TestAuditPlanarLayout(t *testing.T) {
	t.Parallel()
	node := func(id string, x, y float64) sim.Node {
		return sim.Node{ID: id, Position: sim.Point{X: x, Y: y}}
	}
	lane := func(id, from, to string) sim.Lane {
		return sim.Lane{ID: id, From: from, To: to, StationID: "station-01"}
	}
	nodes := []sim.Node{
		node("a", 0, 0), node("b", 100, 0), node("c", 50, -50), node("d", 50, 50),
		node("e", 0, 10), node("f", 100, 10), node("g", 0, 22), node("h", 100, 22),
	}
	tests := []struct {
		name  string
		lanes []sim.Lane
		// want is the number of hard conflicts.
		want   int
		reason string
	}{
		{name: "crossing", lanes: []sim.Lane{lane("ab", "a", "b"), lane("cd", "c", "d")}, want: 1, reason: `lane "ab" crosses lane "cd"`},
		{name: "nearer than the clearance", lanes: []sim.Lane{lane("ab", "a", "b"), lane("ef", "e", "f")}, want: 1, reason: `lane "ab" is nearer than 12 meters to lane "ef"`},
		{name: "at the clearance", lanes: []sim.Lane{lane("ef", "e", "f"), lane("gh", "g", "h"), lane("ab", "a", "b")}, want: 1},
		{name: "common node", lanes: []sim.Lane{lane("ab", "a", "b"), lane("ac", "a", "c"), lane("cb", "c", "b")}, want: 0},
		{name: "apart", lanes: []sim.Lane{lane("ab", "a", "b"), lane("gh", "g", "h")}, want: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			network := sim.Network{
				Nodes: nodes, Lanes: test.lanes,
				Stations: []sim.Station{{ID: "station-01", Name: "Station 01"}},
			}
			conflicts := auditPlanarLayout(network)
			if len(conflicts) != test.want {
				t.Fatalf("got %d conflicts, want %d: %+v", len(conflicts), test.want, conflicts)
			}
			err := layoutError(network, conflicts)
			if (err != nil) != (test.want > 0) {
				t.Fatalf("layoutError = %v", err)
			}
			if test.reason != "" && !strings.Contains(err.Error(), "station Station 01 (station-01): "+test.reason) {
				t.Fatalf("error %q does not name the station and %q", err, test.reason)
			}
		})
	}
}

// TestAuditBankApproachNearCrossing retains the geometry of the two rejected
// service-study arms. The road misses the bank endpoint but violates clearance.
func TestAuditBankApproachNearCrossing(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name      string
		rowY      float64
		conflicts int
	}{
		{name: "rejected row", rowY: -320, conflicts: 2},
		{name: "row clear of road", rowY: -290, conflicts: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			network := sim.Network{
				Nodes: []sim.Node{
					{ID: "road-exit", Position: sim.Point{X: 848.1436689394465, Y: -935.2284837610192}},
					{ID: "entry", Position: sim.Point{X: 1260, Y: -80}},
					{ID: "arrival-1", Position: sim.Point{X: 1140, Y: -230}},
					{ID: "arrival-2", Position: sim.Point{X: 1140, Y: test.rowY}},
					{ID: "berth", Position: sim.Point{X: 1020, Y: test.rowY}},
				},
				Lanes: []sim.Lane{
					{ID: "road", From: "road-exit", To: "entry", SpeedLimit: 14},
					{ID: "arrival", From: "arrival-1", To: "arrival-2", SpeedLimit: 14, StationID: "hub", StationRole: sim.StationBerthAccessRole},
					{ID: "inlet", From: "arrival-2", To: "berth", SpeedLimit: 14, StationID: "hub", StationRole: sim.StationBerthAccessRole},
				},
				Stations: []sim.Station{{ID: "hub", Name: "Rail Hub"}},
			}
			lanes := newAuditLanes(network)
			if lanes[0].crosses(lanes[1]) || lanes[0].crosses(lanes[2]) {
				t.Fatal("fixture must retain a near-crossing without a segment intersection")
			}
			conflicts := auditPlanarLayout(network)
			if len(conflicts) != test.conflicts {
				t.Fatalf("conflicts = %+v, want %d", conflicts, test.conflicts)
			}
			for _, conflict := range conflicts {
				if conflict.station != "hub" || conflict.first != `lane "road"` || conflict.reason != "is nearer than 12 meters to" {
					t.Fatalf("unexpected conflict: %+v", conflict)
				}
			}
			if err := layoutError(network, conflicts); (err != nil) != (test.conflicts > 0) {
				t.Fatalf("layoutError = %v", err)
			}
		})
	}
}

func TestAuditLondonLayoutFindsConflicts(t *testing.T) {
	t.Parallel()
	var source londonSource
	if err := decodeLondonSource(&source); err != nil {
		t.Fatal(err)
	}
	input := newLondonAuditInput(source)
	tests := []struct {
		name string
		// change moves a node of the London network.
		change func(network *sim.Network)
		want   string
	}{
		{
			name: "core lane across a guideway",
			change: func(network *sim.Network) {
				moveNode(network, "940GZZLUKSX-01-node", nodePosition(*network, laneByID(*network, "940GZZLUKSX-road-in-01").From))
			},
			want: "King's Cross St. Pancras (940GZZLUKSX): lane",
		},
		{
			name: "short road lane",
			change: func(network *sim.Network) {
				portal := nodePosition(*network, laneByID(*network, "940GZZLUKSX-road-in-01").From)
				moveNode(network, "940GZZLUKSX-diverge", add(portal, sim.Point{X: 5}))
			},
			want: `(940GZZLUKSX): road lane "940GZZLUKSX-road-in-01" is 5.0 meters`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			network := LondonCentral().Network
			test.change(&network)
			err := layoutError(network, auditLondonLayout(network, input))
			t.Log(err)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("layoutError = %v, want an error with %q", err, test.want)
			}
		})
	}
}

// TestAuditLondonCoreLaneTouches checks that a core lane conflicts with a
// guideway that it touches, unless the two lanes touch only at a common
// node.
func TestAuditLondonCoreLaneTouches(t *testing.T) {
	t.Parallel()
	node := func(id string, x, y float64) sim.Node {
		return sim.Node{ID: id, Position: sim.Point{X: x, Y: y}}
	}
	guideway := func(id, from, to string) sim.Lane { return sim.Lane{ID: id, From: from, To: to} }
	core := func(from, to string) sim.Lane { return sim.Lane{ID: "core", From: from, To: to, StationID: "station"} }
	nodes := []sim.Node{
		node("west", -50, 0), node("split", 0, 0), node("east", 50, 0),
		node("south", 0, -50), node("north", 0, 50), node("inner-west", -20, 0), node("inner-east", 20, 0), node("north-east", 20, 50),
	}
	split := []sim.Lane{guideway("west-split", "west", "split"), guideway("split-east", "split", "east")}
	whole := []sim.Lane{guideway("west-east", "west", "east")}
	tests := []struct {
		name  string
		lanes []sim.Lane
		want  bool
	}{
		{name: "through a split point", lanes: append(split, core("south", "north")), want: true},
		{name: "end on a guideway", lanes: append(whole, core("split", "north")), want: true},
		{name: "overlap", lanes: append(whole, core("inner-west", "inner-east")), want: true},
		{name: "overlap from a common node", lanes: append(split, core("west", "inner-west")), want: true},
		{name: "common node", lanes: append(split, core("split", "north")), want: false},
		{name: "apart", lanes: append(whole, core("north", "north-east")), want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			network := sim.Network{
				Nodes: nodes, Lanes: test.lanes,
				Stations: []sim.Station{{ID: "station", Name: "Station", Entry: "south", Exit: "north", Berths: []sim.Berth{{ID: "berth", Node: "north"}}}},
			}
			err := layoutError(network, auditLondonLayout(network, londonAuditInput{}))
			if got := err != nil && strings.Contains(err.Error(), `lane "core" crosses guideway`); got != test.want {
				t.Fatalf("layoutError = %v, want a crossing: %t", err, test.want)
			}
		})
	}
}

func nodePosition(network sim.Network, id string) sim.Point {
	node, ok := network.Node(id)
	if !ok {
		panic("unknown node " + id)
	}
	return node.Position
}

func laneByID(network sim.Network, id string) sim.Lane {
	for _, lane := range network.Lanes {
		if lane.ID == id {
			return lane
		}
	}
	panic("unknown lane " + id)
}

func moveNode(network *sim.Network, id string, position sim.Point) {
	for index := range network.Nodes {
		if network.Nodes[index].ID == id {
			network.Nodes[index].Position = position
			return
		}
	}
	panic("unknown node " + id)
}

func TestAuditLondonPairedStationArea(t *testing.T) {
	t.Parallel()
	n := sim.Network{
		Nodes: []sim.Node{
			{ID: "entry", Position: sim.Point{X: 100, Y: 100}},
			{ID: "exit", Position: sim.Point{X: 150, Y: 100}},
			{ID: "platform", Position: sim.Point{X: 125, Y: 126}},
			{ID: "remote", Position: sim.Point{X: 300, Y: 100}},
		},
		Lanes: []sim.Lane{
			{ID: "in", From: "entry", To: "platform", StationID: "a", StationRole: sim.StationBerthAccessRole},
			{ID: "out", From: "platform", To: "exit", StationID: "a", StationRole: sim.StationDepartureRole},
		},
		Stations: []sim.Station{
			{ID: "a", Entry: "entry", Exit: "exit", Berths: []sim.Berth{{ID: "a1", Node: "platform"}}},
			{ID: "b", Name: "Other", Entry: "remote", Exit: "remote", Berths: []sim.Berth{{ID: "b1", Node: "remote"}}},
		},
	}
	input := londonAuditInput{positions: map[string]sim.Point{"a": {X: 125, Y: 126}, "b": {X: 125, Y: 113}}}
	for _, conflict := range auditLondonLayout(n, input) {
		if conflict.station == "a" && conflict.first == "the TfL position of Other" && conflict.soft {
			return
		}
	}
	t.Fatal("the audit missed the mapped position inside the paired platform area")
}
