# Angled berths and station departures

At Oxford Circus, two short reversing aisles let two Compact pods back out at the same time.
Four independent pockets gave a smaller additional gain and used almost the whole depth of the original station.
The paired forward exits took less space and boarded more passengers than either layout during departure bursts.

## Heathrow Terminal 5

Ultra Global's photograph shows four berths at the terminal, with a separate boarding door and console at each berth.
Baumgartner and Chu describe the Heathrow docking arrangement as sawtooth.
A party can board while a neighbor takes longer, but a departing pod still needs space behind its bay.
The available sources identify neither the exact berth angle nor a release rule for simultaneous reversals at T5.
The layouts below are PodSim alternatives with measured tracks and interlocks.
See [Ultra Global, Figure 8](https://s3.ap-southeast-2.amazonaws.com/dpe-files-production/s3fs-public/dpp/136957/Ultraglobal_Newcastle.pdf#page=20) and [Baumgartner and Chu, section 2.1](https://ndl.ethernet.edu.et/bitstream/123456789/52507/1/179.pdf).

Lowson measured about 10 seconds for door opening and 4.4 seconds for one passenger to board the ULTra vehicle after the doors opened.
The 14.4-second sensitivity below uses those two components.
A complete berth cycle also includes door closing, clearance, and arrival of the next vehicle.
Andréasson proposed forming vehicle trains in a rail feeder station, which motivated the separate departure experiment below.
See [Lowson's loading measurements](https://trid.trb.org/View/1091880) and [Andréasson's station study](https://doi.org/10.3141/2275-10).

## Four-berth layouts

![Six Oxford Circus track layouts at the same scale](angled-station-aisles.png)

The dots are stopping positions.
Each colored aisle has its own maneuver lock.
The gray tracks include the common exit and bypass.
The drawing covers the core, and the full-site measurements also include the unchanged mainline portals and the access roads.
Both measurements use track centerlines and exclude passenger circulation and structure.

The two-aisle control keeps the four-bay template's exit beyond its two remaining bays.
Moving that exit and the station exit 12 m upstream removes six seconds of travel at the aisle speed limit of 2 m/s before allowance for acceleration and other traffic.
Four single-bay pockets each have their own aisle.
Their common entry and exit need a 48 m lateral offset to clear the station access road in the tested layout.
The four-berth pull-through trial staggers the stops by 6 m and tilts their tangents by 8 degrees.
A closer 13 m row pitch at this angle failed the parked-pod clearance check.

Oxford uses the same ordinary London network and 327 Compact pods in all rows.
The shared Express project already uses the eight maneuver groups the project format permits.
Each seed offers 112 one-person trips from Oxford in 15 minutes, in simultaneous bursts of three, with 75 more minutes to finish.
The table gives the mean of three seed means and the total boardings and completions across those seeds.
The boarding count measures service while passengers are arriving.
The mean includes elapsed wait at the cutoff for passengers still waiting.

| Four passenger berths | Core (m) | Full site (m) | Boarded in 15 min, of 336 | Mean boarding wait | Finished by 90 min |
| --- | ---: | ---: | ---: | ---: | ---: |
| Original rows | 60 × 125 | 124 × 268 | 140 | 628 s | 336 |
| One reversing aisle | 90 × 42.5 | 124 × 185 | 63 | 1,924 s | 323 |
| Two reversing aisles | 90 × 58.5 | 124 × 201 | 85 | 1,347 s | 336 |
| Two short reversing aisles | 78 × 58.5 | 124 × 201 | 100 | 1,137 s | 336 |
| Four single-bay pockets | 75 × 116.5 | 124 × 259 | 109 | 974 s | 336 |
| Paired forward exits | 60 × 52 | 124 × 194 | 126 | 746 s | 336 |
| Angled pull-through | 60 × 54.5 | 124 × 195 | 122 | 788 s | 336 |

One aisle gave the smallest full-site rectangle.
It left 13 trips unfinished, even with 75 minutes to clear.
The four pockets reduced the wait by another 163 seconds against two short aisles, but their full-site rectangle was 29% larger.
The original rows still gave the shortest waits at this busy origin.

### An arrival while another pod reverses

A second load alternated 112 incoming trips with 112 outgoing trips per seed, keeping the 15-minute offer window.
With one aisle, 526 of the 672 trips finished by 90 minutes.
Two short aisles finished all 672, as did four single-bay pockets and paired forward exits.
The two short aisles had 756 one-second samples across the three seeds with a pod reversing while an incoming pod moved on another aisle.
The single aisle had zero.
Mean wait across both directions fell from 1,020 seconds on one aisle to 603 seconds on two short aisles.
Four pockets averaged 538 seconds and paired forward exits averaged 413 seconds.

## Simultaneous departures

Four occupied departures had the same origin, the same destination at Euston, four available pods, and no redistribution.
The four passengers requested service at the same tick one second after startup.
With one aisle the fourth pod crossed the exit at 115.8 seconds from startup.
With two full aisles it crossed at 107.4 seconds, with two short aisles at 89.1 seconds, and with four independent pockets at 86.3 seconds.
The paired forward exits cleared the fourth pod at 65.7 seconds.
In both the two-short-aisle and four-pocket cases there were four one-second samples with two pods moving in reverse together.
Both layouts passed the separation, state, and accounting checks at every tick of the four-pod wave with platooning on and off.

Turning virtual platoons on gave the same fourth-exit time on each layout.
No occupied follower was sampled in a platoon on the departure lanes.
A reversing aisle belongs to one maneuver group and admits one moving pod at a time.
A pod can form a virtual platoon on a common forward run where the routes, spacing, stops, and track reservations permit it.
Pods in different bays do not yet share such a run.

A second experiment offered four trips one second apart.
A ready pod could wait up to five seconds for a neighbor already boarding for the same first outbound guideway.
The two-short-aisle case spent six pod-seconds waiting for partners.
The fourth exit moved from 91.1 to 92.1 seconds, despite increasing simultaneous reversing from two to four sampled seconds.
On paired forward exits it moved from 67.7 to 68.7 seconds.
During the three 112-departure tests, waiting for a partner consumed about two pod-seconds in total on the short aisles and gave the same number of boardings during arrivals.
Keep independent departure as soon as each pod is ready.

## Passenger boarding time

Compact pods normally board for three seconds.
One sensitivity adds nine seconds for every fifth accepted party, using the request ID so all compared layouts delay the same parties when they accept the same offers.
The second uses a 14.4-second boarding phase for every one-person party.
These changes apply to the study only.
The dwell alternatives keep the same motion, direction-change, separation, and admission rules.

| Departure layout | Normal mean wait | One slower party in five | 14.4 s for every party | Boarded in 15 min at 14.4 s |
| --- | ---: | ---: | ---: | ---: |
| Original rows | 628 s | 629 s | 632 s | 141 |
| One reversing aisle | 1,924 s | 1,928 s | 1,962 s | 63 |
| Two short aisles | 1,137 s | 1,125 s | 1,252 s | 90 |
| Four single-bay pockets | 974 s | 968 s | 1,109 s | 99 |
| Paired forward exits | 746 s | 747 s | 752 s | 126 |
| Angled pull-through | 788 s | 789 s | 811 s | 118 |

At 14.4 seconds, the one-aisle layout finished 318 of 336 offered trips.
All the other layouts in that comparison finished 336.
A longer boarding phase can alter the order of later pickup and admission decisions, so individual mean waits need not increase at every setting.

## What holds the queue

A separate probe used the local shared Express default at Oxford Circus and Euston.
It sampled the leading pod on each station entrance road once per second.
For a stopped head that received a refusal on that tick, the probe recorded the first resource that blocked the reservation.
The counts below combine three seeds for the 112-departure load.
A second on two approach roads contributes two road-head seconds.

| Origin | Junction or node | Occupied berth | Occupied track | Pending-origin seconds with no idle local pod |
| --- | ---: | ---: | ---: | ---: |
| Oxford Circus | 12,130 | 6 | 395 | 6,200 of 6,213 |
| Euston | 3,943 | 798 | 64 | 5,440 of 5,450 |

The Oxford heads usually waited for entry movements while passengers at the origin waited for a pod.
At Euston an occupied berth also contributed substantial delay.
These counts identify where to inspect the next reservation and where pickup supply runs short.
The two conditions can occur together.
The probe covers the station approach roads and excludes queues farther back on the main line.

## Three quieter stations

Among the three-berth sites, Heathrow Terminals 2 & 3, Harrow-on-the-Hill, and Battersea Power Station had the lowest maximum share of trip ends across the six demand bands.
The ranking uses each station's boardings plus alightings divided by all network trips in the band.
The first two peak in the Morning band and Battersea peaks in the Evening band.
These are Tube stations in LondonFull.
The T5 airport pod station supplied the design reference for the separate Oxford experiment.

Three layouts move the outer berth toward the junction, translate the core 10 m toward the junction with all mainline portals fixed, or combine both changes.
Each layout changes just these three sites and keeps the fleet, stations, and demand schedules of the local default.
Where an access road curves, its midpoint control moves half the translation and the generator recalculates its speed from the new radius.
Each site saves 13 m of full-site depth with the berth move, 10 m with the shorter roads, and 23 m with both.
The combined site depths are 170.3 m at Heathrow, 140.8 m at Harrow, and 168.0 m at Battersea.
All three geometries passed project clearance and the London audit.

The combined layout and the default each completed 1,797 trips in the citywide Morning test and 1,797 in the Evening test.
Their mean waits agree to 0.1 seconds in both bands.
The local burst tests show differences that these city averages hide.

The following table gives the departure wait for the 112-trip burst at each site.
Each cell is the mean of the three seed means.

| Burst origin | Default | Outer berth moved | Roads shortened | Both |
| --- | ---: | ---: | ---: | ---: |
| Heathrow Terminals 2 & 3 | 1,582 s | 1,630 s | 1,586 s | 1,636 s |
| Harrow-on-the-Hill | 1,096 s | 1,131 s | 1,090 s | 1,124 s |
| Battersea Power Station | 672 s | 754 s | 662 s | 748 s |

With shorter access roads alone, the same number of trips finished at all three sites as in the control.
The 95th percentile departure wait went from 1,609 to 1,592 seconds at Harrow, from 983 to 961 seconds at Battersea, and from 2,206 to 2,221 seconds at Heathrow.
A separate project shortens only the Harrow and Battersea roads.
It reproduced the two local waits to 0.1 seconds, saved about 1,831 m² of combined track rectangle, and finished all 1,797 offers in each city demand band tested.
On 2026-11-27 the maintainer approved the two-site layout for the local LondonFull default.
Across all 18 matched schedules, the native preset reproduced the study project's trip counts, mean journey times, and mean and 95th percentile waits.
The default keeps the original access roads at Heathrow Terminals 2 & 3.
The combined design made local service worse at all three sites despite the nearly identical citywide mean waits.

## Reproduce

The [274 run results](../measurements/station-operations.csv) include the schedule IDs, counts, journey and wait times, and sampled diagnostics.
A blank diagnostic means the probe did not collect it for that experiment.
Use a temporary checkout with the study files (at `e6ea20e6`, which retains `tools/londonfull/station_footprint_study.patch`) and set `dir` to an existing working directory.
Apply the footprint instrumentation (`tools/londonfull/station_footprint_study.patch`) first, then the [station operations instrumentation](../../tools/londonfull/station_operations_study.patch).
The first patch restores the original Harrow and Battersea access roads so the generated control matches the one in the table.
The second patch adds the first-blocker probe, boarding experiments, and the departure hold to that checkout only.

```sh
git apply tools/londonfull/station_footprint_study.patch
git apply tools/londonfull/station_operations_study.patch
go run ./cmd/scenario -preset london-full -output "$dir/default.json"
go run ./cmd/scenario -preset london-full -compact-stations 940GZZDLTWG -output "$dir/plain.json"
go run ./cmd/scenario -preset compact-station -output "$dir/template.json"
python3 tools/londonfull/station_footprint.py "$dir/plain.json" "$dir/template.json" \
    two-short-aisles "$dir/oxford.json"
FOOTPRINT_FILES="$dir/oxford.json" go test ./internal/scenarios -run '^TestFootprintFiles$' -count=1
go run ./cmd/compare -project "$dir/oxford.json" -focus 940GZZLUOXC \
    -patterns destination,hub-burst -burst-size 3 -request-every 8s -arrivals-for 15m \
    -duration 90m -stop-when-drained -platoon-policies virtual -seeds 1,2,3 -format csv
```

The other Oxford layout keys are `baseline`, `one-aisle`, `two-aisles`, `four-short-aisles`, `split-curved-fan`, and `angled-pull-through`.
For slower boarding, repeat the command with `STUDY_SLOW_DOORS=1` or `STUDY_SLOW_DOORS=ultra`.
For the mixed-direction test use `STUDY_MIXED=1`, `-pattern hub-burst`, and `-request-every 4s`.
All load tests use virtual platoons, pickup reassignment, and redistribution unless specified.
The measurement patch checks separation, the simulation contract, and accounting every five simulated seconds.
To repeat the two every-tick checks, remove the five-second condition around `screenCheck` in the temporary checkout.

For a four-pod wave, stage a Compact pod in each free Oxford berth before the run.
Use the same three depot pods in fleet order for every geometry.

```sh
python3 - "$dir/oxford.json" "$dir/wave.json" <<'PY'
import json, sys
from pathlib import Path
source, target = map(Path, sys.argv[1:])
project = json.loads(source.read_bytes())
depot = [p for p in project["fleet"] if p["stationID"].startswith("parking-")]
for berth, pod in enumerate(depot[:3], 2):
    pod.update(stationID="940GZZLUOXC", berthID=f"940GZZLUOXC-{berth:02d}")
target.write_text(json.dumps(project, separators=(",", ":")))
PY
STUDY_WAVE_TO=940GZZLUEUS go run ./cmd/compare -project "$dir/wave.json" -focus 940GZZLUOXC \
    -pattern hub-burst -burst-size 4 -request-every 1s -arrivals-for 5s -duration 30m \
    -stop-when-drained -platoon-policies off,virtual -redistribution-policies off -seeds 1 -format csv
```

To stagger the four orders, change the burst size to one.
Set `STUDY_PAIR_AT=940GZZLUOXC` to test waiting for a boarding neighbor with the same outbound guideway.

For the quieter sites use the mixed-fleet default as the input.
The three geometry keys are `shorter-access`, `junction-side-berth`, and `compact-access`.
Use the same local burst command with each site as the focus.
Omit Heathrow from the station list to reproduce the two-site project.
For the city comparisons use `-pattern profile -bands morning,evening -request-every 6s -arrivals-for 60m -duration 3h`.

```sh
python3 tools/londonfull/station_footprint.py "$dir/default.json" "$dir/template.json" \
    shorter-access "$dir/shorter.json" --stations 940GZZLUHRC,940GZZLUHOH,940GZZBPSUST
```
