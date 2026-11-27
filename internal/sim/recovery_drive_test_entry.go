package sim

import (
	"fmt"
	"math"
	"slices"
)

// RecoveryDriveForTest gives the free-flow ticks left for one empty fault recovery.
type RecoveryDriveForTest struct {
	VehicleID     string
	BaselineTicks int
}

// RecoveryDrivesForTest measures the drives that qualify after the last fault clear.
func (s *Simulation) RecoveryDrivesForTest() ([]RecoveryDriveForTest, error) {
	var drives []RecoveryDriveForTest
	for index := range s.vehicles {
		v := &s.vehicles[index]
		if v.op.purpose != opEmptyRecovery || v.op.owner != faultHold || v.Pod.Occupied || v.RidersAboard() != 0 {
			continue
		}
		if slices.ContainsFunc(s.faults, func(f faultRecord) bool { return f.kind == podFault && f.pod == index }) {
			continue
		}
		ticks, err := s.recoveryDriveTicks(v)
		if err != nil {
			return nil, fmt.Errorf("pod %s recovery drive: %w", v.Pod.ID, err)
		}
		drives = append(drives, RecoveryDriveForTest{VehicleID: v.Pod.ID, BaselineTicks: ticks})
	}
	return drives, nil
}

func (s *Simulation) recoveryDriveTicks(v *vehicle) (int, error) {
	var seconds, start float64
	for index, length := range v.routeLengths {
		end := start + length
		seconds += laneSeconds(max(0, end-max(start, v.distance)), v.Route[index])
		start = end
	}
	if v.destination.ID == "" {
		station, ok := s.station(v.destinationStation)
		if !ok || len(v.Route) == 0 || !station.isEntry(v.Route[len(v.Route)-1].To) {
			return 0, fmt.Errorf("route does not end at an entry of station %q", v.destinationStation)
		}
		entry := v.Route[len(v.Route)-1].To
		suffix, err := s.shortestBerthSeconds(station, entry, v.Pod.Class)
		if err != nil {
			return 0, fmt.Errorf("berth from entry %s: %w", entry, err)
		}
		seconds += suffix
	}
	return int(math.Ceil(seconds * TicksPerSecond)), nil
}

// shortestBerthSeconds searches the current graph without changing the simulation's route cache or counters.
func (s *Simulation) shortestBerthSeconds(station Station, entry string, class VehicleClass) (float64, error) {
	best := math.Inf(1)
	graph := s.routingGraph()
	var work routeSearchWork
	for _, berth := range station.Berths {
		if station.berthEntry(berth) != entry || !berthAllows(station, berth, class) || s.berthBlocked(berth) {
			continue
		}
		input := networkRouteInput{from: entry, to: berth.Node, class: class, forbidden: s.stationForbidden}
		route, err := s.network.routeIndexedWithWork(input, graph, &work)
		if err != nil {
			continue
		}
		var seconds float64
		for _, lane := range route {
			seconds += laneSeconds(s.laneLength(lane), lane)
		}
		best = min(best, seconds)
	}
	if math.IsInf(best, 1) {
		return 0, ErrUnreachable
	}
	return best, nil
}

// RecoveryDriveStateForTest reports a physical berth arrival and the fault hold for a listed pod.
// A departing empty pod still has its origin berth ID until it enters the lane.
func (s *Simulation) RecoveryDriveStateForTest(id string) (atBerth, holding bool) {
	v := s.findVehicle(id)
	if v == nil {
		return false, false
	}
	arrived := v.Pod.BerthID != "" && (v.Pod.Activity == Idle || v.Pod.Activity == Unloading)
	return arrived, v.withdrawn&faultHold != 0
}
