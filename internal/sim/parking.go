package sim

import (
	"errors"
	"fmt"
	"slices"
)

// ErrBerthUnavailable means an empty move cannot claim its destination.
var ErrBerthUnavailable = errors.New("destination berth is occupied or reserved")

// clearBlockedBerths runs after admission. Empty departures compete for track on the next tick.
// An idle empty pod in service leaves its berth when it blocks a pod that
// must stop at that berth or pass through it. A withdrawn pod stays, and
// the blocked pod keeps waiting. In guarded mode, guardedClear chooses the
// berth first. A pod that a waiting trip names stays, unless an emergency
// pod needs the berth and the trip cannot board because of the faults.
// Then the pod leaves, and the trip keeps its place in the queue with no pod.
func (s *Simulation) clearBlockedBerths() {
	var assigned map[string]bool
	if len(s.waiting) > 0 {
		assigned = make(map[string]bool, len(s.waiting))
		for i := range s.waiting {
			if id := s.waiting[i].request.PodID; id != "" {
				assigned[id] = true
			}
		}
	}
	for i := range s.vehicles {
		arrival := &s.vehicles[i]
		if arrival.Pod.WaitReason != BerthOccupied || (!arrival.Pod.Occupied && arrival.RelocatingTo == "" && !assigned[arrival.Pod.ID]) {
			continue
		}
		blocker := s.findVehicle(arrival.Pod.BlockedBy)
		if blocker == nil || !blocker.inService() || blocker.Pod.Activity != Idle || blocker.Pod.Occupied || !arrival.entersBerth(blocker.Pod.BerthID) {
			continue
		}
		yields := s.emergencyOf(arrival) >= 0 && s.boardingLegFails(blocker)
		if assigned[blocker.Pod.ID] && !yields {
			continue
		}
		if !s.moveBlocker(blocker) {
			arrival.Pod.WaitReason = ParkingUnavailable
			continue
		}
		if yields {
			s.unbindYieldedPod(blocker)
			delete(assigned, blocker.Pod.ID)
		}
	}
}

// moveBlocker starts the empty move of an idle pod that blocks a berth. It
// reports false when the pod has no place to go.
func (s *Simulation) moveBlocker(blocker *vehicle) bool {
	if s.positioning == PositioningGuarded && s.guardedClear(blocker) {
		return true
	}
	return s.park(blocker) || s.clearToPassengerBerth(blocker)
}

// boardingLegFails reports whether a fault keeps pod v, idle at the leg
// origin of the trip that names it, from boarding: board would fail on the
// leg route. With an empty blocked set, it is false.
func (s *Simulation) boardingLegFails(v *vehicle) bool {
	if !s.blockedActive() {
		return false
	}
	next, ok := s.boardingLeg(v)
	if !ok {
		return false
	}
	_, err := s.legRoute(v, next)
	return err != nil
}

// boardingLeg returns the leg that board would route for pod v, from the trip
// that names v at the station of v. It reports false when no such trip exists.
func (s *Simulation) boardingLeg(v *vehicle) (leg, bool) {
	for i := range s.waiting {
		request := &s.waiting[i].request
		if request.PodID == v.Pod.ID && request.legOrigin() == v.Pod.StationID {
			node := s.podBerthNode(v)
			return leg{from: node, stops: []string{request.To}}, true
		}
	}
	return leg{}, false
}

// unbindYieldedPod takes the trip from pod v after v left its berth for an
// emergency pod, as dispatch does when a pod has no pickup access (section
// 9.4 of the incident suspension contract). The trip keeps its order ID,
// queue position, deferral budget, and exclusion. It gets no new exclusion,
// so dispatch can bind it again. The pod must not stay bound: an empty move
// is not a pickup, so after the last clear no path sends a bound pod back
// from the end of the move.
func (s *Simulation) unbindYieldedPod(v *vehicle) {
	for i := range s.waiting {
		if trip := &s.waiting[i]; trip.request.PodID == v.Pod.ID {
			trip.request.PodID = ""
			trip.route, trip.destination = nil, Berth{}
		}
	}
}

// entersBerth reports whether the part of the route of v that it has not
// reserved enters the berth. The pod can stop at the berth, or it can pass
// through the berth to leave the station. A pod passes through a berth when
// dispatch releases or diverts it after its reserved track enters the berth
// access lanes of a station. From there, each way out of the station goes
// through a berth.
func (v *vehicle) entersBerth(berthID string) bool {
	claim := resource{kind: berthResource, id: berthID}
	for resources := range v.blocks.spanResources(v.reservedThrough+1, v.blocks.len()) {
		if slices.Contains(resources, claim) {
			return true
		}
	}
	return false
}

// clearToPassengerBerth reserves a free passenger berth when dedicated
// parking is full. A berth of the station of v goes first.
func (s *Simulation) clearToPassengerBerth(v *vehicle) bool {
	from, _ := s.station(v.Pod.StationID)
	origin, _ := from.berth(v.Pod.BerthID)
	for _, local := range []bool{true, false} {
		for _, station := range s.network.Stations {
			if station.ParkingOnly || (station.ID == from.ID) != local {
				continue
			}
			for _, berth := range station.Berths {
				if berth.ID == origin.ID || !s.berthAvailable(berth) {
					continue
				}
				route, err := s.routeForClass(origin.Node, berth.Node, v.Pod.Class)
				if err != nil || len(route) == 0 {
					continue
				}
				if s.startEmptyMove(v, emptyDestination{station: station.ID, berth: berth, reserveBerth: true}) == nil {
					return true
				}
			}
		}
	}
	return false
}

// berthTargeted reports whether a moving pod other than v goes to berth.
func (s *Simulation) berthTargeted(v *vehicle, berth Berth) bool {
	for i := range s.vehicles {
		other := &s.vehicles[i]
		if other != v && other.Pod.Activity != Idle && other.destination.ID == berth.ID {
			return true
		}
	}
	return false
}

// park reserves a reachable destination before an empty pod leaves its passenger berth.
// For a depot, the pod goes to the entry and reserves nothing (see
// depotGoal).
func (s *Simulation) park(v *vehicle) bool {
	for _, station := range s.network.Stations {
		if !station.ParkingOnly {
			continue
		}
		if s.depots.isDepot(station.ID) {
			if s.depotGoal(v, station) && s.startEmptyMove(v, emptyDestination{station: station.ID, depot: true}) == nil {
				return true
			}
			continue
		}
		for _, berth := range station.Berths {
			if s.startEmptyMove(v, emptyDestination{station: station.ID, berth: berth, reserveBerth: true}) == nil {
				return true
			}
		}
	}
	return false
}

// emptyDestination is the destination of an empty move. With depot, the
// move goes to the entry of the depot station and has no berth.
type emptyDestination struct {
	station      string
	berth        Berth
	reserveBerth bool
	rebalance    bool
	depot        bool
}

func (s *Simulation) startEmptyMove(v *vehicle, to emptyDestination) error {
	route, err := s.prepareEmptyMove(v, to)
	if err != nil {
		return err
	}
	s.installEmptyMove(v, to, route)
	return nil
}

// prepareEmptyMove returns the route of an empty move. No move can reserve
// a depot slot. A move that reserves its berth also refuses a berth that
// another moving pod goes to: that pod can be ahead of v on the access lane
// of the berth, and it could then wait for the claim of v, while v waits
// behind it.
func (s *Simulation) prepareEmptyMove(v *vehicle, to emptyDestination) ([]Lane, error) {
	space := resource{kind: berthResource, id: to.berth.ID}
	node := resource{kind: nodeResource, id: to.berth.Node}
	if _, slot := s.depots.slot(to.berth.ID); to.reserveBerth && (slot || !s.owners[space].isZero() || !s.owners[node].isZero() || s.berthTargeted(v, to.berth)) {
		return nil, ErrBerthUnavailable
	}
	from, _ := s.station(v.Pod.StationID)
	origin, _ := from.berth(v.Pod.BerthID)
	target := to.berth.Node
	if to.depot {
		station, _ := s.station(to.station)
		target = station.Entry
	}
	route, err := s.assignedRoute(v, origin.Node, target)
	if err != nil {
		return nil, fmt.Errorf("empty route %s to %s: %w", from.ID, to.station, err)
	}
	return route, nil
}

func (s *Simulation) installEmptyMove(v *vehicle, to emptyDestination, route []Lane) {
	from, _ := s.station(v.Pod.StationID)
	origin, _ := from.berth(v.Pod.BerthID)
	if to.reserveBerth {
		s.owners[resource{kind: berthResource, id: to.berth.ID}], s.owners[resource{kind: nodeResource, id: to.berth.Node}] = podResourceOwner(v.Pod.ID), podResourceOwner(v.Pod.ID)
	}
	v.origin, v.destination, v.destinationStation = origin, to.berth, to.station
	s.setVehicleRoute(v, route)
	v.RelocatingTo = to.station
	v.Rebalancing = to.rebalance
	v.released = false
	v.Pod.Activity, v.Pod.WaitReason, v.Pod.BlockedBy = DepartingEmpty, NoWait, ""
	v.phaseTicks, v.blockIndex, v.reservedThrough = 0, 0, -1
	v.originReleased = false
	v.distance, v.pending = 0, -1
}
