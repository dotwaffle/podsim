# London passenger station footprints

On 2026-11-27 the maintainer selected the 287-station layout as the local LondonFull default (`shared-compact`).
The native generator reproduced all three pilot AM peak mean waits with the same 1,797 trips.
These measurements precede the [shorter access roads at Harrow and Battersea](station-operations.md).
The [Express qualification](../contracts/express-shared-track-qualification-proposal.md) covers the original `shared` geometry.
The new default failed the [incident progress gate](shared-compact-qualification.md).

The study compares independent stopping lanes and angled Compact bays at Oxford Circus.
A second experiment applies the paired curved approaches to the 299 ordinary passenger stations of LondonFull Shared Express.
Both experiments keep the passenger berths, fleet, and demand fixed.
The city experiment keeps Waterloo, Bank, the eight existing Compact stations, all parking, and the main guideways as authored.

## Geometry

![Five four-berth layouts at Oxford Circus, drawn at the same scale](oxford-circus-footprints.png)

Orange dots mark stopping positions, dark lines show station tracks, and gray lines show access roads and junction movements.
Each measurement is the smallest rectangle aligned with the platforms that contains the relevant track centerlines, including the extrema of curved track.
The core covers the platforms, bypass, and throat.
The full site adds the station access roads and junction movements up to the mainline portals.
The figures exclude passenger circulation, walls, and structure.

| Four berths at Oxford Circus | Core dimensions | Core area saved | Full site area saved |
| --- | ---: | ---: | ---: |
| Current rows | 60 × 125 m | 0% | 0% |
| Four straight stopping tracks on one side | 90 × 81 m | 3% | 16% |
| Two straight stopping tracks on each side | 90 × 71 m | 15% | 20% |
| Four curved approaches on one side | 60 × 77 m | 38% | 18% |
| Two curved approaches on each side | 60 × 52 m | 58% | 28% |
| Four angled bays on one aisle | 90 × 42.5 m | 49% | 31% |
| Two angled bays on each of two aisles | 90 × 58.5 m | 30% | 25% |

The present 25 m pitch serves two purposes.
It separates the stopping lanes and gives each connecting link in the arrival and departure roads its required 24 m of length plus 1 m for rounding.
The independent layouts connect each row to the entry and exit, so the links no longer set the lateral pitch.
Each curved approach reaches the berth with its tangent parallel to the other berths and has its own forward exit.
The straight-track arms also provide 25 m of straight track on either side of each stop.
The curve speed limit uses the London ramp acceleration of 2 m/s² and the smallest radius of the quadratic curve.

The paired layout puts the first stop 13 m from the bypass on each side.
On the side with two stops, their centers are 13 m apart.
At a two-berth station the stops are 26 m apart across the bypass.
There the saving comes from using both sides and removing the row links.
Each pod can leave its berth without passing through another berth.
Passenger berths in series would put stops behind each other on the same lane.

Ordinary lane pairs can use the swept-body clearance when the geometry proves they stay clear.
An occupied ordinary berth and an unrelated lane still need the ordinary clearance on the same plane.
At Oxford Circus, the paired curved layout fails between the outer approach and the inner berth at pitches of 4, 8, and 12 m.
It passes at 12.5 m.
The service study uses 13 m.
Testing closer rows would require a clearance proof for the parked pod against its neighbor throughout arrival and departure.
The two angled aisles use separate maneuver groups, so a move on one aisle can proceed while the other aisle is busy.
Each group still admits one maneuver at a time.

## City footprint

| Ordinary passenger station | Sites | Combined core area saved | Combined full site area saved |
| --- | ---: | ---: | ---: |
| Two berths | 215 | 49.3% | 19.8% |
| Three berths | 72 | 49.0% | 21.9% |
| Four berths | 11 | 58.4% | 28.0% |
| All sizes, including five berths at King's Cross St. Pancras | 299 | 49.8% | 20.8% |

The summed core rectangle area falls from 1,491,000 to 748,740 m².
The summed full-site area falls from 6.95 to 5.50 million m².
These are sums of station rectangles, without a land survey or a union of overlapping sites.
Project validation and the London layout audit accepted the experimental project with 7,699 lanes, zero hard conflicts, zero soft conflicts, and zero parking gaps.
For curved approaches, the study audit used the bounds of the actual core tracks to define the station area, as it does for Compact stations.
The local generator now uses this rule in the London layout audit.

## Service

The city comparison uses the same AM peak profile, shared infrastructure, 327 Compact pods, and 16 Express pods in every arm.
Each seed offers 599 on-demand trips over one hour and has two more hours to clear.
Each number below is the mean of the three seed results.
The 95th percentile is calculated within each seed.

| Layout | Completed | Mean wait | 95th percentile wait | Mean journey |
| --- | ---: | ---: | ---: | ---: |
| Current rows | 1,797/1,797 | 129.5 s | 533.3 s | 833.6 s |
| Paired curves at all 299 ordinary stations | 1,797/1,797 | 131.3 s | 535.8 s | 837.2 s |
| Paired curves at 287 two- and three-berth stations | 1,797/1,797 | 130.9 s | 539.2 s | 836.8 s |

Over the same 299 sites, changing only the smaller stations saves 46.2% of the combined core area and 19.3% of the combined full-site area.
It keeps the present rows at the 12 largest ordinary stations, including Oxford Circus and King's Cross St. Pancras.

A separate 20-minute run of the 299-station layout checked separation, the state contract, and accounting on all 36,000 ticks.
It offered 449 trips during the first 15 minutes.
At the end of the observation, 207 trips had finished and 242 were in progress.

### Oxford Circus

The local screen directs every trip to Oxford Circus or originates every trip there in bursts of three.
The same three seeds offer 29 or 112 trips in 15 minutes, with 75 more minutes to clear.
This isolates the Compact bays by using the same 327-pod ordinary fleet and the same network outside Oxford for every row below.
The entries are mean seconds to board in the departure runs.

| Four berths | 29 departures | 112 departures | Finished by 90 minutes at higher load |
| --- | ---: | ---: | ---: |
| Current rows | 155 | 628 | 336/336 |
| Four straight tracks on one side | 167 | Unmeasured | Unmeasured |
| Two straight tracks on each side | 164 | 837 | 336/336 |
| Four curved approaches on one side | 160 | 823 | 336/336 |
| Two curved approaches on each side | 156 | 746 | 336/336 |
| Four angled bays on one aisle | 262 | 1,924 | 323/336 |
| Two angled bays on each of two aisles | 169 | 1,347 | 336/336 |

With the actual shared network and fleet, mean waits for 29 departures were 157.5 s on the current rows and 158.0 s on the paired curves.
At 112 departures they were 656.4 and 749.7 s, and the 95th percentiles rose from 1,158 to 1,384 s.
Every accepted trip finished.
For 112 trips arriving at Oxford, mean journey time increased from 1,117 to 1,156 s.
A wait-to-board measure alone misses this arrival-side cost because the passengers board elsewhere.

The paired curves give the smallest station core in the comparison.
The local default uses them at two- and three-berth stations and keeps the original rows at Oxford Circus.
Two aisles let an angled station finish more trips under load than one aisle, but independent forward exits still clear faster.

### Euston

Euston has three passenger berths.
The same departure test on the shared network compares the current layout with the 287-station pilot, including the trip destinations that also changed.
At 29 departures, the mean wait was 177.6 s on the current network and 177.7 s on the pilot.
At 112 departures, it fell from 528.7 to 512.0 s, and the 95th percentile fell from 939.3 to 910.9 s.
Both networks finished all offers in each seed.
The difference from Oxford Circus supports testing each candidate hub with its own departure workload.
See the [individual results for all 148 runs](../measurements/station-footprint.csv).

### Extra berths inside the existing site

Euston fits four independent berths inside the same 60 × 51 m core as the three in the local default.
Its full site stays 109 × 193 m.
Oxford Circus fits six inside 60 × 77 m, compared with 60 × 125 m for its original four.
Its full site shrinks from 124 × 268 m to 124 × 220 m.
The extra berths and their approaches fit inside each site's original track bounds.

The comparison changes one station at a time on the new local default and keeps the fleet, junctions, demand schedules, and starting pods fixed.
Each station has an additional compact control with the same berth spacing as the extra-berth layout.
At Euston this moves one existing berth 0.5 m toward the bypass.
Each row gives the mean across three seeds, with 112 trips per seed in each direction tested separately.

| Station and layout | Berths | Core | Mean departure wait | 95th percentile departure wait | Mean inbound journey |
| --- | ---: | ---: | ---: | ---: | ---: |
| Euston, local default | 3 | 60 × 51 m | 512.0 s | 910.9 s | 914.2 s |
| Euston, compact control | 3 | 60 × 51 m | 517.3 s | 927.9 s | 915.9 s |
| Euston, extra berth | 4 | 60 × 51 m | 519.2 s | 910.4 s | 951.6 s |
| Oxford Circus, local default | 4 | 60 × 125 m | 639.7 s | 1,157.3 s | 1,113.2 s |
| Oxford Circus, compact control | 4 | 60 × 51 m | 761.5 s | 1,389.6 s | 1,148.4 s |
| Oxford Circus, extra berths | 6 | 60 × 77 m | 848.7 s | 1,572.5 s | 1,240.8 s |

At the lower load of 29 departures per seed, the extra berths changed the mean wait by less than 3 s against either compact control.
All offered trips finished in all 72 runs.
Inbound trips occupied every extra berth in every seed.
In the high-load departure runs, pods occupied at most three of Euston's four and two of Oxford's six berths at once.
The default keeps three berths at Euston and four at Oxford Circus.
See the [per-seed waits, journey times, occupancy, and queues](../measurements/paired-berth-capacity.csv).

See the [angled-berth and station departure study](station-operations.md) for independent reversing aisles, departure platoons, boarding times, and shorter access roads.

## Parking

The plain London control has three Compact depots and 36 parking slots.
Rearranging each depot from two queues of six to three of four keeps that capacity and the fleet fixed.
At ten AM peak offers per minute over 20 minutes, both layouts finished all 597 offered trips across three seeds.
Both had a mean wait of 55.2 s and a mean within-seed 95th percentile of 218.7 s.

At 60 offers per minute over 15 minutes, the 200-order queue limit skipped some offers.
Across the three seeds the two-queue layout finished 1,612 of 2,697 offers and the three-queue layout finished 1,619.
Mean waits among served orders were 428 and 429 s, respectively.
The three-queue layout had a longer 95th percentile wait in every seed.
This comparison supports keeping two queues of six at these sites.
The 16 Express parking berths beside Waterloo are independent berths.

## Reproduce

Use a temporary checkout with the study files (at `e6ea20e6`, which retains `tools/londonfull/station_footprint_study.patch`).
Set `dir` to a working directory for the study files.
The study instrumentation (`tools/londonfull/station_footprint_study.patch`) restores the access roads that the measurements used at Harrow and Battersea.

```sh
git apply tools/londonfull/station_footprint_study.patch
go run ./cmd/scenario -preset london-full -express shared -output "$dir/shared.json"
go run ./cmd/scenario -preset compact-station -output "$dir/bays.json"
python3 tools/londonfull/station_footprint.py "$dir/shared.json" "$dir/bays.json" \
    split-curved-fan "$dir/paired.json" --stations all
go run ./cmd/projectcheck -project "$dir/paired.json"
```

Open the resulting project in the editor or start the server with `-project "$dir/paired.json"`.
Add `--max-berths 3` to try only the 287 smaller stations.
Omit `--stations all` for Oxford Circus alone, or give a comma-separated list of ordinary station IDs.
The six output fields give the station ID, berth count, core length and depth, and full-site length and depth in meters.
To reproduce the angled comparisons, generate the common control with `-preset london-full -compact-stations 940GZZDLTWG`.
That keeps the fleet Compact and leaves room for new maneuver groups.
LondonFull Shared Express already uses all eight groups.
Select `one-aisle` or `two-aisles` with the control as the first input.

For the extra-berth comparison, generate the paired-berth control in the same checkout.
Use zero extra berths for the matched compact control.
For Oxford Circus use `940GZZLUOXC` and two extra berths.

```sh
go run ./cmd/scenario -preset london-full -output "$dir/default.json"
python3 tools/londonfull/station_footprint.py "$dir/default.json" "$dir/bays.json" \
    infill "$dir/euston-four.json" --stations 940GZZLUEUS --extra-berths 1
```

For an ordinary-fleet service comparison, use each project from the same control with the same command.

```sh
go run ./cmd/compare -project "$dir/candidate.json" -focus 940GZZLUOXC \
    -patterns destination,hub-burst -burst-size 3 -request-every 30s \
    -arrivals-for 15m -duration 90m -stop-when-drained \
    -platoon-policies virtual -seeds 1,2,3 -format csv
```

The stress screen uses `-request-every 8s`.
The comparison command reads the mixed fleet and its order contract from the generated project.
The safety oracle, state contract, and accounting checks ran at five-second intervals in the comparisons.
For the separate every-tick observation, remove the five-second condition on `screenCheck`.

```sh
FOOTPRINT_FILES="$dir/paired.json" go test ./internal/scenarios -run '^TestFootprintFiles$' -count=1
go run ./cmd/compare -project "$dir/paired.json" -focus 940GZZLUOXC \
    -pattern profile -bands am-peak -request-every 6s -arrivals-for 60m \
    -duration 3h -stop-when-drained -platoon-policies virtual -seeds 1,2,3 -format csv
```
