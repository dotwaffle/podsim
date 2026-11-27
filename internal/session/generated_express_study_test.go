package session

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/dotwaffle/podsim/internal/project"
	"github.com/dotwaffle/podsim/internal/scenarios"
	"github.com/dotwaffle/podsim/internal/sim"
)

// An offer is keyed by its tick. Each arm generates one party every six seconds.
type generatedExpressOffer struct {
	from, to string
	hub      bool
	wait     int64
}

func TestGeneratedExpressStudy(t *testing.T) {
	t.Parallel()
	if os.Getenv("PODSIM_GENERATED_EXPRESS") != "1" {
		t.Skip("set PODSIM_GENERATED_EXPRESS=1 to run the Waterloo-Bank comparison")
	}
	plain := scenarios.LondonFull()
	shared, err := scenarios.GenerateLondonFullVariant(scenarios.LondonFullShared)
	if err != nil {
		t.Fatal(err)
	}
	consent := shared
	consent.GeneratedOrderConsent = sim.SharedConsent
	express := consent
	express.GeneratedExpress = true
	for _, seed := range []uint64{1, 2, 3} {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()
			var baseline, control []generatedExpressOffer
			for _, arm := range []struct {
				name   string
				config project.Config
			}{
				{"plain", plain}, {"shared", shared}, {"consent", consent}, {"express", express},
			} {
				config := arm.config
				config.Demand.Seed, config.Demand.Enabled = seed, true
				offers := runGeneratedExpressStudy(t, arm.name, config, shared.ExpressServices)
				switch arm.name {
				case "plain":
					baseline = offers
				case "consent":
					control = offers
				case "express":
					compareGeneratedExpressWaits(t, "plain", baseline, offers)
					compareGeneratedExpressWaits(t, "consent", control, offers)
				}
			}
		})
	}
}

func runGeneratedExpressStudy(t *testing.T, arm string, config project.Config, services []sim.ExpressService) []generatedExpressOffer {
	t.Helper()
	s, err := NewWithProject(config)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.simulation.SetExperimentRecords(true)
	sequence := s.demand.clone()
	const minute = 60 * sim.TicksPerSecond
	const window = 120 * minute
	const interval = minute / 10
	var offers []generatedExpressOffer
	for tick := 1; tick <= 2*window; tick++ {
		previous := s.demand.state.Generated
		s.step()
		if tick <= window && tick%interval == 0 {
			from, to := sequence.nextPair()
			match := slices.IndexFunc(services, func(line sim.ExpressService) bool { return line.From == from && line.To == to })
			if s.demand.state.Generated > previous {
				r := generatedRequest(t, s.simulation, s.demand.state.Generated)
				var serviceID string
				if config.GeneratedExpress && config.GeneratedOrderConsent == sim.SharedConsent {
					for _, line := range config.ExpressServices {
						if line.From == from && line.To == to {
							serviceID = line.ID
							break
						}
					}
				}
				if r.From != from || r.To != to || r.ServiceID != serviceID {
					t.Fatalf("%s offer %d: got %s to %s service %q, want %s to %s service %q", arm, r.ID, r.From, r.To, r.ServiceID, from, to, serviceID)
				}
			}
			offers = append(offers, generatedExpressOffer{from: from, to: to, hub: match >= 0, wait: -1})
		}
		if tick%minute != 0 {
			continue
		}
		if _, err := s.simulation.SafetyObservation().Check(); err != nil {
			t.Fatal(err)
		}
		if err := s.simulation.CheckContract(); err != nil {
			t.Fatal(err)
		}
		if tick == window {
			stop := config.Demand
			stop.Enabled = false
			if err := s.applyDemand(stop, nil); err != nil {
				t.Fatal(err)
			}
		}
		if tick >= window {
			counts := s.simulation.MetricsSnapshot()
			if counts.Completed+counts.Interrupted == counts.Submitted {
				break
			}
		}
	}
	demand := s.demand.state
	counts := s.simulation.MetricsSnapshot()
	if demand.Error != "" || demand.Generated+demand.Skipped != len(offers) || counts.Submitted != demand.Generated {
		t.Fatalf("%s: demand %+v, submitted %d, offers %d", arm, demand, counts.Submitted, len(offers))
	}
	for _, r := range s.simulation.RequestTimings() {
		if r.RequestedTick < interval || r.RequestedTick > window || r.RequestedTick%interval != 0 {
			t.Fatalf("unexpected offer tick %d", r.RequestedTick)
		}
		offers[r.RequestedTick/interval-1].wait = r.BoardedTick - r.RequestedTick
	}
	var waits [2][]int64
	for _, offer := range offers {
		if offer.wait < 0 {
			continue
		}
		group := 0
		if offer.hub {
			group = 1
		}
		waits[group] = append(waits[group], offer.wait)
	}
	t.Logf("%s offered=%d refused=%d completed=%d interrupted=%d outstanding=%d", arm, len(offers), demand.Skipped, counts.Completed, counts.Interrupted, counts.Submitted-counts.Completed-counts.Interrupted)
	for group, v := range waits {
		if len(v) == 0 {
			t.Logf("%s hub=%t boarded=0", arm, group == 1)
			continue
		}
		slices.Sort(v)
		var sum int64
		for _, w := range v {
			sum += w
		}
		t.Logf("%s hub=%t boarded=%d mean=%.1fs p95=%.1fs", arm, group == 1, len(v), float64(sum)/float64(len(v)*sim.TicksPerSecond), float64(v[(len(v)*95+99)/100-1])/sim.TicksPerSecond)
	}
	return offers
}

func compareGeneratedExpressWaits(t *testing.T, baseline string, before, after []generatedExpressOffer) {
	t.Helper()
	if len(before) != len(after) {
		t.Fatal("unequal offered demand")
	}
	var worse, censored int
	for i, a := range after {
		b := before[i]
		if b.from != a.from || b.to != a.to {
			t.Fatal("different generated trips")
		}
		if a.wait < 0 || b.wait < 0 {
			censored++
			continue
		}
		if a.wait-b.wait > max(30*sim.TicksPerSecond, b.wait/20) {
			worse++
		}
	}
	t.Logf("express vs %s: %d over individual pickup limit, %d unmatched waits", baseline, worse, censored)
}

// TestGeneratedPaddingtonStudy compares the new route with the existing hubs
// and with the same new layout and fleet serving only the original routes.
func TestGeneratedPaddingtonStudy(t *testing.T) {
	t.Parallel()
	dir := os.Getenv("PODSIM_PADDING_DIR")
	if dir == "" {
		t.Skip("set PODSIM_PADDING_DIR to the output directory of TestPaddingtonHubsProject")
	}
	hubs, err := scenarios.GenerateLondonFullVariant(scenarios.LondonFullHubs)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "combined.json"))
	if err != nil {
		t.Fatal(err)
	}
	var candidate project.Config
	if err := json.Unmarshal(raw, &candidate); err != nil {
		t.Fatal(err)
	}
	if len(candidate.ExpressServices) != len(hubs.ExpressServices)+2 || !slices.Equal(candidate.ExpressServices[:len(hubs.ExpressServices)], hubs.ExpressServices) {
		t.Fatal("expected the hubs services and both new directions")
	}
	lines := candidate.ExpressServices[len(hubs.ExpressServices):]
	control := candidate
	control.ExpressServices = hubs.ExpressServices
	for _, seed := range []uint64{1, 2, 3} {
		t.Run(strconv.FormatUint(seed, 10), func(t *testing.T) {
			t.Parallel()
			run := func(name string, config project.Config) []generatedExpressOffer {
				config.Demand.Seed, config.Demand.Enabled = seed, true
				config.GeneratedOrderConsent, config.GeneratedExpress = sim.SharedConsent, true
				return runGeneratedExpressStudy(t, name, config, lines)
			}
			base := run("hubs", hubs)
			layout := run("layout", control)
			offers := run("paddington", candidate)
			compareGeneratedExpressWaits(t, "hubs", base, offers)
			compareGeneratedExpressWaits(t, "layout", layout, offers)
		})
	}
}
