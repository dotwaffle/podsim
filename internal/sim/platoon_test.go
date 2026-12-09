package sim

import (
	"bytes"
	"cmp"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// platoonMonitor checks the platoon rules after each step. It keeps the
// owners of the step before, so that it can check each change of owner.
type platoonMonitor struct {
	s      *Simulation
	owners map[resource]resourceOwner
	// linked holds each pod that was in a platoon, and largest is the
	// largest platoon.
	linked  map[string]bool
	largest int
	// ownerTicks is the number of ticks between two checks of the owners
	// against the full retention scan. The scan is the slowest check, so
	// the long corridor runs make it less often. Each other check runs at
	// each tick.
	ownerTicks int64
	// speeds holds the speed of each traveling pod after the step before,
	// and wasLinked holds each pod that was linked then.
	speeds    map[string]float64
	wasLinked map[string]bool
	// largestTurn is the largest turn of a link.
	largestTurn float64
}

func newPlatoonMonitor(s *Simulation) *platoonMonitor {
	return &platoonMonitor{s: s, owners: maps.Clone(s.owners), linked: make(map[string]bool), ownerTicks: 1, speeds: make(map[string]float64)}
}

// maxSpeedStep is the largest change of speed in one tick of a linked pod.
// A pod brakes at most at acceleration.
const maxSpeedStep = acceleration/TicksPerSecond + 1e-9

// check verifies the owners against the retention rules, the links, the
// control rule of each link, and each change of owner. A track or junction
// resource can go from one pod to another in one step only when the second
// pod is behind the first in its platoon.
func (m *platoonMonitor) check(t *testing.T) {
	t.Helper()
	s := m.s
	if s.tick%m.ownerTicks == 0 {
		checkIncrementalOwners(t, s)
	}
	links := 0
	for i := range s.vehicles {
		v := &s.vehicles[i]
		if v.follower != 0 && s.vehicles[v.follower-1].link.leader != i+1 {
			t.Fatalf("tick %d: pod %s names a follower that does not name it", s.tick, v.Pod.ID)
		}
		if v.link.leader == 0 {
			if v.follower != 0 {
				m.largest = max(m.largest, platoonLength(s, i))
			}
			continue
		}
		links++
		leader := &s.vehicles[v.link.leader-1]
		m.linked[v.Pod.ID], m.linked[leader.Pod.ID] = true, true
		if leader.follower != i+1 {
			t.Fatalf("tick %d: pod %s names a predecessor that does not name it", s.tick, v.Pod.ID)
		}
		// A run holds no berth access lane and no lane from an entry node
		// of the destination station of either pod. It can hold an entry
		// lane only of the destination station of both pods.
		follower, _ := s.station(v.destinationStation)
		ahead, _ := s.station(leader.destinationStation)
		for index := v.link.lane; index < v.link.lane+v.link.lanes; index++ {
			lane := &v.Route[index]
			if lane.StationRole == StationBerthAccessRole || follower.isEntry(lane.From) || ahead.isEntry(lane.From) ||
				lane.StationRole == StationEntryRole && (lane.StationID != v.destinationStation || lane.StationID != leader.destinationStation) {
				t.Fatalf("tick %d: the link of pod %s holds station lane %s", s.tick, v.Pod.ID, lane.ID)
			}
		}
		if v.Pod.Activity != Traveling || leader.Pod.Activity != Traveling {
			if s.holdsPending(v) {
				t.Fatalf("tick %d: pod %s holds a resource of a pod that stopped traveling", s.tick, v.Pod.ID)
			}
			continue
		}
		if s.holdsPending(v) && v.reservedThrough >= v.blocks.laneFirst(v.link.lane) &&
			(v.reservedThrough > v.link.end || leaderBlock(v, leader, v.link, v.reservedThrough) > leader.reservedThrough) {
			t.Fatalf("tick %d: pod %s holds a cell of a pod ahead and reserved block %d past its predecessor %s",
				s.tick, v.Pod.ID, v.reservedThrough, leader.Pod.ID)
		}
		m.checkCertificate(t, v, leader)
		position := leaderPosition(v, leader, v.link)
		if gap := position - v.distance; gap < v.link.clearance-1e-6 {
			t.Fatalf("tick %d: pod %s is %.6f m behind pod %s, want at least %.6f m", s.tick, v.Pod.ID, gap, leader.Pod.ID, v.link.clearance)
		}
		if excess := v.distance + stoppingDistance(v.Pod.Speed) + v.link.clearance - position - stoppingDistance(leader.Pod.Speed); excess > 1e-6 {
			t.Fatalf("tick %d: the stop point of pod %s is %.6f m past its control limit", s.tick, v.Pod.ID, excess)
		}
	}
	checkNoOvertake(t, s)
	m.checkSpeeds(t)
	if links != s.platoonLinks {
		t.Fatalf("tick %d: %d links, platoonLinks is %d", s.tick, links, s.platoonLinks)
	}
	for r, owner := range s.owners {
		before := m.owners[r]
		if before.isZero() || before == owner || r.kind != trackResource && r.kind != junctionResource {
			continue
		}
		if v := s.ownerVehicle(owner); v == nil || !s.ownerAheadInPlatoon(v, before) {
			t.Fatalf("tick %d: %v went from pod %s to pod %s", s.tick, r, before, owner)
		}
	}
	m.owners = maps.Clone(s.owners)
}

// checkCertificate checks the run of the link of the traveling follower v.
// The link has the turn of its platoon and the clearance of that turn. The
// total turn from the lane of v to the end of the run is within the turn.
// Each pod that owns a resource that v holds is ahead of v in its platoon,
// and it is on the run of v before the end of the run.
func (m *platoonMonitor) checkCertificate(t *testing.T, v, leader *vehicle) {
	t.Helper()
	s, link := m.s, &v.link
	m.largestTurn = max(m.largestTurn, link.turn)
	if leader.link.leader != 0 && leader.link.turn != link.turn || link.clearance != linkClearance(link.turn) || link.turn > platoonMaxTurn {
		t.Fatalf("tick %d: pod %s has turn %v and clearance %v, its predecessor turn %v", s.tick, v.Pod.ID, link.turn, link.clearance, leader.link.turn)
	}
	current, last := v.blocks.routeLane(v.blockIndex), link.lane+link.lanes-1
	if current <= last {
		if turn := s.runTurn(v.Route, current, last); turn > link.turn+platoonTurnSlack {
			t.Fatalf("tick %d: the run of pod %s turns %v from its lane, more than %v", s.tick, v.Pod.ID, turn, link.turn)
		}
	}
	geometry, end := runGeometry(&v.blocks, *link), s.linkEnd(v, *link)
	if legacyGeometry, legacy := legacyLinkEnds(&v.blocks, *link); !runHasTails(&v.blocks, *link) && (legacy != end || legacyGeometry != geometry) {
		t.Fatalf("tick %d: the run of pod %s has no tails and ends at block %d, want %d of the old rule", s.tick, v.Pod.ID, end, legacy)
	}
	for r, releaseAt := range v.routeReleases {
		owner := s.owners[r]
		if owner == podResourceOwner(v.Pod.ID) {
			continue
		}
		if !s.ownerAheadInPlatoon(v, owner) {
			t.Fatalf("tick %d: pod %s holds %v of pod %s, which is not ahead of it in its platoon", s.tick, v.Pod.ID, r, owner)
		}
		if releaseAt+platoonDrainSlack > geometry+1e-9 {
			t.Fatalf("tick %d: pod %s holds %v of pod %s until %v, less than the drain slack before the end of its run at %v", s.tick, v.Pod.ID, r, owner, releaseAt, geometry)
		}
		o := s.ownerVehicle(owner)
		lane := o.blocks.routeLane(o.blockIndex)
		position := math.Inf(1)
		for index := max(current, link.lane); index <= last; index++ {
			if v.Route[index].ID == o.Route[lane].ID {
				position = v.blocks.lanes[index].start + o.distance - o.blocks.lanes[lane].start
				break
			}
		}
		if position < v.distance || position >= geometry {
			t.Fatalf("tick %d: pod %s holds %v of pod %s, which is at %v on its run, outside %v to %v", s.tick, v.Pod.ID, r, owner, position, v.distance, geometry)
		}
	}
}

// legacyLinkEnds is linkEnd before the release test: the last block of
// the run whose end is Clearance and the drain slack before the end of the
// run. It is the same rule as linkEnd for a run of cells with no larger
// tail.
func legacyLinkEnds(blocks *blockList, link platoonLink) (geometry float64, end int) {
	last := link.lane + link.lanes - 1
	terminal := blocks.laneFirst(last+1) - 1
	geometry = blocks.cellEnd(last, terminal-blocks.laneFirst(last))
	lane := last
	first := blocks.laneFirst(link.lane)
	for index := terminal; index >= first; index-- {
		for index < blocks.laneFirst(lane) {
			lane--
		}
		if blocks.cellEnd(lane, index-blocks.laneFirst(lane))+Clearance+platoonDrainSlack <= geometry {
			return geometry, index
		}
	}
	return geometry, -1
}

// runHasTails reports whether a lane of the run of link has a larger tail.
func runHasTails(blocks *blockList, link platoonLink) bool {
	for lane := link.lane; lane < link.lane+link.lanes; lane++ {
		if cells := blocks.lanes[lane].cells; cells.tail != 0 || cells.fromTail != 0 {
			return true
		}
	}
	return false
}

// checkSpeeds checks that no traveling pod that is linked, or was linked
// at the step before, changes its speed by more than maxSpeedStep in one
// tick.
func (m *platoonMonitor) checkSpeeds(t *testing.T) {
	t.Helper()
	speeds := make(map[string]float64, len(m.speeds))
	wasLinked := m.wasLinked
	m.wasLinked = make(map[string]bool, len(wasLinked))
	for i := range m.s.vehicles {
		v := &m.s.vehicles[i]
		if v.Pod.Activity != Traveling {
			continue
		}
		before, ok := m.speeds[v.Pod.ID]
		if ok && (v.linked() || wasLinked[v.Pod.ID]) && math.Abs(v.Pod.Speed-before) > maxSpeedStep {
			t.Fatalf("tick %d: linked pod %s went from %v m/s to %v m/s", m.s.tick, v.Pod.ID, before, v.Pod.Speed)
		}
		speeds[v.Pod.ID] = v.Pod.Speed
		if v.linked() {
			m.wasLinked[v.Pod.ID] = true
		}
	}
	m.speeds = speeds
}

// checkNoOvertake checks that no pod owns a track cell of its lane after
// the cell of the next pod ahead of it on that lane.
func checkNoOvertake(t *testing.T, s *Simulation) {
	t.Helper()
	for i := range s.vehicles {
		v := &s.vehicles[i]
		if v.Pod.Activity != Traveling {
			continue
		}
		var ahead *vehicle
		for j := range s.vehicles {
			q := &s.vehicles[j]
			if q.Pod.Activity == Traveling && q.Pod.LaneID == v.Pod.LaneID && q.Pod.LaneDistance > v.Pod.LaneDistance &&
				(ahead == nil || q.Pod.LaneDistance < ahead.Pod.LaneDistance) {
				ahead = q
			}
		}
		if ahead == nil {
			continue
		}
		cell := ahead.blocks.at(ahead.blockIndex).cell
		for r := range v.routeReleases {
			if r.kind == trackResource && r.id == v.Pod.LaneID && r.cell > cell && s.owners[r] == podResourceOwner(v.Pod.ID) {
				t.Fatalf("tick %d: pod %s owns %v after the cell %d of pod %s ahead of it", s.tick, v.Pod.ID, r, cell, ahead.Pod.ID)
			}
		}
	}
}

// platoonLength returns the number of pods in the platoon that starts at the
// pod at index head.
func platoonLength(s *Simulation, head int) int {
	length := 1
	for index := s.vehicles[head].follower; index != 0; index = s.vehicles[index-1].follower {
		length++
		if length > MaxPlatoonLimit+1 {
			break
		}
	}
	return length
}

func TestPlatoonSettings(t *testing.T) {
	t.Parallel()
	s := newTraffic(t)
	if s.Platooning() != PlatooningOff || s.PlatoonLimit() != MaxPlatoonLimit {
		t.Fatalf("new simulation: mode %d, limit %d", s.Platooning(), s.PlatoonLimit())
	}
	for _, mode := range []Platooning{PlatooningOff - 1, PlatooningVirtual + 1} {
		if err := s.SetPlatooning(mode); err == nil {
			t.Errorf("mode %d is accepted", mode)
		}
	}
	for _, limit := range []int{MinPlatoonLimit - 1, MaxPlatoonLimit + 1} {
		if err := s.SetPlatoonLimit(limit); err == nil {
			t.Errorf("limit %d is accepted", limit)
		}
	}
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPlatoonLimit(MinPlatoonLimit); err != nil {
		t.Fatal(err)
	}
	s.Reset()
	if s.Platooning() != PlatooningVirtual || s.PlatoonLimit() != MinPlatoonLimit {
		t.Fatalf("after reset: mode %d, limit %d", s.Platooning(), s.PlatoonLimit())
	}
}

// TestPlatoonCorridorLinks runs a stopped queue on each feed lane of the
// merge corridor with virtual platoons. The monitor checks the rules at each
// tick. Each queue must link into platoons of the limit.
func TestPlatoonCorridorLinks(t *testing.T) {
	t.Parallel()
	skipLong(t)
	feedHead := corridorFeedLength - 100
	for _, limit := range []int{0, 2, 4} {
		t.Run(fmt.Sprintf("limit %d", limit), func(t *testing.T) {
			t.Parallel()
			got := runMergeCorridor(t, corridorCase{
				side: true, sideDegrees: 30, streams: []string{"main", "side"}, queueHead: feedHead, platoonLimit: limit,
			})
			t.Logf("headway %.3f s, linked %d, largest %d", got.headway, got.linked, got.largest)
			wantLinked := 2 * corridorStreamPods
			if limit == 0 {
				wantLinked = 0
			}
			if got.linked != wantLinked || got.largest != limit {
				t.Fatalf("linked %d pods in platoons of up to %d, want %d in platoons of %d", got.linked, got.largest, wantLinked, limit)
			}
		})
	}
}

// restoreCorridor restores pods at rest on the merge corridor. Each pod has
// a route of three lanes from its feed lane to the destination station.
func restoreCorridor(t *testing.T, network Network, pods []corridorPod) *Simulation {
	t.Helper()
	laneIndex := make(map[string]int, len(network.Lanes))
	for index, lane := range network.Lanes {
		laneIndex[lane.ID] = index
	}
	var fleet []Placement
	state := SavedState{SharedRidePartyLimit: 1}
	routes := make(map[string][]string, len(pods))
	for index, pod := range pods {
		routes[fmt.Sprintf("p%02d", index+1)] = pod.route
	}
	for index, pod := range pods {
		id := fmt.Sprintf("p%02d", index+1)
		fleet = append(fleet, Placement{ID: id, StationID: "dest", BerthID: fmt.Sprintf("dest-%02d", index+1)})
		state.RequestID++
		state.Boarded++
		route := make([]int, len(pod.route))
		for position, lane := range pod.route {
			route[position] = laneIndex[lane]
		}
		state.Pods = append(state.Pods, SavedPod{
			ID: id, Activity: "traveling", Occupied: true, Origin: "origin-1", DestinationStation: pod.station,
			Riders:    []SavedRequest{{SharingConsent: SharedConsent, Service: OnDemandService, ID: state.RequestID, From: "origin", To: pod.station, PartySize: 1, PodID: id}},
			Boardings: []RiderBoarding{{BerthID: "origin-1"}},
			Stops:     []string{pod.station},
			Route:     route, LaneID: pod.route[0], LaneDistance: pod.distance, Distance: pod.distance,
		})
		if pod.leader != "" {
			state.Pods[index].Platoon = savedRunLink(network, pod.route, routes[pod.leader], pod.leader, pod.lanes)
		}
	}
	s, result, err := RestoreState(RestoreStateInput{Network: network, Fleet: fleet, State: state})
	if err != nil {
		t.Fatal(err)
	}
	if result.Tier != RestorePhysical || len(result.Demoted) != 0 {
		t.Fatalf("the pods did not restore in place: %+v", result)
	}
	return s
}

// corridorPod is a pod at rest for restoreCorridor. leader is the ID of
// its saved platoon predecessor, or empty. lanes is the number of lanes in
// the run of the saved link, or 0 for each lane that both routes share.
type corridorPod struct {
	route    []string
	station  string
	distance float64
	leader   string
	lanes    int
}

// savedRunLink returns the saved link of a pod with route follower to the
// pod leader with route ahead, when both pods are on the first lane of
// their routes. The run holds lanes lanes, or each lane that both routes
// share and continue after when lanes is 0. The turn is the total turn of
// the run.
func savedRunLink(network Network, follower, ahead []string, leader string, lanes int) *SavedPlatoonLink {
	if lanes == 0 {
		for lanes+1 < min(len(follower), len(ahead)) && follower[lanes] == ahead[lanes] {
			lanes++
		}
	}
	var sum turnSum
	for _, id := range follower[:lanes] {
		for _, lane := range network.Lanes {
			if lane.ID == id {
				sum = sum.add(newLaneShape(network.Polyline(lane)))
			}
		}
	}
	return &SavedPlatoonLink{Leader: leader, Lanes: lanes, Turn: sum.turn}
}

// forkNetwork returns the merge corridor with a second destination station.
// A branch lane leaves the end of the exit lane at 30 degrees and ends at
// the entry of that station. branchLimit is the speed limit of the branch.
func forkNetwork(branchLimit float64) Network {
	network := mergeCorridor(false, 0)
	radians := math.Pi / 6
	entry := Point{X: corridorExitLength + 2000*math.Cos(radians), Y: -2000 * math.Sin(radians)}
	network.Nodes = append(network.Nodes,
		Node{ID: "fork-entry", Position: entry},
		Node{ID: "fork-berth", Position: Point{X: entry.X + 100, Y: entry.Y - 60}},
		Node{ID: "fork-exit", Position: Point{X: entry.X + 200, Y: entry.Y}})
	network.Lanes = append(network.Lanes,
		Lane{ID: "branch", From: "exit-end", To: "fork-entry", SpeedLimit: branchLimit},
		Lane{ID: "fork-through", From: "fork-entry", To: "fork-exit", SpeedLimit: branchLimit},
		Lane{ID: "fork-in", From: "fork-entry", To: "fork-berth", SpeedLimit: branchLimit},
		Lane{ID: "fork-out", From: "fork-berth", To: "fork-exit", SpeedLimit: branchLimit})
	network.Stations = append(network.Stations, Station{
		ID: "fork", Name: "Fork", Entry: "fork-entry", Exit: "fork-exit", Berths: []Berth{{ID: "fork-1", Node: "fork-berth"}},
	})
	return network
}

// TestPlatoonForkRules checks where links form and where they end. Two pods
// wait on the main lane. The follower links when both routes share the
// next lane and have one speed limit. The link ends before the fork where
// the routes leave each other.
func TestPlatoonForkRules(t *testing.T) {
	t.Parallel()
	skipLong(t)
	head := corridorFeedLength - 100
	toDest := []string{"main", "exit", "approach"}
	toFork := []string{"main", "exit", "branch"}
	tests := []struct {
		name        string
		branchLimit float64
		follower    []string
		station     string
		mode        Platooning
		wantLink    bool
	}{
		{name: "same route", branchLimit: 14, follower: toDest, station: "dest", mode: PlatooningVirtual, wantLink: true},
		{name: "routes fork after the shared lanes", branchLimit: 14, follower: toFork, station: "fork", mode: PlatooningVirtual, wantLink: true},
		{name: "a second speed limit", branchLimit: 10, follower: toFork, station: "fork", mode: PlatooningVirtual, wantLink: true},
		{name: "platooning off", branchLimit: 14, follower: toDest, station: "dest", mode: PlatooningOff},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			s := restoreCorridor(t, forkNetwork(test.branchLimit), []corridorPod{
				{route: toDest, station: "dest", distance: head},
				{route: test.follower, station: test.station, distance: head - corridorQueueGap},
			})
			if err := s.SetPlatooning(test.mode); err != nil {
				t.Fatal(err)
			}
			monitor := newPlatoonMonitor(s)
			linked, released := false, false
			for range 900 * TicksPerSecond {
				s.Step()
				checkTraffic(t, s)
				monitor.check(t)
				follower := &s.vehicles[1]
				if follower.link.leader != 0 {
					linked = true
					if follower.Pod.LaneID == "branch" && s.holdsPending(follower) {
						t.Fatalf("tick %d: the follower holds a cell of its predecessor on the branch", s.tick)
					}
				} else if linked {
					released = true
				}
				if s.completed == 2 {
					break
				}
			}
			if s.completed != 2 {
				t.Fatalf("%d of 2 journeys completed", s.completed)
			}
			if linked != test.wantLink || linked && !released {
				t.Fatalf("linked %v, released %v, want link %v", linked, released, test.wantLink)
			}
		})
	}
}

// TestPlatoonCruisingPodsDoNotLink turns platooning on while two pods run
// at the lane speed limit. No link forms, because neither pod is slow.
func TestPlatoonCruisingPodsDoNotLink(t *testing.T) {
	t.Parallel()
	route := []string{"main", "exit", "approach"}
	s := restoreCorridor(t, mergeCorridor(false, 0), []corridorPod{
		{route: route, station: "dest", distance: 1000},
		{route: route, station: "dest", distance: 800},
	})
	for range 20 * TicksPerSecond {
		s.Step()
	}
	if s.vehicles[0].Pod.Speed < 14 || s.vehicles[1].Pod.Speed < 14 {
		t.Fatalf("pods did not reach the lane speed limit: %v, %v", s.vehicles[0].Pod.Speed, s.vehicles[1].Pod.Speed)
	}
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	for range 60 * TicksPerSecond {
		s.Step()
		if s.platoonLinks != 0 {
			t.Fatalf("tick %d: cruising pods linked", s.tick)
		}
	}
}

// TestPlatoonLinkedPodsCannotDivert checks that divertStart refuses each
// pod in a platoon, the predecessor too. The third pod stays out of the
// platoon, because the platoon limit is 2.
func TestPlatoonLinkedPodsCannotDivert(t *testing.T) {
	t.Parallel()
	route := []string{"main", "exit", "approach"}
	s := restoreCorridor(t, mergeCorridor(false, 0), []corridorPod{
		{route: route, station: "dest", distance: 2000},
		{route: route, station: "dest", distance: 2000 - corridorQueueGap},
		{route: route, station: "dest", distance: 2000 - 2*corridorQueueGap},
	})
	if err := s.SetPlatoonLimit(2); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	s.Step()
	if s.vehicles[1].link.leader != 1 {
		t.Fatal("the second pod did not link to the first")
	}
	for index, want := range []bool{false, false, true} {
		if _, _, ok := s.divertStart(&s.vehicles[index]); ok != want {
			t.Errorf("pod %s: divertStart reports %v, want %v", s.vehicles[index].Pod.ID, ok, want)
		}
	}
}

// TestPlatoonOffEndsLinks turns platooning off while a queue runs in
// platoons. No new link forms, and the links end without a fault while the
// queue moves.
func TestPlatoonOffEndsLinks(t *testing.T) {
	t.Parallel()
	s := restoreCorridor(t, mergeCorridor(false, 0), corridorQueues(corridorFeedLength - 100)[:corridorStreamPods])
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	monitor := newPlatoonMonitor(s)
	links := 0
	for tick := range 90 * TicksPerSecond {
		if tick == 10*TicksPerSecond {
			if s.platoonLinks == 0 {
				t.Fatal("no links formed")
			}
			if err := s.SetPlatooning(PlatooningOff); err != nil {
				t.Fatal(err)
			}
			links = s.platoonLinks
		}
		s.Step()
		checkTraffic(t, s)
		monitor.check(t)
		if tick >= 10*TicksPerSecond {
			if s.platoonLinks > links {
				t.Fatalf("tick %d: a link formed after platooning stopped", s.tick)
			}
			links = s.platoonLinks
		}
	}
	if s.platoonLinks != 0 {
		t.Fatalf("%d links 80 s after platooning stopped", s.platoonLinks)
	}
}

// corridorQueues returns a stopped queue of corridorStreamPods pods on each
// feed lane of the merge corridor, with the first pod of each queue at
// head.
func corridorQueues(head float64) []corridorPod {
	var pods []corridorPod
	for _, feed := range []string{"main", "side"} {
		for position := range corridorStreamPods {
			pods = append(pods, corridorPod{
				route: []string{feed, "exit", "approach"}, station: "dest", distance: head - corridorQueueGap*float64(position),
			})
		}
	}
	return pods
}

// platoonState returns the snapshot of s as JSON with the links of its pods.
func platoonState(t *testing.T, s *Simulation) string {
	t.Helper()
	snapshot, err := jsonv2.Marshal(s.Snapshot(), json.DefaultOptionsV1())
	if err != nil {
		t.Fatal(err)
	}
	links := make([]string, len(s.vehicles))
	for index := range s.vehicles {
		v := &s.vehicles[index]
		links[index] = fmt.Sprintf("%+v %d %v", v.link, v.follower, v.platoonCap)
	}
	return fmt.Sprintf("%s %v %v", snapshot, links, s.owners)
}

// TestPlatoonCloneAndDeterminism checks that a clone of a simulation with
// platoons evolves like its source, and that two runs give the same result.
func TestPlatoonCloneAndDeterminism(t *testing.T) {
	t.Parallel()
	run := func() *Simulation {
		s := restoreCorridor(t, mergeCorridor(true, 30), corridorQueues(corridorFeedLength-100))
		if err := s.SetPlatooning(PlatooningVirtual); err != nil {
			t.Fatal(err)
		}
		return s
	}
	first, second := run(), run()
	for range 20 * TicksPerSecond {
		first.Step()
		second.Step()
	}
	clone := first.Clone()
	if !reflect.DeepEqual(clone.vehicles[1].link, first.vehicles[1].link) || clone.platoonLinks != first.platoonLinks {
		t.Fatal("the clone has other links")
	}
	for range 120 * TicksPerSecond {
		first.Step()
		second.Step()
		clone.Step()
	}
	want := platoonState(t, first)
	if platoonState(t, second) != want {
		t.Fatal("two runs differ")
	}
	if platoonState(t, clone) != want {
		t.Fatal("the clone differs from its source")
	}
}

// TestPlatoonRestore saves the corridor queues while they run in platoons
// and restores them two times. The restore links the pods again with the
// saved links, so each pod keeps its place and each link keeps its
// certificate. Without the links, the followers that hold cells of their
// predecessors lose their places.
func TestPlatoonRestore(t *testing.T) {
	t.Parallel()
	network := mergeCorridor(true, 30)
	s := restoreCorridor(t, network, corridorQueues(corridorFeedLength-100))
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	for range 40 * TicksPerSecond {
		s.Step()
	}
	fleet := make([]Placement, len(s.initial))
	copy(fleet, s.initial)
	restored := roundTrip(t, network, s)
	if restored.platoonLinks != s.platoonLinks || s.platoonLinks == 0 {
		t.Fatalf("%d links after the restore, want %d", restored.platoonLinks, s.platoonLinks)
	}
	restored = roundTrip(t, network, restored)
	if err := restored.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	monitor := newPlatoonMonitor(restored)
	for range 60 * TicksPerSecond {
		restored.Step()
		checkTraffic(t, restored)
		monitor.check(t)
	}
	unlinked := s.ExportState()
	for index := range unlinked.Pods {
		unlinked.Pods[index].Platoon = nil
	}
	_, result, err := RestoreState(RestoreStateInput{Network: network, Fleet: fleet, State: unlinked})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Demoted) == 0 {
		t.Fatal("no pod lost its place without the links")
	}
}

// TestPlatoonSnapshotMembers checks PlatoonID and PlatoonIndex at each
// tick on the merge corridor. The first pod of a platoon has index 1 and
// its own ID. Each follower has the ID of its predecessor's platoon and the
// next index. A pod that is not linked has neither member in its JSON
// form.
func TestPlatoonSnapshotMembers(t *testing.T) {
	t.Parallel()
	s := restoreCorridor(t, mergeCorridor(true, 30), corridorQueues(corridorFeedLength-150))
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	largest := 0
	for range 40 * TicksPerSecond {
		s.Step()
		snapshot := s.Snapshot()
		for index, got := range snapshot.Vehicles {
			v := &s.vehicles[index]
			wantID, wantIndex := "", 0
			switch {
			case v.link.leader != 0:
				ahead := snapshot.Vehicles[v.link.leader-1]
				wantID, wantIndex = ahead.PlatoonID, ahead.PlatoonIndex+1
			case v.follower != 0:
				wantID, wantIndex = got.Pod.ID, 1
			}
			if got.PlatoonID != wantID || got.PlatoonIndex != wantIndex {
				t.Fatalf("tick %d: pod %s has platoon %q at %d, want %q at %d", s.tick, got.Pod.ID, got.PlatoonID, got.PlatoonIndex, wantID, wantIndex)
			}
			if wantID == "" {
				data, err := jsonv2.Marshal(got, json.DefaultOptionsV1())
				if err != nil {
					t.Fatal(err)
				}
				if bytes.Contains(data, []byte("Platoon")) {
					t.Fatalf("tick %d: pod %s is not linked, but its JSON form is %s", s.tick, got.Pod.ID, data)
				}
			}
			largest = max(largest, got.PlatoonIndex)
		}
	}
	if largest != MaxPlatoonLimit {
		t.Fatalf("the largest platoon index is %d, want %d", largest, MaxPlatoonLimit)
	}
}

// roundTrip saves s and restores it in the physical tier with no demoted
// pod. The restored state must save the same links, and each restored link
// must have the certificate of the live link. It returns the restored
// simulation.
func roundTrip(t *testing.T, network Network, s *Simulation) *Simulation {
	t.Helper()
	return roundTripUsing(t, s, func(saved SavedState) (*Simulation, RestoreResult, error) {
		return RestoreState(RestoreStateInput{Network: network, Fleet: s.initial, State: saved})
	})
}

func roundTripUsing(t *testing.T, s *Simulation, restore func(SavedState) (*Simulation, RestoreResult, error)) *Simulation {
	t.Helper()
	saved := s.ExportState()
	restored, result, err := restore(saved)
	if err != nil {
		t.Fatal(err)
	}
	if result.Tier != RestorePhysical || len(result.Demoted) != 0 {
		t.Fatalf("tick %d: the platoons did not restore in place: %+v", s.tick, result)
	}
	again := restored.ExportState()
	for index := range saved.Pods {
		link := saved.Pods[index].Platoon
		if !reflect.DeepEqual(again.Pods[index].Platoon, link) {
			t.Fatalf("tick %d: pod %s saves link %+v after the restore, want %+v", s.tick, saved.Pods[index].ID, again.Pods[index].Platoon, link)
		}
		if link == nil {
			if restored.vehicles[index].link.leader != 0 {
				t.Fatalf("tick %d: pod %s has a link after the restore", s.tick, saved.Pods[index].ID)
			}
			continue
		}
		live := &s.vehicles[index]
		start := len(live.Route) - len(saved.Pods[index].Route)
		want, got := linkCertificate(live, start+link.Lane), linkCertificate(&restored.vehicles[index], link.Lane)
		if got != want {
			t.Fatalf("tick %d: pod %s has certificate %s after the restore, want %s", s.tick, saved.Pods[index].ID, got, want)
		}
		// The restore reserves blocks from the position of each pod, so a
		// pod can hold fewer resources than before. Each resource of
		// another pod that it holds must have the same owner as before.
		after, before := pendingOwners(restored, &restored.vehicles[index]), pendingOwners(s, live)
		for r, owner := range after {
			if before[r] != owner {
				t.Fatalf("tick %d: pod %s holds resources of %v after the restore, want a part of %v", s.tick, saved.Pods[index].ID, after, before)
			}
		}
	}
	return restored
}

// linkCertificate returns the certificate of the link of v with the run
// from route index first: the predecessor, the lanes of the run, the lane
// and cell of the end block, the turn, and the clearance. The end block is
// none when it is before the run.
func linkCertificate(v *vehicle, first int) string {
	var lanes []string
	for _, lane := range v.Route[first : v.link.lane+v.link.lanes] {
		lanes = append(lanes, lane.ID)
	}
	end := "none"
	if v.link.end >= v.blocks.laneFirst(first) {
		lane, cell := v.blocks.cell(v.link.end)
		end = fmt.Sprintf("%s/%d", v.Route[lane].ID, cell)
	}
	return fmt.Sprintf("leader %d, run %v, end %s, turn %v, clearance %v, draining %v",
		v.link.leader, lanes, end, v.link.turn, v.link.clearance, v.link.draining || v.reservedThrough >= v.link.end)
}

// pendingOwners returns the owner of each resource that v holds and that
// another pod owns.
func pendingOwners(s *Simulation, v *vehicle) map[resource]string {
	owners := make(map[resource]string)
	for r := range v.routeReleases {
		if owner := s.owners[r]; owner != podResourceOwner(v.Pod.ID) {
			owners[r] = owner.podID()
		}
	}
	return owners
}

// approachForkNetwork returns the merge corridor with the approach lane
// cut in three lanes, and a branch from the end of the first of them to a
// second station. A route to the destination station has two lanes more
// than the shared lanes, and a route to the fork station has one.
func approachForkNetwork() Network {
	network := mergeCorridor(false, 0)
	for index, lane := range network.Lanes {
		if lane.ID == "approach" {
			network.Lanes[index].To = "approach-mid"
		}
	}
	mid := Point{X: corridorExitLength + corridorApproachLength/4}
	radians := math.Pi / 6
	entry := Point{X: mid.X + 2000*math.Cos(radians), Y: -2000 * math.Sin(radians)}
	network.Nodes = append(network.Nodes,
		Node{ID: "approach-mid", Position: mid}, Node{ID: "approach-end", Position: Point{X: corridorExitLength + corridorApproachLength/2}},
		Node{ID: "fork-entry", Position: entry},
		Node{ID: "fork-berth", Position: Point{X: entry.X + 100, Y: entry.Y - 60}},
		Node{ID: "fork-exit", Position: Point{X: entry.X + 200, Y: entry.Y}})
	network.Lanes = append(network.Lanes,
		Lane{ID: "approach-b", From: "approach-mid", To: "approach-end", SpeedLimit: 14},
		Lane{ID: "approach-c", From: "approach-end", To: "dest-entry", SpeedLimit: 14},
		Lane{ID: "branch", From: "approach-mid", To: "fork-entry", SpeedLimit: 14},
		Lane{ID: "fork-through", From: "fork-entry", To: "fork-exit", SpeedLimit: 14},
		Lane{ID: "fork-in", From: "fork-entry", To: "fork-berth", SpeedLimit: 14},
		Lane{ID: "fork-out", From: "fork-berth", To: "fork-exit", SpeedLimit: 14})
	network.Stations = append(network.Stations, Station{
		ID: "fork", Name: "Fork", Entry: "fork-entry", Exit: "fork-exit", Berths: []Berth{{ID: "fork-1", Node: "fork-berth"}},
	})
	return network
}

// TestPlatoonRestoreMixedRoutes saves a linked pair at the pod route limit:
// the follower saves its whole route and the predecessor a trimmed route.
// The predecessor has passed the second lane of the run, and the follower
// has not. The trimmed route of the predecessor keeps that lane for the
// follower, and then holds the limit exactly. The follower link must not
// move that start back, so the predecessor saves the route of an export
// with no whole route, and the saved run starts at the start of that route.
// The save must restore with the link.
func TestPlatoonRestoreMixedRoutes(t *testing.T) {
	t.Parallel()
	network := approachForkNetwork()
	head := corridorFeedLength - 100
	s := restoreCorridor(t, network, []corridorPod{
		{route: []string{"main", "exit", "approach", "approach-b", "approach-c"}, station: "dest", distance: head},
		{route: []string{"main", "exit", "approach", "branch"}, station: "fork", distance: head - corridorQueueGap},
	})
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	leader, follower := &s.vehicles[0], &s.vehicles[1]
	for range 600 * TicksPerSecond {
		s.Step()
		own, _, _ := leader.savedRouteStart()
		if start := s.savedStart(leader); follower.link.leader == 1 && follower.Pod.LaneID == "exit" && own == 2 && start < own {
			break
		}
	}
	start := s.savedStart(leader)
	limits := newRouteLimits(network)
	limits.pod = len(leader.Route) - start
	if follower.link.leader != 1 || start != 1 || len(follower.Route) != limits.pod {
		t.Fatalf("tick %d: the predecessor route starts at %d, with the link %+v and %d follower lanes", s.tick, start, follower.link, len(follower.Route))
	}
	export := func(budget int) []SavedPod {
		plan := s.planSavedRoutes(limits, budget, nil)
		return []SavedPod{s.exportPod(0, &plan), s.exportPod(1, &plan)}
	}
	trimmed, whole := export(-1), export(math.MaxInt)
	if !reflect.DeepEqual(whole[0], trimmed[0]) || len(whole[0].Route) != limits.pod || !whole[0].RouteTrimmed {
		t.Fatalf("the predecessor saves %+v, want %+v", whole[0], trimmed[0])
	}
	want := &SavedPlatoonLink{Leader: leader.Pod.ID, Lane: 1, Lanes: 2, Turn: follower.link.turn}
	if whole[1].RouteTrimmed || len(whole[1].Route) != len(follower.Route) || !reflect.DeepEqual(whole[1].Platoon, want) {
		t.Fatalf("the follower saves %d lanes, the marker %t, and the link %+v, want the whole route and %+v", len(whole[1].Route), whole[1].RouteTrimmed, whole[1].Platoon, want)
	}
	state := s.ExportState()
	state.Pods = whole
	restored, result, err := RestoreState(RestoreStateInput{Network: network, Fleet: s.initial, State: roundTripState(t, state)})
	if err != nil || !cleanRestore(result) {
		t.Fatalf("the save restores %+v, %v, want each pod in place", result, err)
	}
	if got, want := linkCertificate(&restored.vehicles[1], 1), linkCertificate(follower, 1); got != want {
		t.Fatalf("the follower has the link %s after the restore, want %s", got, want)
	}
}

// TestPlatoonRestoreEndGrant saves a follower in the tick where a grant
// took the end block of its link after the link maintenance, so its
// draining flag is still false. The save keeps that flag, and the restore
// with the saved frontier restores it. The restore before the saved motion
// derives a shorter frontier, so it restores the link draining, as live
// link maintenance finds it in the next tick.
func TestPlatoonRestoreEndGrant(t *testing.T) {
	t.Parallel()
	network := mergeCorridor(true, 30)
	s := restoreCorridor(t, network, corridorQueues(corridorFeedLength-100))
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	follower := -1
	for follower < 0 && s.tick < 900*TicksPerSecond {
		s.Step()
		follower = slices.IndexFunc(s.vehicles, func(v vehicle) bool {
			return v.link.leader != 0 && !v.link.draining && v.reservedThrough >= v.link.end
		})
	}
	if follower < 0 {
		t.Fatal("no grant of an end block")
	}
	state := s.ExportState()
	live := &s.vehicles[follower]
	if link := state.Pods[follower].Platoon; link == nil || link.Draining {
		t.Fatalf("tick %d: pod %s saves the link %+v, want a link that does not drain", s.tick, live.Pod.ID, link)
	}
	input := RestoreStateInput{Network: network, Fleet: s.initial, State: roundTripState(t, state)}
	restored, result, err := RestoreState(input)
	if err != nil || !cleanRestore(result) || restored.vehicles[follower].link != live.link {
		t.Fatalf("restore %+v, %v, with the link %+v, want %+v", result, err, restored.vehicles[follower].link, live.link)
	}
	earlier, _, err := beforeMotion(input, restoreFleets(input, func() (*PreparedNetwork, error) { return PrepareNetwork(network) }))
	if err != nil {
		t.Fatal(err)
	}
	if v := &earlier.vehicles[follower]; v.link.leader == 0 || !v.link.draining || v.reservedThrough >= live.reservedThrough {
		t.Fatalf("the restore before the saved motion has the link %+v and the frontier %d, want a draining link and a frontier before %d", v.link, v.reservedThrough, live.reservedThrough)
	}
	prepare := func() (*PreparedNetwork, error) { return PrepareNetwork(network) }
	saved := state.Pods[follower]
	// A plan at rest with the derived frontier loses the end block, so the
	// link drains. A plan with the saved frontier keeps the saved flag.
	r := placedBefore(t, input, follower)
	leader := r.leaders[follower] - 1
	retry, placed, err := r.planTravelPlacement(follower, leader, r.placementInput(follower, atRestRetry))
	if !placed || err != nil || retry.through >= retry.link.end || !retry.link.draining {
		t.Fatalf("the plan at rest places %t, %v, with the link %+v and the frontier %d", placed, err, retry.link, retry.through)
	}
	kept, placed, err := r.planTravelPlacement(follower, leader, r.placementInput(follower, primaryWhole))
	if !placed || err != nil || kept.through != live.reservedThrough || kept.link.draining {
		t.Fatalf("the primary plan places %t, %v, with the link %+v and the frontier %d", placed, err, kept.link, kept.through)
	}
	// A saved lead past the route is not valid, so it gives no evidence of
	// the grant of the end block, and the link keeps the saved flag.
	invalid := withPod(input.State, follower, func(pod *SavedPod) { pod.ReservedAhead = live.blocks.len() })
	r = placedBefore(t, RestoreStateInput{Network: network, Fleet: s.initial, State: invalid}, follower)
	retry, placed, err = r.planTravelPlacement(follower, leader, r.placementInput(follower, atRestRetry))
	if r.projected[follower] || !placed || err != nil || retry.link.draining {
		t.Fatalf("with a lead that is not valid, the plan at rest places %t, %v, with the link %+v", placed, err, retry.link)
	}
	// One representable distance past an interior block end, the primary
	// frame finds the next block, and the earlier frame snaps back to the
	// block end. The saved lead reaches the end block from the next block
	// only. The projection decodes the frontier in the primary frame, so
	// the restore before the saved motion drains the link. The primary
	// restore keeps the frontier and the saved flag.
	first, _ := routeLaneBlocks(&live.blocks, saved.RouteIndex)
	tie := -1
	for block := live.blockIndex - 1; block >= first && tie < 0; block-- {
		if reservationEnd(&live.blocks, block) < reservationEnd(&live.blocks, block+1) {
			tie = block
		}
	}
	if tie < 0 || live.reservedThrough < live.link.end || live.reservedThrough-(reservationEnd(&live.blocks, tie+1)-reservationEnd(&live.blocks, tie)) >= live.link.end {
		t.Fatalf("no block end behind the follower for the projection: blocks %d to %d, frontier %d, end %d", first, live.blockIndex, live.reservedThrough, live.link.end)
	}
	past := withPod(input.State, follower, func(pod *SavedPod) {
		pod.Distance = math.Nextafter(live.blocks.end(tie), math.Inf(1))
		pod.LaneDistance = pod.Distance - live.blocks.lanes[saved.RouteIndex].start
		pod.ReservedAhead = live.reservedThrough - reservationEnd(&live.blocks, tie+1)
	})
	pastInput := RestoreStateInput{Network: network, Fleet: s.initial, State: past}
	primary, result, err := RestoreState(pastInput)
	if v := &primary.vehicles[follower]; err != nil || !cleanRestore(result) || v.blockIndex != tie+1 || v.reservedThrough != live.reservedThrough || v.link.draining {
		t.Fatalf("the primary restore %+v, %v, is at block %d with the link %+v and the frontier %d, want block %d", result, err, v.blockIndex, v.link, v.reservedThrough, tie+1)
	}
	earlier, _, err = beforeMotion(pastInput, restoreFleets(pastInput, prepare))
	if v := &earlier.vehicles[follower]; err != nil || v.blockIndex != tie || v.reservedThrough >= v.link.end || !v.link.draining {
		t.Fatalf("the restore before the saved motion, %v, is at block %d with the link %+v and the frontier %d, want block %d and a draining link", err, v.blockIndex, v.link, v.reservedThrough, tie)
	}
	// The primary frame of a trimmed route snaps the distance back to the
	// block end, so the saved lead does not reach the end block, and the
	// projection keeps the saved flag.
	trimmed := withPod(past, follower, func(pod *SavedPod) { pod.RouteTrimmed = true })
	for _, test := range []struct {
		name  string
		state SavedState
		want  bool
	}{{"whole", past, true}, {"trimmed", trimmed, false}} {
		r = placedBefore(t, RestoreStateInput{Network: network, Fleet: s.initial, State: test.state}, follower)
		if r.projected[follower] != test.want {
			t.Fatalf("one distance past the block end, the %s route projects the drain %t, want %t", test.name, r.projected[follower], test.want)
		}
	}
}

// TestPlatoonFallbackProjectsOnce saves the end-grant fixture with the
// follower at the speed limit of its lane and its predecessor at rest, so
// that the stop point of the follower is too close to that of its
// predecessor and the first physical restore fails. The
// restore before the saved motion then restores the fleet. The first
// restore projects the draining flag of each saved link once, and the
// second takes those flags, so the follower, which had the grant of the
// end block, drains. Each traveling pod of the second restore places with
// no saved speed, lead, or latch, in the earlier frame.
func TestPlatoonFallbackProjectsOnce(t *testing.T) {
	t.Parallel()
	network := mergeCorridor(true, 30)
	s := restoreCorridor(t, network, corridorQueues(corridorFeedLength-100))
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	follower := -1
	for follower < 0 && s.tick < 900*TicksPerSecond {
		s.Step()
		follower = slices.IndexFunc(s.vehicles, func(v vehicle) bool {
			return v.link.leader != 0 && !v.link.draining && v.reservedThrough >= v.link.end
		})
	}
	if follower < 0 {
		t.Fatal("no grant of an end block")
	}
	leader := s.vehicles[follower].link.leader - 1
	state := withPod(roundTripState(t, s.ExportState()), follower, func(pod *SavedPod) {
		pod.Speed = s.vehicles[follower].blocks.route[pod.RouteIndex].SpeedLimit
	})
	state = withPod(state, leader, func(pod *SavedPod) { pod.Speed = 0 })
	input := RestoreStateInput{Network: network, Fleet: s.initial, State: state}
	projected := make(map[int]int)
	input.linkProjected = func(index int) { projected[index]++ }
	restored, result, err := RestoreState(input)
	if err != nil || !result.EarlierRestore {
		t.Fatalf("restore %+v, %v, want the restore before the saved motion", result, err)
	}
	// The follower had the grant of the end block, so its link drains in
	// the restore before the saved motion, which derives a frontier short
	// of that block.
	if v := &restored.vehicles[follower]; v.link.leader != leader+1 || !v.link.draining || v.reservedThrough >= v.link.end {
		t.Fatalf("the follower restores with the link %+v and the frontier %d, want a draining link to pod %d and a frontier before its end", v.link, v.reservedThrough, leader+1)
	}
	links, leads := 0, 0
	for index, pod := range state.Pods {
		if pod.Platoon != nil {
			links++
			if projected[index] != 1 {
				t.Fatalf("pod %s projects the draining flag of its link %d times, want once", pod.ID, projected[index])
			}
		}
		if pod.ReservedAhead > 0 {
			leads++
		}
	}
	if links == 0 || leads == 0 || len(projected) != links {
		t.Fatalf("%d links and %d saved leads, with the projections %v", links, leads, projected)
	}
	newFleet := restoreFleets(input, func() (*PreparedNetwork, error) { return PrepareNetwork(network) })
	r, _, err := newRestoreEngine(input, newFleet, &earlierEngine{projected: make([]bool, len(state.Pods))})
	if err != nil {
		t.Fatal(err)
	}
	for index := range state.Pods {
		if r.s.vehicles[index].Pod.Activity != Traveling {
			continue
		}
		want := earlierWholeFrame
		if state.Pods[index].RouteTrimmed {
			want = earlierTrimmedFrame
		}
		if in := r.placementInput(index, r.firstPolicy(index)); in.speed != 0 || in.lead != 0 || in.latch != (reversal{}) || in.frame != want {
			t.Fatalf("pod %s places before the saved motion with %+v", state.Pods[index].ID, in)
		}
	}
}

// placedBefore returns the physical restore of input, before the
// placement of the traveling pods, with each traveling pod that
// placeTraveling places before the pod at index placed.
func placedBefore(t *testing.T, input RestoreStateInput, index int) *physicalRestore {
	t.Helper()
	newFleet := restoreFleets(input, func() (*PreparedNetwork, error) { return PrepareNetwork(input.Network) })
	r, _, err := newRestoreEngine(input, newFleet, nil)
	if err != nil {
		t.Fatal(err)
	}
	var order []int
	for pod := range r.state.Pods {
		if r.s.vehicles[pod].Pod.Activity == Traveling {
			order = append(order, pod)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(r.linkDepth(a), r.linkDepth(b)) })
	for _, pod := range order[:slices.Index(order, index)] {
		if _, err := r.placeTravelingPod(pod, r.leaders[pod]-1); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

// TestFailedPlanLeavesThePod plans a placement of the follower of the
// end-grant fixture that cannot stop within its derived frontier. The plan
// fails, and the pod, its predecessor, the claims, and the restore are as
// in a restore that did not plan it. Then the follower places as in that
// restore. A failed plan of the head of the platoon, at its frontier,
// also leaves the head as it was.
func TestFailedPlanLeavesThePod(t *testing.T) {
	t.Parallel()
	network := mergeCorridor(true, 30)
	s := restoreCorridor(t, network, corridorQueues(corridorFeedLength-100))
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	follower := -1
	for follower < 0 && s.tick < 900*TicksPerSecond {
		s.Step()
		follower = slices.IndexFunc(s.vehicles, func(v vehicle) bool {
			return v.link.leader != 0 && !v.link.draining && v.reservedThrough >= v.link.end && v.Pod.Speed > 0
		})
	}
	if follower < 0 {
		t.Fatal("no moving follower at the grant of an end block")
	}
	input := RestoreStateInput{Network: network, Fleet: s.initial, State: roundTripState(t, s.ExportState())}
	planned, reference := placedBefore(t, input, follower), placedBefore(t, input, follower)
	leader := planned.leaders[follower] - 1
	saved := planned.state.Pods[follower]
	input0 := placementInput{frame: wholeFrame, speed: saved.Speed, latch: reversal{lane: saved.ReversalLane, ticks: saved.ReversalTicks}}
	if _, placed, err := planned.planTravelPlacement(follower, leader, input0); placed || err != nil {
		t.Fatalf("the plan at speed %v with the derived frontier placed %t, %v, want a failed plan", saved.Speed, placed, err)
	}
	same := func(stage string) {
		t.Helper()
		switch {
		case !reflect.DeepEqual(planned.s.vehicles[follower], reference.s.vehicles[follower]):
			t.Fatalf("%s: the follower differs", stage)
		case !reflect.DeepEqual(planned.s.vehicles[leader], reference.s.vehicles[leader]):
			t.Fatalf("%s: the predecessor differs", stage)
		case !maps.Equal(planned.s.owners, reference.s.owners) || planned.s.platoonLinks != reference.s.platoonLinks:
			t.Fatalf("%s: the claims or the links differ", stage)
		case !slices.Equal(planned.latchDropped, reference.latchDropped) || !slices.Equal(planned.atRest, reference.atRest):
			t.Fatalf("%s: the restore differs", stage)
		}
	}
	same("after the failed plan")
	for _, r := range []*physicalRestore{planned, reference} {
		if placed, err := r.placeTravelingPod(follower, leader); !placed || err != nil {
			t.Fatalf("the follower places %t, %v", placed, err)
		}
	}
	same("after the placement")

	// The head of the platoon has no predecessor, and no restore looked
	// up its blocks before its plan. A lead past its route fails the plan
	// at the frontier, after the decoder has read the blocks.
	head := leader
	planned, reference = placedBefore(t, input, head), placedBefore(t, input, head)
	if planned.leaders[head] != 0 {
		t.Fatalf("the predecessor of the follower has a predecessor %d", planned.leaders[head])
	}
	invalid := placementInput{frame: wholeFrame, lead: planned.s.vehicles[head].blocks.len()}
	if _, placed, err := planned.planTravelPlacement(head, -1, invalid); placed || err != nil {
		t.Fatalf("the plan of the head with a lead past its route placed %t, %v, want a failed plan", placed, err)
	}
	if !reflect.DeepEqual(planned.s.vehicles[head], reference.s.vehicles[head]) {
		t.Fatal("the failed plan changed the head")
	}
}

// TestPlatoonRestoreRoundTrip saves and restores a platoon of two pods at
// every fifth tick, while the follower shares cells, while it drains before
// the fork where the routes leave each other, and after its link ends.
// Each restore must keep the certificate, and a second restore too.
func TestPlatoonRestoreRoundTrip(t *testing.T) {
	t.Parallel()
	network := forkNetwork(14)
	toFork, toDest := []string{"exit", "branch"}, []string{"exit", "approach"}
	s := restoreCorridor(t, network, []corridorPod{
		{route: toFork, station: "fork", distance: corridorExitLength - 300, leader: "p02"},
		{route: toDest, station: "dest", distance: corridorExitLength - 280},
	})
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	prepared, err := PrepareNetwork(network)
	if err != nil {
		t.Fatal(err)
	}
	restore := func(saved SavedState) (*Simulation, RestoreResult, error) {
		return prepared.RestoreState(PreparedRestoreInput{Fleet: s.initial, State: saved})
	}
	follower := &s.vehicles[0]
	phases := make(map[string]bool)
	for tick := range 120 * TicksPerSecond {
		s.Step()
		phase := "after"
		if follower.link.leader != 0 {
			phase = "sharing"
			if follower.reservedThrough >= follower.link.end && s.holdsPending(follower) {
				phase = "draining"
			}
		}
		if tick%5 == 0 && follower.Pod.Activity == Traveling {
			phases[phase] = true
			roundTripUsing(t, roundTripUsing(t, s, restore), restore)
		}
	}
	if len(phases) != 3 {
		t.Fatalf("round trips in phases %v, want sharing, draining and after", phases)
	}
}

// TestPlatoonRestoreMaxTurn forms a link before a bend of about 120
// degrees, saves it and restores it two times. The restore must keep the
// pods in place and the certificate. In the first case, the bend is a
// little less than platoonMaxTurn, and the run holds it. In the second
// case, the bend is more than platoonMaxTurn by less than
// platoonTurnSlack, and the run ends before it.
func TestPlatoonRestoreMaxTurn(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name  string
		bend  Point
		lanes int
	}{
		{name: "within the maximum", bend: Point{X: 100 * math.Cos(platoonMaxTurn-1e-12), Y: 100 * math.Sin(platoonMaxTurn-1e-12)}, lanes: 2},
		{name: "within the slack", bend: Point{X: -50.0000000433, Y: 86.6025403534}, lanes: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			lanes := []geometryLane{{to: Point{}}, {to: test.bend}, {to: Point{X: 2 * test.bend.X, Y: 2 * test.bend.Y}}}
			network := geometryNetwork(Point{X: -500}, lanes, 2)
			s := restoreGeometry(t, network, len(lanes), 2, 440, 60)
			if err := s.SetPlatooning(PlatooningVirtual); err != nil {
				t.Fatal(err)
			}
			follower := &s.vehicles[1]
			linked := 0
			for tick := range 60 * TicksPerSecond {
				s.Step()
				if follower.link.leader == 0 {
					continue
				}
				if linked == 0 && follower.link.lanes != test.lanes || follower.link.turn > platoonMaxTurn {
					t.Fatalf("tick %d: link of %d lanes with turn %v, want %d lanes and a turn within %v",
						tick, follower.link.lanes, follower.link.turn, test.lanes, platoonMaxTurn)
				}
				linked++
				if tick%5 == 0 {
					roundTrip(t, network, roundTrip(t, network, s))
				}
			}
			if linked == 0 {
				t.Fatal("the pods did not link")
			}
		})
	}
}

// TestPlatoonDrainExtends runs a link whose run grows after it drains. The
// first lane curves by 60 degrees, and the next lane is straight and 40 m
// long. The lane after it turns by about 52 degrees, and it starts past
// the horizon when the link forms. So the run holds the first two lanes,
// with the turn of the curve. The follower reserves the end block before it
// leaves the curve, and the link drains. The third lane cannot join yet,
// because the turn from the curve to it is more than the turn of the link.
// On the straight lane, the turn to the third lane is within the turn of
// the link, so the run grows, the end block moves, and the link shares
// again. A cell that a pod outside the fleet holds for 20 s stops the
// predecessor, so the follower closes up and holds its cells while the
// link drains. A save and a restore while the link drains must keep the
// phase and the certificate, and the restored link must grow to the same
// certificate. The restore starts each pod from a stop, so the restored
// link grows at a later tick. The save is at a tick when the follower is
// in the last block of the curve. There the restore reserves the same
// blocks as the live pod, so the follower keeps the resources of the
// predecessor that it holds.
func TestPlatoonDrainExtends(t *testing.T) {
	t.Parallel()
	const bend = math.Pi/3 + 0.9
	corner := Point{X: 250}
	curveEnd := Point{X: 250 + 250*math.Cos(math.Pi/3), Y: 250 * math.Sin(math.Pi/3)}
	straightEnd := Point{X: curveEnd.X + 40*math.Cos(math.Pi/3), Y: curveEnd.Y + 40*math.Sin(math.Pi/3)}
	turnEnd := Point{X: straightEnd.X + 200*math.Cos(bend), Y: straightEnd.Y + 200*math.Sin(bend)}
	lastEnd := Point{X: turnEnd.X + 100*math.Cos(bend), Y: turnEnd.Y + 100*math.Sin(bend)}
	lanes := []geometryLane{{to: curveEnd, control: &corner}, {to: straightEnd}, {to: turnEnd}, {to: lastEnd}}
	network := geometryNetwork(Point{}, lanes, 2)
	s := restoreGeometry(t, network, len(lanes), 2, 200, 60)
	leader, follower := &s.vehicles[0], &s.vehicles[1]
	var stop []resource
	for _, b := range leader.blocks.span(0, leader.blocks.len()) {
		if b.end > 300 {
			for _, r := range b.resources {
				if r.kind == trackResource {
					stop = append(stop, r)
					s.owners[r] = podResourceOwner("blocker")
				}
			}
			break
		}
	}
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	var restored *Simulation
	var grown string
	for range 120 * TicksPerSecond {
		if s.tick == 20*TicksPerSecond {
			for _, r := range stop {
				delete(s.owners, r)
			}
		}
		s.Step()
		if follower.link.leader == 0 {
			continue
		}
		draining := follower.link.draining || follower.reservedThrough >= follower.link.end
		if restored == nil && draining && s.holdsPending(follower) && follower.blockIndex+1 == follower.blocks.laneFirst(1) {
			if follower.link.lanes != 2 {
				t.Fatalf("tick %d: the link drains with %d lanes, want 2", s.tick, follower.link.lanes)
			}
			restored = roundTrip(t, network, roundTrip(t, network, s))
		}
		if restored != nil && follower.link.lanes > 2 && !draining {
			grown = linkCertificate(follower, follower.link.lane)
			break
		}
	}
	if grown == "" {
		t.Fatalf("the link did not drain and grow, restored %v", restored != nil)
	}
	// The saved state does not keep the mode.
	if err := restored.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	again := &restored.vehicles[1]
	for range 120 * TicksPerSecond {
		restored.Step()
		if again.link.leader == 0 {
			t.Fatalf("tick %d: the restored link ended", restored.tick)
		}
		if again.link.lanes > 2 {
			if got := linkCertificate(again, again.link.lane); got != grown {
				t.Fatalf("tick %d: the restored link grew to %s, want %s", restored.tick, got, grown)
			}
			return
		}
	}
	t.Fatal("the restored link did not grow")
}

// TestPlatoonFollowerStaysBehind restores a linked pair that shares a
// cell of the exit lane. The follower has the lower pod ID, so its
// admission request comes first. It must not reserve a free cell before
// its predecessor does, because then each pod waits for the other. In the
// first case, the next cell is the last cell before the fork where the
// routes separate. In the second case, a third pod holds the next cell and
// then leaves.
func TestPlatoonFollowerStaysBehind(t *testing.T) {
	t.Parallel()
	skipLong(t)
	toFork, toDest := []string{"exit", "branch"}, []string{"exit", "approach"}
	tests := []struct {
		name string
		pods []corridorPod
	}{
		{name: "at the fork", pods: []corridorPod{
			{route: toFork, station: "fork", distance: corridorExitLength - 53, leader: "p02"},
			{route: toDest, station: "dest", distance: corridorExitLength - 40},
		}},
		{name: "behind a pod that leaves", pods: []corridorPod{
			{route: toDest, station: "dest", distance: 3015, leader: "p02"},
			{route: toDest, station: "dest", distance: 3028},
			{route: toDest, station: "dest", distance: 3050},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			s := restoreCorridor(t, forkNetwork(14), test.pods)
			if s.platoonLinks != 1 {
				t.Fatalf("%d links after the restore, want 1", s.platoonLinks)
			}
			if err := s.SetPlatooning(PlatooningVirtual); err != nil {
				t.Fatal(err)
			}
			monitor := newPlatoonMonitor(s)
			for range 900 * TicksPerSecond {
				s.Step()
				checkTraffic(t, s)
				monitor.check(t)
				if s.completed == len(test.pods) {
					return
				}
			}
			t.Fatalf("%d of %d journeys completed", s.completed, len(test.pods))
		})
	}
}

// TestPlatoonRestoreBeforeATurn restores a platoon that stopped close
// together near the end of a straight lane. The next lane turns by 90
// degrees. The run of the saved link holds only the straight lane, so its
// clearance is 12.01 m. The restore must keep that link, and not plan a
// run with the turn, because the pods are 13 m apart, less than the
// clearance of 16.98 m for the turn. A second restore must give the same
// links and positions.
func TestPlatoonRestoreBeforeATurn(t *testing.T) {
	t.Parallel()
	network := mergeCorridor(false, 0)
	network.Nodes = append(network.Nodes, Node{ID: "corner", Position: Point{X: corridorExitLength, Y: 1000}})
	for index := range network.Lanes {
		if network.Lanes[index].ID == "approach" {
			network.Lanes[index].From = "corner"
		}
	}
	network.Lanes = append(network.Lanes, Lane{ID: "rise", From: "exit-end", To: "corner", SpeedLimit: 14})
	route := []string{"exit", "rise", "approach"}
	s := restoreCorridor(t, network, []corridorPod{
		{route: route, station: "dest", distance: corridorExitLength - 113, leader: "p02", lanes: 1},
		{route: route, station: "dest", distance: corridorExitLength - 100},
	})
	follower := &s.vehicles[0]
	if follower.link.leader != 2 || follower.link.clearance > 13 {
		t.Fatalf("link %+v after the restore, want predecessor p02 and a clearance of less than 13 m", follower.link)
	}
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	monitor := newPlatoonMonitor(s)
	for range TicksPerSecond {
		s.Step()
		checkTraffic(t, s)
		monitor.check(t)
	}
	if follower.link.leader != 2 || follower.Pod.LaneID != "exit" {
		t.Fatalf("pod p01 has predecessor %d on lane %s before the save, want p02 on exit", follower.link.leader, follower.Pod.LaneID)
	}
	saved := s.ExportState()
	restored, result, err := RestoreState(RestoreStateInput{Network: network, Fleet: s.initial, State: saved})
	if err != nil {
		t.Fatal(err)
	}
	if result.Tier != RestorePhysical || len(result.Demoted) != 0 {
		t.Fatalf("the platoon did not restore in place: %+v", result)
	}
	for index := range s.vehicles {
		before, after := &s.vehicles[index], &restored.vehicles[index]
		if after.link.leader != before.link.leader || after.Pod.LaneID != before.Pod.LaneID || after.Pod.LaneDistance != before.Pod.LaneDistance {
			t.Fatalf("pod %s: predecessor %d at %s %.3f m after the restore, want %d at %s %.3f m", before.Pod.ID,
				after.link.leader, after.Pod.LaneID, after.Pod.LaneDistance, before.link.leader, before.Pod.LaneID, before.Pod.LaneDistance)
		}
	}
}

// TestPlatoonRestoreRejectsBadLinks checks that the physical restore fails
// for platoon links that are not valid.
func TestPlatoonRestoreRejectsBadLinks(t *testing.T) {
	t.Parallel()
	network := mergeCorridor(true, 30)
	route, side := []string{"main", "exit", "approach"}, []string{"side", "exit", "approach"}
	var pods []corridorPod
	for position := range 6 {
		pods = append(pods, corridorPod{route: route, station: "dest", distance: 2900 - corridorQueueGap*float64(position)})
	}
	pods = append(pods, corridorPod{route: side, station: "dest", distance: 2900}, corridorPod{route: side, station: "dest", distance: 2900 - corridorQueueGap})
	s := restoreCorridor(t, network, pods)
	base := s.ExportState()
	straight := func(leader string) *SavedPlatoonLink { return &SavedPlatoonLink{Leader: leader, Lanes: 2} }
	tests := []struct {
		name  string
		links map[int]*SavedPlatoonLink
		// distance moves a pod on its lane, and speed sets its speed.
		distance map[int]float64
		speed    map[int]float64
		// want is in the physical error, or empty.
		want string
	}{
		{name: "an unknown pod", links: map[int]*SavedPlatoonLink{1: straight("p99")}},
		{name: "the pod itself", links: map[int]*SavedPlatoonLink{1: straight("p02")}},
		{name: "two followers", links: map[int]*SavedPlatoonLink{1: straight("p01"), 2: straight("p01")}},
		{name: "a loop", links: map[int]*SavedPlatoonLink{0: straight("p02"), 1: straight("p01")}},
		{name: "a platoon of five", links: map[int]*SavedPlatoonLink{1: straight("p01"), 2: straight("p02"), 3: straight("p03"), 4: straight("p04")}},
		{name: "a run with the last lane", links: map[int]*SavedPlatoonLink{1: {Leader: "p01", Lanes: 3}}},
		{name: "a run past the route", links: map[int]*SavedPlatoonLink{1: {Leader: "p01", Lane: 1, Lanes: 2}}},
		{name: "no run", links: map[int]*SavedPlatoonLink{1: {Leader: "p01"}}},
		{name: "a run on other lanes", links: map[int]*SavedPlatoonLink{1: {Leader: "p01", LeaderLane: 1, Lanes: 1}}},
		{name: "a turn past the limit", links: map[int]*SavedPlatoonLink{1: {Leader: "p01", Lanes: 2, Turn: 2.1}}},
		{name: "a negative turn", links: map[int]*SavedPlatoonLink{1: {Leader: "p01", Lanes: 2, Turn: -0.1}}},
		{name: "a run that turns more", links: map[int]*SavedPlatoonLink{7: straight("p07")}},
		{name: "two turns", links: map[int]*SavedPlatoonLink{1: straight("p01"), 2: {Leader: "p02", Lanes: 2, Turn: 0.5}}},
		{name: "pods closer than the clearance", links: map[int]*SavedPlatoonLink{1: {Leader: "p01", Lanes: 2, Turn: math.Pi / 2}}, distance: map[int]float64{1: 2887}},
		// The stop points of p01 and p02 are too close. The restore before
		// the saved motion also fails, at the gap of p03, and its error
		// decides (restore speed proposal, section 4.2).
		{
			name: "stop points closer than the clearance", links: map[int]*SavedPlatoonLink{1: straight("p01"), 2: straight("p02")},
			distance: map[int]float64{2: 2900 - corridorQueueGap - 1}, speed: map[int]float64{1: 14}, want: "pod p03: the pod is 1.000000 m behind",
		},
		{name: "a lane index past the route", links: map[int]*SavedPlatoonLink{1: {Leader: "p01", Lane: math.MaxInt, Lanes: 1}}},
		{name: "a predecessor lane index past the route", links: map[int]*SavedPlatoonLink{1: {Leader: "p01", LeaderLane: math.MaxInt, Lanes: 1}}},
		{name: "a run of too many lanes", links: map[int]*SavedPlatoonLink{1: {Leader: "p01", Lanes: math.MaxInt}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			state := base
			state.Pods = make([]SavedPod, len(base.Pods))
			copy(state.Pods, base.Pods)
			for index, link := range test.links {
				state.Pods[index].Platoon = link
			}
			for index, distance := range test.distance {
				state.Pods[index].LaneDistance, state.Pods[index].Distance = distance, distance
			}
			for index, speed := range test.speed {
				state.Pods[index].Speed = speed
			}
			_, result, err := RestoreState(RestoreStateInput{Network: network, Fleet: s.initial, State: state})
			if err != nil {
				t.Fatal(err)
			}
			if result.Tier != RestoreLogical || result.PhysicalError == nil || !strings.Contains(result.PhysicalError.Error(), test.want) {
				t.Fatalf("tier %s, physical error %v, want %q in it", result.Tier, result.PhysicalError, test.want)
			}
			t.Log(result.PhysicalError)
		})
	}
}

// TestPlatoonMixedSpeeds verifies that a virtual platoon forms and stays
// safe across a route whose downstream lane has a lower speed limit (14 m/s
// to 5 m/s and 14 m/s to 1 m/s). speedBeforeLane decelerates the leader
// smoothly ahead of the lower-speed lane, so the follower maintains braking
// clearance and physical state restores succeed before and during deceleration.
func TestPlatoonMixedSpeeds(t *testing.T) {
	t.Parallel()
	for _, limit := range []float64{5, 1} {
		t.Run(fmt.Sprintf("14_to_%g", limit), func(t *testing.T) {
			t.Parallel()
			network := mergeCorridor(false, 0)
			for index := range network.Lanes {
				if network.Lanes[index].ID == "exit" {
					network.Lanes[index].SpeedLimit = limit
				}
			}
			route := []string{"main", "exit", "approach"}
			s := restoreCorridor(t, network, []corridorPod{
				{route: route, station: "dest", distance: corridorFeedLength - 200},
				{route: route, station: "dest", distance: corridorFeedLength - 200 - corridorQueueGap},
			})
			if err := s.SetPlatooning(PlatooningVirtual); err != nil {
				t.Fatal(err)
			}
			leader, follower := &s.vehicles[0], &s.vehicles[1]
			monitor := newPlatoonMonitor(s)
			var linked, slowed, restoredBefore, restoredDuring bool
			for range 3000 {
				s.Step()
				monitor.check(t)
				checkTraffic(t, s)
				if follower.link.leader != 0 {
					linked = true
					if !restoredBefore && leader.Pod.Speed > 13 {
						restoredBefore = true
						checkMixedSpeedRestore(t, network, s)
					}
					if !restoredDuring && leader.Pod.Speed < 10 && leader.Pod.Speed > limit+0.5 {
						restoredDuring = true
						checkMixedSpeedRestore(t, network, s)
					}
				}
				if leader.Pod.LaneID == "exit" && leader.Pod.Speed <= limit+0.05 {
					slowed = true
					break
				}
			}
			if !linked {
				t.Fatal("mixed-speed pods never linked into a virtual platoon")
			}
			if !slowed {
				t.Fatalf("leader did not reach low-speed exit lane (lane=%s speed=%g)", leader.Pod.LaneID, leader.Pod.Speed)
			}
			if !restoredBefore || !restoredDuring {
				t.Fatalf("expected physical restores before (%t) and during (%t) deceleration", restoredBefore, restoredDuring)
			}
		})
	}
}

func checkMixedSpeedRestore(t *testing.T, network Network, s *Simulation) {
	t.Helper()
	restored, result, err := RestoreState(RestoreStateInput{Network: network, Fleet: s.initial, State: roundTripState(t, s.ExportState())})
	if err != nil {
		t.Fatal(err)
	}
	if result.Tier != RestorePhysical || result.PhysicalError != nil {
		t.Fatalf("tier %s, physical error %v, want physical restore", result.Tier, result.PhysicalError)
	}
	if err := restored.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	if restored.LinkedPods() != s.LinkedPods() {
		t.Fatalf("restored linked pods = %d, want %d", restored.LinkedPods(), s.LinkedPods())
	}
	monitor := newPlatoonMonitor(restored)
	for range 60 {
		restored.Step()
		monitor.check(t)
		checkTraffic(t, restored)
	}
}

// TestPlatoonBraking links a stopped follower to a predecessor that
// moves at 6 m/s. Then the predecessor runs at the speed limit and stops
// at a cell that a pod outside the fleet holds, so it brakes as hard as it
// can. The monitor checks at each tick that no linked pod changes its
// speed by more than one braking step, and that the follower keeps the
// clearance to the predecessor and to its stop point.
func TestPlatoonBraking(t *testing.T) {
	t.Parallel()
	route := []string{"main", "exit", "approach"}
	s := restoreCorridor(t, mergeCorridor(false, 0), []corridorPod{
		{route: route, station: "dest", distance: 380},
		{route: route, station: "dest", distance: 328},
	})
	leader, follower := &s.vehicles[0], &s.vehicles[1]
	// The main lane has cells of 30 m. Cell 11 holds the follower until
	// the link forms, and cell 40 stops the predecessor at 1,200 m.
	wait, stop := resource{kind: trackResource, id: "main", cell: 11}, resource{kind: trackResource, id: "main", cell: 40}
	s.owners[wait], s.owners[stop] = podResourceOwner("blocker"), podResourceOwner("blocker")
	monitor := newPlatoonMonitor(s)
	// The pod outside the fleet is not in the retention rules.
	monitor.ownerTicks = math.MaxInt64
	braking := 0.0
	for tick := range 90 * TicksPerSecond {
		if tick == 3*TicksPerSecond {
			if follower.Pod.Speed != 0 || leader.Pod.Speed < 5 {
				t.Fatalf("speeds %v and %v before the link, want 0 and at least 5 m/s", follower.Pod.Speed, leader.Pod.Speed)
			}
			delete(s.owners, wait)
			delete(monitor.owners, wait)
			if err := s.SetPlatooning(PlatooningVirtual); err != nil {
				t.Fatal(err)
			}
		}
		speed := leader.Pod.Speed
		s.Step()
		braking = max(braking, speed-leader.Pod.Speed)
		checkTraffic(t, s)
		monitor.check(t)
		if tick == 3*TicksPerSecond && follower.link.leader != 1 {
			t.Fatal("the follower did not link")
		}
	}
	if follower.link.leader != 1 || leader.Pod.Speed != 0 || follower.Pod.Speed != 0 || braking < 0.9*acceleration/TicksPerSecond {
		t.Fatalf("link %d, speeds %v and %v, largest braking step %v", follower.link.leader, leader.Pod.Speed, follower.Pod.Speed, braking)
	}
	if gap := leader.distance - follower.distance; gap > follower.link.clearance+1 {
		t.Fatalf("the follower stopped %.3f m behind, want close to the clearance %.3f m", gap, follower.link.clearance)
	}
}

// TestPlatoonLongJunctionRun runs a queue on each feed of the 15 degree
// merge. The junction resource of the merge covers several cells of each
// feed, so a reservation goes through all of them at once. A follower
// shares only a full reservation before the end block of its link. The
// monitor checks the owners at each tick. A save and a restore at each
// tenth tick must keep each pod in place. A predecessor that passed the
// end of the feed can still hold the junction section of the merge, which
// its follower on the feed shares.
func TestPlatoonLongJunctionRun(t *testing.T) {
	t.Parallel()
	var pods []corridorPod
	for _, feed := range []string{"main", "side"} {
		for position := range 6 {
			pods = append(pods, corridorPod{
				route: []string{feed, "exit", "approach"}, station: "dest", distance: corridorFeedLength - 100 - corridorQueueGap*float64(position),
			})
		}
	}
	network := mergeCorridor(true, 15)
	s := restoreCorridor(t, network, pods)
	if err := s.SetPlatooning(PlatooningVirtual); err != nil {
		t.Fatal(err)
	}
	prepared, err := PrepareNetwork(network)
	if err != nil {
		t.Fatal(err)
	}
	restore := func(saved SavedState) (*Simulation, RestoreResult, error) {
		return prepared.RestoreState(PreparedRestoreInput{Fleet: s.initial, State: saved})
	}
	monitor := newPlatoonMonitor(s)
	for tick := range 120 * TicksPerSecond {
		s.Step()
		checkTraffic(t, s)
		monitor.check(t)
		if tick%10 == 0 {
			roundTripUsing(t, roundTripUsing(t, s, restore), restore)
		}
		entered := 0
		for i := range s.vehicles {
			if s.vehicles[i].Pod.LaneID == "exit" || s.vehicles[i].Pod.LaneID == "approach" {
				entered++
			}
		}
		if entered == len(pods) {
			if len(monitor.linked) == 0 {
				t.Fatal("no pod linked")
			}
			return
		}
	}
	t.Fatal("the queues did not pass the merge")
}

// TestPlatoonReturnWaits checks the grant rule for a route that passes a
// node again. The predecessor asks for a block with a resource that it
// kept from an earlier block and that its follower also holds. The grant
// must wait, because the predecessor would keep the resource past the run
// of the follower. It goes on when the follower no longer holds it.
func TestPlatoonReturnWaits(t *testing.T) {
	t.Parallel()
	route := []string{"main", "exit", "approach"}
	s := restoreCorridor(t, mergeCorridor(false, 0), []corridorPod{
		{route: route, station: "dest", distance: 1000, leader: "p02"},
		{route: route, station: "dest", distance: 1020},
	})
	follower, leader := &s.vehicles[0], &s.vehicles[1]
	if follower.link.leader != 2 {
		t.Fatal("the pods did not restore linked")
	}
	next := leader.reservedThrough + 1
	r := leader.blocks.at(next).resources[0]
	leader.routeReleases[r], follower.routeReleases[r] = leader.distance+1, follower.distance+1
	s.grant(intent{index: 1, block: next})
	if leader.reservedThrough >= next || leader.Pod.BlockedBy != follower.Pod.ID {
		t.Fatalf("the predecessor reserved through %d, blocked by %q", leader.reservedThrough, leader.Pod.BlockedBy)
	}
	delete(follower.routeReleases, r)
	s.grant(intent{index: 1, block: next})
	if leader.reservedThrough < next {
		t.Fatal("the predecessor did not reserve the block")
	}
}
