package session

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/dotwaffle/podsim/internal/sim"
)

// All times are ticks since the last clear. A negative observation means
// that the pod has yet to reach the berth or release the hold.
type soakRecovery struct {
	baseline, deadline int64
	arrival, release   int64
	wasHolding, missed bool
}

type soakRecoveries map[string]*soakRecovery

func newSoakRecoveries(drives []sim.RecoveryDriveForTest, cutoff int64) soakRecoveries {
	recoveries := make(soakRecoveries, len(drives))
	for _, drive := range drives {
		baseline := int64(drive.BaselineTicks)
		recoveries[drive.VehicleID] = &soakRecovery{baseline: baseline, deadline: cutoff + baseline, arrival: -1, release: -1, wasHolding: true}
	}
	return recoveries
}

// observe keeps the first arrival and the first subsequent release. The pod
// can arrive and release its hold in the same tick.
func (r soakRecoveries) observe(tick int64, state func(string) (atBerth, holding bool)) {
	for id, drive := range r {
		if drive.release >= 0 {
			continue
		}
		atBerth, holding := state(id)
		if drive.arrival < 0 && atBerth {
			drive.arrival = tick
		}
		if drive.arrival >= 0 && drive.wasHolding && !holding {
			drive.release = tick
		}
		drive.wasHolding = holding
		if tick == drive.deadline && drive.release < 0 {
			drive.missed = true
		}
	}
}

func (r soakRecoveries) pending(tick int64) bool {
	for _, drive := range r {
		if drive.release < 0 && tick < drive.deadline {
			return true
		}
	}
	return false
}

// checkSettleSerial detects an incident even if it ended before this check.
func (d *soakDriver) checkSettleSerial(serial uint64) {
	if current := d.s.simulation.IncidentEventsForTest().Serial; current != serial {
		d.result.misses = append(d.result.misses, fmt.Sprintf("new incident after the clear: serial changed from %d to %d", serial, current))
	}
}

// finishRecoveryDrives runs after the driver records all fixed-window metrics.
func (d *soakDriver) finishRecoveryDrives() {
	recoveries := d.result.recoveries
	if len(recoveries) == 0 {
		return
	}
	start := time.Now()
	tick := cmp.Or(d.input.settle, soakClearTicks)
	simulation := d.s.simulation
	serial := simulation.IncidentEventsForTest().Serial
	// The emergency readings end at the cutoff. Safety and conservation
	// checks continue through the last recovery tick.
	previousHold := d.holdWatch
	d.holdWatch = true
	defer func() { d.holdWatch = previousHold }()
	for recoveries.pending(tick) {
		d.step()
		tick++
		recoveries.observe(tick, simulation.RecoveryDriveStateForTest)
		d.result.recoveryTailTicks++
	}
	d.checkSettleSerial(serial)
	for _, id := range slices.Sorted(maps.Keys(recoveries)) {
		drive := recoveries[id]
		d.t.Logf("recovery preset=%s arm=%s seed=%d branch=%d pod=%s baselineTicks=%d deadlineTicks=%d arrivalTick=%d releaseTick=%d missed=%t",
			d.input.preset, d.input.arm.name, d.input.seed, d.input.branch, id, drive.baseline, drive.deadline, drive.arrival, drive.release, drive.missed)
		if drive.missed {
			d.result.misses = append(d.result.misses, fmt.Sprintf("recovery pod %s missed deadline %d: arrival %d, release %d ticks after the clear", id, drive.deadline, drive.arrival, drive.release))
		}
	}
	d.t.Logf("recovery tail preset=%s arm=%s seed=%d branch=%d ticks=%d wall=%.3fs",
		d.input.preset, d.input.arm.name, d.input.seed, d.input.branch, d.result.recoveryTailTicks, time.Since(start).Seconds())
}

func TestSoakRecoveryDeadline(t *testing.T) {
	t.Parallel()
	const cutoff = 3
	for _, tc := range []struct {
		name             string
		readings         string // h = held on lane, b = held at berth, a = released at berth, x = released on lane
		arrival, release int64
		missed           bool
	}{
		{"stopped", "hhhhhh", -1, -1, true},
		{"arrival then release", "hhhbba", 3, 5, false},
		{"arrival and release at deadline", "hhhhha", 5, 5, false},
		{"release after deadline", "hhhhbba", 4, 6, true},
		{"arrival after deadline", "hhhhhhha", 7, 7, true},
		{"change of owner before unrelated arrival", "hhxxaa", 4, -1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			drives := []sim.RecoveryDriveForTest{{VehicleID: "pod", BaselineTicks: 2}, {VehicleID: "long", BaselineTicks: 5}}
			r := newSoakRecoveries(drives, cutoff)
			// A reroute after the clear changes the current route estimate.
			drives[0].BaselineTicks = 50
			for tick, reading := range tc.readings {
				r.observe(int64(tick), func(id string) (bool, bool) {
					if id == "long" {
						return false, true
					}
					return reading == 'a' || reading == 'b', reading == 'b' || reading == 'h'
				})
			}
			last := r["pod"]
			if last.deadline != 5 || last.arrival != tc.arrival || last.release != tc.release || last.missed != tc.missed {
				t.Fatalf("frozen deadline=%d arrival=%d release=%d missed=%t, want 5 %d %d %t", last.deadline, last.arrival, last.release, last.missed, tc.arrival, tc.release, tc.missed)
			}
			if !r.pending(7) || r.pending(8) {
				t.Fatal("the stopped long drive must end the tail at its own deadline")
			}
		})
	}
}

func TestSoakRecoveryWaits(t *testing.T) {
	t.Parallel()
	queue := &soakRange{}
	state := sim.Snapshot{Vehicles: []sim.Vehicle{{Pod: sim.Pod{ID: "pod"}, Withdrawn: 1}}}
	drives := newSoakRecoveries([]sim.RecoveryDriveForTest{{VehicleID: "pod"}}, soakClearTicks)
	if waits := soakWaits(state, queue, nil); len(waits) != 1 {
		t.Fatalf("ordinary hold gives waits %q", waits)
	}
	if waits := soakWaits(state, queue, drives); len(waits) != 0 {
		t.Fatalf("listed hold gives waits %q", waits)
	}
	state.Pending = []sim.Request{{}}
	for _, reason := range []sim.WaitReason{sim.BlockedByIncident, sim.NoForwardRoute} {
		state.Vehicles[0].Pod.WaitReason = reason
		waits := soakWaits(state, queue, drives)
		if len(waits) != 2 || !strings.Contains(waits[0], string(reason)) || !strings.Contains(waits[1], "the queue has 1") {
			t.Fatalf("listed pod with %s and excess queue gives waits %q", reason, waits)
		}
	}
}

func TestSoakRecoveryNewIncident(t *testing.T) {
	t.Parallel()
	d := newSoakDriver(t, soakInput{preset: "rail-hub", arm: soakArms["ci"], seed: 1, checks: true, settle: soakViewTicks})
	d.breakExport = func(*sim.SavedState) {
		d.breakExport = nil
		id := d.client.mustApply(t, Command{Action: "fault", PodID: d.config.Fleet[0].ID}).FaultID
		d.client.mustApply(t, Command{Action: "clearFault", FaultID: id})
	}
	d.clearAndSettle()
	if len(d.result.misses) != 1 || !strings.Contains(d.result.misses[0], "new incident after the clear") {
		t.Fatalf("new incident that cleared during settle gave misses %q", d.result.misses)
	}
	if len(d.result.recoveries) != 0 || d.result.recoveryTailTicks != 0 {
		t.Fatalf("unexpected recovery drives %v or tail %d", d.result.recoveries, d.result.recoveryTailTicks)
	}
}

// soakRecoveryFixture faults the first pod that carries riders on a lane.
// Its active record lasts through the warm save. The settle issues its clear.
func soakRecoveryFixture(t *testing.T, input soakInput) (string, *soakWarm) {
	t.Helper()
	d := newSoakDriver(t, input)
	simulation := d.s.simulation
	simulation.StopIncidentSamplersForTest()
	var podID string
	for range 5 * 60 {
		for range sim.TicksPerSecond {
			d.s.advance()
		}
		for _, vehicle := range simulation.Snapshot().Vehicles {
			if vehicle.Pod.Activity == sim.Traveling && vehicle.Pod.Occupied && vehicle.Pod.LaneID != "" {
				podID = vehicle.Pod.ID
				break
			}
		}
		if podID != "" {
			break
		}
	}
	if podID == "" {
		t.Fatal("no pod travels with riders")
	}
	d.client.mustApply(t, Command{Action: "fault", PodID: podID})
	for range 360 * sim.TicksPerSecond {
		d.s.advance()
		if simulation.IncidentEventsForTest().Evacuations != 0 {
			warm, err := d.warmSave()
			if err != nil {
				t.Fatal(err)
			}
			return podID, warm
		}
	}
	t.Fatal("the fault did not evacuate the pod")
	return "", nil
}

func TestSoakRecoveryTail(t *testing.T) {
	t.Parallel()
	input := soakInput{preset: "rail-hub", arm: soakArms["ci"], seed: 1, checks: true, settle: 15 * sim.TicksPerSecond}
	id, warm := soakRecoveryFixture(t, input)
	input.warm = warm
	result := runSoak(t, input)
	drive := result.recoveries[id]
	if drive == nil || drive.arrival <= input.settle || drive.release < drive.arrival || drive.missed {
		t.Fatalf("drive %s after %d ticks: %+v", id, input.settle, drive)
	}
	if result.recoveryTailTicks != drive.release-input.settle || result.ticks != input.settle || result.settleTicks == 0 {
		t.Fatalf("tail=%d base=%d settled=%d drive=%+v", result.recoveryTailTicks, result.ticks, result.settleTicks, drive)
	}
}

func TestSoakRecoveryCutoff(t *testing.T) {
	t.Parallel()
	input := soakInput{preset: "rail-hub", arm: soakArms["ci"], seed: 1, checks: true, settle: soakViewTicks, queue: &soakRange{}}
	id, warm := soakRecoveryFixture(t, input)
	input.warm = warm
	d := newSoakDriver(t, input)
	demand := d.s.demand.state.Config
	demand.PerMinute = 1
	d.client.mustApply(t, Command{Action: "demand", Demand: demand})
	input.queue.high = d.s.simulation.PendingCount() - 1
	var emergency string
	for _, v := range d.s.simulation.Snapshot().Vehicles {
		if v.Pod.Occupied && v.Pod.Activity == sim.Traveling {
			emergency = d.client.mustApply(t, Command{Action: "emergency", PodID: v.Pod.ID}).EmergencyID
			break
		}
	}
	if emergency == "" {
		t.Fatal("no second occupied pod for the emergency")
	}
	d.clearAndSettle()
	if d.open[emergency] == nil || d.result.settleTicks != 0 {
		t.Fatalf("emergency open=%v settled=%d at the cutoff", d.open[emergency] != nil, d.result.settleTicks)
	}
	full, lateral := d.fullChecks, d.lateralChecks
	d.finishRecoveryDrives()
	if d.lateralChecks-lateral != int(d.result.recoveryTailTicks) || d.fullChecks-full < int(d.result.recoveryTailTicks/soakViewTicks) {
		t.Fatalf("tail=%d full checks=%d lateral checks=%d", d.result.recoveryTailTicks, d.fullChecks-full, d.lateralChecks-lateral)
	}
	state := d.s.simulation.Snapshot()
	if len(state.Pending) > input.queue.high || len(state.Emergencies.Active) != 0 || d.result.recoveryTailTicks <= 0 {
		t.Fatalf("queue=%d open emergencies=%d tail=%d", len(state.Pending), len(state.Emergencies.Active), d.result.recoveryTailTicks)
	}
	for _, reason := range []string{"the queue has", emergency + " on ", "recovery pod " + id + " missed deadline"} {
		if !slices.ContainsFunc(d.result.misses, func(miss string) bool { return strings.Contains(miss, reason) }) {
			t.Errorf("misses %q lost %q", d.result.misses, reason)
		}
	}
}

func TestSoakRecoveryIndependentDeadlines(t *testing.T) {
	t.Parallel()
	r := newSoakRecoveries([]sim.RecoveryDriveForTest{
		{VehicleID: "stopped", BaselineTicks: 1}, {VehicleID: "late", BaselineTicks: 2}, {VehicleID: "long", BaselineTicks: 4},
	}, 3)
	tick := int64(0)
	for tick <= 7 && r.pending(tick) {
		tick++
		r.observe(tick, func(id string) (bool, bool) {
			arrived := (id == "late" && tick == 6) || (id == "long" && tick == 7)
			return arrived, !arrived
		})
	}
	if tick != 7 || !r["stopped"].missed || !r["late"].missed || r["late"].arrival != 6 || r["long"].missed {
		t.Fatalf("ended at %d: stopped=%+v late=%+v long=%+v", tick, r["stopped"], r["late"], r["long"])
	}
}
