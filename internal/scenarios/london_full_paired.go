package scenarios

import (
	"slices"
	"strings"

	"github.com/dotwaffle/podsim/internal/project"
	"github.com/dotwaffle/podsim/internal/sim"
)

// generateLondonFullPaired gives ordinary two- and three-berth stations
// independent curved approaches on both sides of their through lane.
func generateLondonFullPaired() (project.Config, error) {
	c, err := GenerateLondonFull()
	if err != nil {
		return project.Config{}, err
	}
	line := sharedTrackPresetLine()
	line.geometry.approachExtension = map[string]float64{expressBank: 40}
	c, err = londonFullSharedTrack(c, line)
	if err != nil {
		return project.Config{}, err
	}
	exclude := make(map[string]bool)
	for _, service := range c.ExpressServices {
		exclude[service.From], exclude[service.To] = true, true
	}
	for _, group := range c.Network.ManeuverGroups {
		exclude[group.StationID] = true
	}
	nodes := make(map[string]*sim.Node, len(c.Network.Nodes))
	lanes := make(map[string]*sim.Lane, len(c.Network.Lanes))
	for i := range c.Network.Nodes {
		node := &c.Network.Nodes[i]
		nodes[node.ID] = node
	}
	for i := range c.Network.Lanes {
		lane := &c.Network.Lanes[i]
		lanes[lane.ID] = lane
	}
	for _, station := range c.Network.Stations {
		if station.ParkingOnly || exclude[station.ID] || len(station.Berths) < 2 || len(station.Berths) > 3 {
			continue
		}
		pairLondonBerths(station, nodes, lanes)
		switch station.ID {
		case "940GZZLUHOH", "940GZZBPSUST", "940GZZLUQBY", "940GZZLUBLM", "940GZZLUCFM":
			shortenLondonStationAccess(station, nodes, lanes)
		}
	}
	c.Network.Nodes = slices.DeleteFunc(c.Network.Nodes, func(n sim.Node) bool { return nodes[n.ID] == nil })
	c.Network.Lanes = slices.DeleteFunc(c.Network.Lanes, func(l sim.Lane) bool { return lanes[l.ID] == nil })
	source, err := decodeLondonFullSource()
	if err != nil {
		return project.Config{}, err
	}
	if err := layoutError(c.Network, auditLondonLayout(c.Network, sharedTrackLayoutInput(source, sharedTrackPresetParking()))); err != nil {
		return project.Config{}, err
	}
	c.Name = "LondonFull Shared Express (paired berths)"
	return c, nil
}

// shortenLondonStationAccess moves the station core 10 m toward the junction.
func shortenLondonStationAccess(station sim.Station, nodes map[string]*sim.Node, lanes map[string]*sim.Lane) {
	center := scale(add(nodes[station.Entry].Position, nodes[station.Exit].Position), 0.5)
	outward := londonUnit(add(nodes[station.Berths[0].Node].Position, scale(center, -1)))
	shift := scale(outward, -10)
	prefix := station.ID + "-"
	for id, node := range nodes {
		if strings.HasPrefix(id, prefix) {
			node.Position = add(node.Position, shift)
		}
	}
	for _, lane := range lanes {
		from := strings.HasPrefix(lane.From, prefix)
		to := strings.HasPrefix(lane.To, prefix)
		if lane.Control == nil || (!from && !to) {
			continue
		}
		control := add(*lane.Control, shift)
		if from != to {
			control = add(*lane.Control, scale(shift, 0.5))
			lane.SpeedLimit = londonRampSpeed(nodes[lane.From].Position, control, nodes[lane.To].Position)
		}
		lane.Control = &control
	}
}

// pairLondonBerths puts stops at 13 m intervals on each side of the bypass.
// Each control point is level with its stop and 2 m inside the entry or exit.
func pairLondonBerths(station sim.Station, nodes map[string]*sim.Node, lanes map[string]*sim.Lane) {
	entry, exit := nodes[station.Entry].Position, nodes[station.Exit].Position
	center := scale(add(entry, exit), 0.5)
	axis := londonUnit(add(exit, scale(entry, -1)))
	outward := londonUnit(add(nodes[station.Berths[0].Node].Position, scale(center, -1)))
	perSide := (len(station.Berths) + 1) / 2
	for i, berth := range station.Berths {
		offset := float64(13 * (1 + i%perSide))
		if i >= perSide {
			offset = -offset
		}
		across := scale(outward, offset)
		stop := add(center, across)
		nodes[berth.Node].Position = stop
		in, out := lanes[berth.ID+"-in"], lanes[berth.ID+"-out"]
		in.From, out.To = station.Entry, station.Exit
		inControl := add(add(center, scale(axis, -23)), across)
		outControl := add(add(center, scale(axis, 23)), across)
		in.Control, out.Control = &inControl, &outControl
		in.SpeedLimit = londonRampSpeed(entry, inControl, stop)
		out.SpeedLimit = londonRampSpeed(stop, outControl, exit)
		delete(nodes, berth.ID+"-arrival")
		delete(nodes, berth.ID+"-departure")
		delete(lanes, berth.ID+"-arrival-link")
		delete(lanes, berth.ID+"-departure-link")
	}
}
