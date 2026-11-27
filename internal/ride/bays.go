package ride

import "github.com/dotwaffle/podsim/internal/sim"

// BayService describes a pod during a station stop. Destination is a station ID.
type BayService struct {
	Pod         string `json:"pod"`
	Berth       string `json:"berth"`
	Status      string `json:"status"`
	Destination string `json:"destination,omitempty"`
	DoorsOpen   bool   `json:"doorsOpen,omitempty"`
}

// BayServices supplies the platform boards and door targets at HUD refresh time.
func (b *Bridge) BayServices() []BayService {
	var rows []BayService
	for _, v := range b.frameVehicles {
		p := v.Pod
		if p.BerthID == "" || p.LaneID != "" || p.Speed > 0 {
			continue
		}
		row := BayService{Pod: p.ID, Berth: p.BerthID}
		switch {
		case p.WaitReason != sim.NoWait:
			row.Status = "Held: " + string(p.WaitReason)
		case p.Activity == sim.Unloading:
			row.Status, row.DoorsOpen = "Alighting", true
		case v.Withdrawn != 0:
			row.Status = "Out of service"
		case p.Activity == sim.Boarding:
			row.Status, row.DoorsOpen = "Boarding", true
		case p.Activity == sim.Continuing:
			row.Status = "Departing"
		case p.Activity == sim.DepartingEmpty:
			row.Status = "Empty departure"
		default:
			continue
		}
		if len(v.Stops) > 0 {
			row.Destination = v.Stops[0]
		}
		rows = append(rows, row)
	}
	return rows
}
