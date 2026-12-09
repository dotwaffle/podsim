# Station entry queues at Waterloo and Oxford Circus

At Waterloo, the first admission onto the station approach can reserve track all the way to the selected berth.
A pod taking berth five needs 310 m in that first grant.
A pod waiting for another berth can therefore hold up a second feeder road while the track immediately ahead is empty.
The [earlier Wharf incident study](waterloo-junctions.md) found that the owner of the first blocking resource was usually another arrival.

## Clearing the entry junction

The simulator reserves a continuous junction crossing in one grant.
At a lane endpoint the pod must also own the first cell on the next lane.
If that cell starts another conflict zone, the grant extends again.
An approach with an independently reservable track cell lets a pod clear the entry junction before the berth inlet is available.
The next feeder head can then compete for the junction.

We kept the five Waterloo berths, six feeder roads, fleet, and timetables fixed.
Each extension adds straight track between the entry and the first row and between the last departure junction and the exit.
It moves all five berth rows by the same distance along the arrival lane.
On feeder road 01 we measured the actual end of the Compact grant for each berth and screened the resulting network for clearance.

| Additional length | End of first grant for berth five | Mean wait | Mean of seed p95 waits | Boarded during offers |
| ---: | --- | ---: | ---: | ---: |
| 0 m | Berth five inlet, 310 m | 862 s | 1,646 s | 118 |
| 20 m | Berth five inlet, 330 m | 943 s | 1,807 s | 112 |
| 40 m | First arrival link, 91 m | 627 s | 1,134 s | 141 |
| 60 m | First arrival link, 90 m | 616 s | 1,111 s | 142 |

Each row uses the same three 15-minute bursts of on-demand departures, 112 parties per seed.
The separate Wharf incident pilot also offers named Express parties.
All 336 trips finished in each layout.
Adding 20 m made the reservation longer and increased the wait.
The 40 m option gained 23 boardings during the burst, one fewer than the 60 m option.
Both layouts occupy more land at Waterloo.
Trying to fit the extra 40 or 60 m inside the original footprint made the lanes between rows shorter than the 40 m minimum for the shared Express geometry.
The layout validator rejected both.

With alternating arrivals and departures, the 60 m extension cut the mean wait from 477 to 355 s.
All 672 mixed-direction trips finished in both layouts.
We also checked every tick of mixed seed 1 on the control and the 40 m extension.
Both completed all 224 trips and passed separation, the independent body check, and the simulation contract.
On that schedule the 40 m extension cut mean wait from 475 to 363 s and mean order-to-alight time from 2,155 to 1,782 s.
At Oxford Circus, a 40 m extension cut the departure-burst mean wait from 640 to 523 s and raised boardings during offers from 137 to 156.

### Keeping the original Waterloo footprint

Two other layouts moved only the entry node.
Both passed project validation, the London layout audit, and the parking clearance check.
The first moved the entry 47 m toward the exit and 21 m away from the berth rows.
The second used 53 m and 34 m.
The feeder's first grant ended on the first arrival link in both layouts, at 89 and 110 m respectively.
Both retained the original 124.77 by 398.6 m site and all five berths.

Neither improved the departure burst.
The two mean waits were 919 and 908 s, with 112 and 109 boardings during offers, against 862 s and 118 boardings in the control.
In the first layout, stopped feeder heads reported a junction as their first blocker in 2,707 one-second samples, down from 6,415.
Track cells now accounted for 4,819 samples, up from zero.
Shortening the first grant alone did not clear the queue faster.

## Admission order and platoons

The default grants requests by emergency status, priority, and waiting time.
It has no round-robin turn per feeder road.
We tested whether a second eligible pod from the last admitted road should get the next turn.
The preference expires in 30 seconds, covers at most two consecutive grants, and leaves the existing grant and motion checks in force.
No pod waits to form a pair.

Across both load directions and three seeds, the pair rule changed the order of requests 5,703 times at Waterloo and 6,058 times at Oxford Circus.
Both stations had the same passenger waits and completion counts as the control on every schedule.
At Waterloo the control already recorded 44,213 follower-seconds on the approaches.
The limiting grant still covered the same occupied track after the priority change.

A second rule requested track based on the current speed plus two seconds of acceleration, capped at the current lane limit.
It kept the existing stopping distance and safe following gap.
Mean departure-burst wait rose from 862 to 872 s at Waterloo and from 640 to 646 s at Oxford Circus.

### Platoon eligibility at Oxford Circus

Raising the speed threshold to form a link on an approach from 50% to 80% of the lane limit left Oxford with zero linked approach samples.
At Waterloo it changed the mean departure wait by less than a second.
Oxford had a different constraint.
An outgoing station road with a lower speed limit prevented two incoming pods from linking even when neither could use that road on the way to a berth.
See [the speed-limit rule](../contracts/london-fillets-proposal.md#31-platoons-and-one-speed-limit).

The experiment kept the one-speed test for the rest of each pod's committed route.
For an unbanked destination it also followed every directed path out of the entry, stopping each search at a berth, exit, or another station boundary.
Every speed found had to match the route.
This check includes possible terminal paths after berth selection and includes lanes without a station tag.
It changed the destination check only for Oxford and kept the operating speed limits, braking, shared-route requirement, and following gap.

| Oxford load | Control mean wait | Trial mean wait | Control p95 | Trial p95 | Boarded during offers, control / trial |
| --- | ---: | ---: | ---: | ---: | ---: |
| Departure bursts | 640 s | 598 s | 1,157 s | 1,094 s | 137 / 145 |
| Alternating arrivals and departures | 355 s | 344 s | 1,110 s | 1,031 s | 432 / 433 |

Departure bursts had 7,557 linked follower-seconds on the approaches, up from zero.
Mean order-to-alight time fell in all three departure bursts.
In the alternating load it rose from 1,552 to 1,590 s, with an increase on every seed.
In the first mixed seed, the independent body check, the simulation contract, and the separation check passed at every tick.
At tick 9,960 the physical restore kept a linked approach follower and its leader, and the restored run passed the same checks for ten more simulated seconds.
The rule improves boarding at a busy origin, but the mixed-direction runs do not justify a network-wide change.

### Linking empty pods on the same feeder

Two narrower rules kept the arrival-path speed test but allowed a new link only when both pods were already on the same incoming station road and bound for Oxford.
The second rule also required both pods to be empty.
Existing links could drain through the station, and an occupied pod kept its ordinary motion controls.

| New link eligibility | Burst boardings | Burst mean wait | Burst order to alight | Mixed mean wait | Mixed order to alight |
| --- | ---: | ---: | ---: | ---: | ---: |
| Control | 137 | 639.7 s | 1,424.8 s | 355.1 s | 1,552.3 s |
| Same feeder | 141 | 630.4 s | 1,414.4 s | 352.7 s | 1,553.7 s |
| Two empty pods on the same feeder | 141 | 630.4 s | 1,414.4 s | 352.5 s | 1,547.0 s |

The empty-pod rule kept the destination-only result because occupied arrivals could not form a new link under it.
All 672 mixed trips completed.
On mixed seed 1, all per-tick motion checks passed and a linked follower kept its leader through a physical restore at tick 13,770.
It had the best mixed order-to-alight result of the four link rules.
The benefit was small and varied by seed.
For example, departure-burst wait rose from 614 to 630 s on seed 3, and the three-seed burst p95 went from 1,157 to 1,162 s.

### Second-site check at Stratford

Stratford and Oxford each have four passenger berths, six feeder roads, and no separate station banks.
Four Stratford feeders and all nine directed arrival links allow 14 m/s.
We compared the ordinary rule with links between two empty pods on the same incoming feeder, using the same three schedules per load.

| Load | Boardings during offers, ordinary / linked | Mean wait, s | Mean seed p95 wait, s | Mean order to alight, s |
| --- | ---: | ---: | ---: | ---: |
| Departure burst | 112 / 108 | 908.2 / 907.8 | 1,681.1 / 1,705.6 | 2,069.4 / 2,069.6 |
| Alternating arrivals and departures | 389 / 395 | 521.3 / 519.5 | 1,648.3 / 1,638.2 | 2,279.3 / 2,271.8 |

Each burst arm completed all 336 trips.
Both mixed arms completed 671 of 672 trips in 90 minutes, with the same seed still outstanding.
Extending that seed by 85 simulated seconds let both arms drain at 5,485 s.
Including the last trip, mixed order-to-alight time averaged 2,282.8 s under the ordinary rule and 2,275.3 s with linking.
Mixed seed 1 passed 162,000 per-tick checks and kept the linked follower and its leader through a physical restore at tick 12,270.
The new rule produced 14,033 linked follower-seconds during the burst runs and 2,580 in mixed traffic.
The ordinary rule produced zero at the focus approach.
The mixed gain and the lower burst boarding count support keeping the rule experimental.

## Bank and Monument under incidents

Two emergencies on different feeders missed the 600 s deadline at Bank in the [local default qualification](shared-compact-qualification.md).
We replayed the failing incident branch on two layouts with almost the same additional footprint.
One retained the two berths and added 40 m before the first row.
The other put a third berth one row beyond the original two.
The site is 123.03 m wide in all three layouts.
Its depth is 264.93 m in the control, 304.93 m with the extension, and 305.93 m with the third berth.
Each layout passed the static network and parking audits.

Each layout ran its own reference, then used the same incident seed, warm period, save, and rewind schedule.
The driver selects eligible pods at the time of each incident, so record counts can change across layouts.

| Bank layout | Late emergencies | Longest unblocked | Mean wait | Trips completed | Peak queue | Time to settle |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Two berths, original | 2 of 14 | 767.7 s | 418.5 s | 1,328 | 178 | Did not settle |
| Two berths, 40 m longer approach | 0 of 12 | 141.6 s | 359.6 s | 1,359 | 155 | 862 s |
| Three berths, one extra row | 0 of 12 | 128.9 s | 355.4 s | 1,366 | 159 | 730 s |

Both candidates passed the branch with one save and six rewinds.
All three accepted the same 239 named Express parties, carrying 2,640 passengers.
The third berth accepts Compact, Legacy and Express pods.
It completed seven more trips than the longer approach at the cost of one extra meter of site depth.

The ordinary two-way bursts reversed that ranking.
On the three matched seeds, mean wait fell from 378.4 to 343.7 s with the longer approach, and the mean of the seed p95 waits fell from 1,206.5 to 1,057.7 s.
All 672 trips completed with both the original and extended two-berth layouts.
Mean order-to-alight time fell from 1,881.4 to 1,692.3 s.
On mixed seed 1, the extended two-berth layout completed all 224 trips with the independent body, separation and simulation contract checks on every tick.
With the third berth, seed 1 still had 89 of 224 trips unfinished at 90 minutes.
Extending seed 1 to three hours gave the same 135 completions and 104 station exits as at 90 minutes.
During each of those extra 5,400 simulated seconds, the head of each of roads 01, 04, 05, and 08 reported a refusal for an occupied track cell.
The third berth completed 583 of the 672 trips across the three seeds.
Counting only completed journeys would favor that layout by leaving out its unfinished trips.
For both routine traffic and the incident branch, the two-berth station with the longer approach is the candidate for a full qualification run.

### Circular wait on the Bank to Cannon Street link

On mixed seed 1, we followed the owner of each refused track cell from the head of each blocked road.
Roads 01, 04, 05, and 08 all led to the same five pods.
The chain for each road was identical at 90 minutes and at 2 hours, 59 minutes, 59 seconds.
Every request in this cycle needed cell zero of the listed lane.

| Waiting pod | Requested lane | Pod that held the cell |
| ---: | --- | ---: |
| 251 | `london-link-094-ab-2` | 118 |
| 118 | `940GZZLUCST-move-01-01` | 209 |
| 209 | `london-link-094-ba-1` | 170 |
| 170 | `london-link-094-ba-2` | 147 |
| 147 | `london-link-094-ab-1` | 251 |

Pods 118 and 170 had destinations at Bank berths one and two.
Pod 147 had a destination at Cannon Street berth two.
Changing the order of arrivals on the four feeders cannot release any of these five cells.

## Wharf under incidents

The Wharf control repeated emergency `i1.17` on `express-08` in seed 2.
In the 45-minute incident pilot and its 30-minute clear, the longest time free of faults was 699.9 s, above the 600 s limit.
The same incident input and progress rule ran on the network with the 60 m Waterloo extension.

| Seed 2 incident arm | Longest unblocked emergency | Late records | Peak queue | Mean wait | Completed | Interrupted |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Original Wharf | 699.9 s | 1 | 96 | 229 s | 835 | 17 |
| Waterloo plus 60 m | 340.5 s | 0 | 130 | 296 s | 832 | 19 |

Each arm ran with its own reference queue.
The longer entry cleared the pilot's emergency deadline but increased the peak queue and the passenger wait.

The six-hour run on the same seed gave a different passenger result.
The control numbers come from the [Wharf release record](../contracts/express-wharf-qualification-proposal.md).
The 60 m extension ran the same incident and reference inputs, with separation checks on 708,012 ticks and 26,230 independent body checks during the incident arm.

| Six-hour seed 2 incident arm | Longest unblocked emergency | Late records | Queue peak | Mean wait | Completed | Time to settle |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Original Wharf | 699.9 s | 1 of 87 | 200 | 634.9 s | 5,608 | 221 s |
| Waterloo plus 60 m | 373.7 s | 0 of 85 | 150 | 420.2 s | 5,854 | 524 s |

The new layout passed the emergency and queue gates on this arm.
It interrupted 119 trips and completed 246 more than the original.
The peak queue fell by 50, although it took longer to settle after the clear.
Its reference completed 5,961 trips, with a peak queue of 130 and a mean wait of 322.2 s.
At that stage, the other seed, the emergency-only arms, and the release cadence of an independent body check at every incident tick still needed to run before a Wharf rollout (those two-seed six-hour runs later completed and passed below).

## Shorter roads at three quieter stations

We ranked the remaining three-berth stations by the largest share of trip ends in any of the six demand bands.
Queensbury, Balham, and Chalk Farm were next after the three in the previous study.
At each site we moved the core 10 m toward the junction and kept the mainline portals fixed.
Each layout passed the project, clearance, and parking audits.
The areas are the station-axis bounding rectangles, including the feeder roads.

| Station | Site area saved | Reduction | Mean burst wait, current / shorter | p95, current / shorter |
| --- | ---: | ---: | ---: | ---: |
| Queensbury | 1,214 m² | 6.5% | 1,180.0 / 1,178.8 s | 1,562.6 / 1,557.6 s |
| Balham | 1,225 m² | 6.5% | 801.1 / 795.9 s | 1,142.5 / 1,130.4 s |
| Chalk Farm | 1,215 m² | 6.5% | 661.3 / 661.4 s | 1,093.3 / 1,093.6 s |

All sites completed the same 336 trips in each direction and had identical boarding counts during the offer window before and after the move.

Combining Queensbury and Balham gave the same local burst results as the single-site layouts.
Across three one-hour morning profiles, mean wait changed from 317.3 to 316.9 s.
The evening mean held at 176.0 s.
Including Chalk Farm saved 3,654 m² across the three sites.
With all three sites changed, each local result matched its single-site trial.
The city mean was 316.8 s in the morning and 176.0 s in the evening.
All three layouts completed all 1,797 trips in each band.
The mean of the three seed p95 waits was 1,064.0 s in the morning and 463.4 s in the evening on all layouts.

### Northolt

Northolt was the next three-berth station in the six-band demand ranking.
Its boardings plus alightings peaked in the morning at 0.97% of all network trips in that band.
The control was the local `london-full` default at `cb391dea`.
Moving the core 10 m toward the junction reduced the full-site rectangle from 120.87 × 151.70 m to 120.87 × 141.70 m.
This saves 1,209 m² (6.6%) with the same three berths and 60 × 51 m core.
Both layouts passed project validation and the London clearance and parking audits.

Each layout completed all 4,266 offers across 12 matched schedules.
Times below are seconds, averaged across three seeds.
Each p95 is the mean of the three within-seed percentiles.

| Workload | Offers per layout | Mean wait, current / shorter | p95 wait, current / shorter | Mean journey, current / shorter |
| --- | ---: | ---: | ---: | ---: |
| Arrivals at Northolt | 336 | 22.8 / 22.8 | 127.6 / 127.6 | 1,869.3 / 1,879.9 |
| Departure bursts from Northolt | 336 | 1,231.8 / 1,230.8 | 1,592.7 / 1,588.6 | 2,961.4 / 2,959.7 |
| London morning | 1,797 | 315.8 / 315.8 | 1,063.4 / 1,063.4 | 1,289.7 / 1,289.6 |
| London evening | 1,797 | 177.8 / 177.8 | 470.3 / 470.3 | 800.0 / 800.0 |

Journeys to Northolt took 10.6 s (0.57%) longer on average, with changes of +26.0, −7.8, and +13.6 s by seed.
The p95 inbound journey rose from 2,892.7 to 2,920.5 s.
At the 90-minute cutoff, both layouts still had one trip in progress on departure seeds 1 and 3.
The same schedules ran to completion with a three-hour limit.
All four finished within 49 s of the original cutoff.
The shorter roads are a candidate for saving space at Northolt.
The local default retains the original roads.

To reproduce the screen, export `london-full` and use the `shorter-access` layout with `--stations 940GZZLUNHT`.
Run the local comparison below with Northolt as the focus, virtual platoons, and seeds 1 to 3.
Run the city profiles with `-pattern profile -bands morning,evening -request-every 6s -arrivals-for 60m -duration 3h`.
The screen checked separation, the simulation contract, and order accounting every five simulated seconds.
The [per-seed results](../measurements/northolt-access.csv) include the schedule IDs and both cutoff windows.

### Temple, Turnpike Lane, and Northolt

We compared 5 m and 10 m shorter access roads at each station against the local default at `32ccd1bb`.
All six layouts passed project validation and the London clearance and parking audits.
All 54 single-station runs completed their 112 scheduled trips.
The table gives the changes from the control in seconds, averaged across three matched seeds.

| Station | Shorter roads | Mean inbound journey | p95 inbound journey | Mean departure wait | p95 departure wait |
| --- | ---: | ---: | ---: | ---: | ---: |
| Temple | 5 m | −0.6 | −7.1 | −5.5 | −17.1 |
| Temple | 10 m | +6.0 | −7.3 | +2.5 | +5.7 |
| Turnpike Lane | 5 m | −2.7 | −0.3 | 0.0 | −1.1 |
| Turnpike Lane | 10 m | −3.0 | −0.6 | −0.7 | −1.5 |
| Northolt | 5 m | −2.6 | +0.1 | −0.7 | −2.6 |
| Northolt | 10 m | +10.6 | +27.8 | −1.0 | −4.2 |

The combined layout uses 5 m at Temple and Northolt and 10 m at Turnpike Lane.
This keeps the shorter mean inbound journeys at all three sites and the lower departure waits at Temple.
The full-site rectangles shrink by 626 m² at Temple, 1,242 m² at Turnpike Lane, and 604 m² at Northolt.
Together these rectangles occupy 2,473 m² less space (4.2%).
All three retain their 60 × 51 m passenger cores and three berths.

The native generator produced network SHA-256 `d2b26e327d8d9252866750ea61a250220aa57403f65db1bfabb757b564ec718c`.
Three numeric values differed from the geometry script's network by at most 7.2 × 10⁻¹⁵.
The combined passenger and incident runs use the native network.

The candidate and the control each completed all 12,798 trips on 36 matched schedules.
These included arrivals and departure bursts at all three stations and one hour of demand in each of the six London bands.
The largest increase in mean city wait on an individual seed was 0.10 s (morning, seed 2).
Across three seeds, morning mean wait rose 0.03 s and p95 wait rose 0.64 s.
Late-band mean wait fell 0.30 s and p95 wait fell 2.16 s.
The absolute change in mean wait was under 0.01 s in each of the other four bands.
The [per-seed results](../measurements/station-access.csv) include the control and each geometry, schedule IDs, and journey times.
Local comparisons used the Northolt settings above.
City comparisons used the same settings as Northolt with all six bands.
To reproduce the combined project, apply the [generator patch](../../tools/londonfull/three_station_access.patch) in a scratch checkout at `32ccd1bb`.
Export `london-full` with `cmd/scenario` and confirm the network digest above before running the schedules.

The one-hour incident CI case passed with 162,848 full and lateral checks each.
The two six-hour release seeds passed in 52 min 18 s on a local service limited to 6 GiB with swap disabled.
The four checked arms each saved and rewound six times.
Each motion check ran 2,828,476 times across those arms.
All 321 observed emergency records met the 600 s deadline.
The longest unblocked emergency took 435.3 s.

The table compares the archived default release run with this candidate.
Both runs used the same seeds and the default project matches the archived control, but the earlier run predates the empty-pod recovery change.
Incident traffic can also diverge as vehicle positions change.

| Seed | Arm | Trips completed, default / candidate | Mean wait (s), default / candidate | Time to settle (s), default / candidate |
| ---: | --- | ---: | ---: | ---: |
| 1 | Emergencies | 4,834 / 4,700 | 587.6 / 627.3 | 1 / 1 |
| 1 | Mixed incidents | 4,304 / 4,227 | 776.4 / 780.3 | 428 / 1 |
| 2 | Emergencies | 5,069 / 5,071 | 353.6 / 350.6 | 1 / 1 |
| 2 | Mixed incidents | 4,950 / 4,672 | 550.0 / 700.1 | 819 / 1,214 |

#### Same-version replay of mixed incidents on seed 2

The local default at `b5d16bc7` ran the six-hour seed 2 reference and mixed-incident cases in 25 min 45 s.
It used the same simulator code as the three-station candidate.
The default reproduced all three measurements in the last row of the table and all 72 five-minute queue readings from the archived run.
The default ran both motion checks 707,204 times and all 88 observed emergencies met the deadline.

Without incidents, mean wait was 345.3 s on the default and 349.1 s on the candidate.
With mixed incidents, the candidate increased mean wait by 150.1 s (27.3%) and completed 278 fewer trips (5.6%).
Recovery after the faults cleared took 6 min 35 s longer.
Keep the current default.

The [five-minute queue readings](../measurements/station-access-incident-queue.csv) narrow the next investigation to simulated minutes 70 to 90.
At minute 70 the default had 97 pending orders and the candidate had 93.
By minute 90 the counts were 96 and 130.
The largest gap was 71 orders at minute 230 (128 and 199).
The maintainer deferred the desktop Chrome review.

#### Paired trace of the Waterloo and Bank queues

Both layouts reproduced all 18 five-minute queue counts through minute 90 of the seed 2 mixed-incident run.
Each passed 162,987 full checks and 162,987 lateral checks.
From minutes 70 to 90, the trace recorded pending orders, pod waits, berth occupancy, and active incidents every five seconds.
Each sample precedes the driver events for that tick.

| Minute | Express orders waiting, default / candidate | On-demand orders waiting, default / candidate | Occupied Waterloo berths, default / candidate |
| ---: | ---: | ---: | ---: |
| 70 | 56 / 55 | 41 / 38 | 1 / 5 |
| 75 | 52 / 64 | 37 / 37 | 3 / 5 |
| 80 | 52 / 63 | 33 / 35 | 1 / 3 |
| 85 | 52 / 76 | 33 / 34 | 2 / 2 |
| 90 | 51 / 90 | 45 / 40 | 2 / 1 |

The same fault started on `express-07` at tick 120,402 in both runs.
On the default, the pod stopped at Waterloo berth 01.
On the candidate, it stopped on the shared Waterloo-to-Bank lane.
From minute 70 through 76 min 40 s, three other stopped pods had blocker chains ending at that fault on every candidate reading.
The default had none.
The first sample after the fault cleared was at 76 min 45 s.

At minute 75, all five candidate Waterloo berths held Express pods and both Bank berths held ordinary pods.
Five Waterloo Express orders reported that they were waiting for destination access.
On the Bank-to-Waterloo line, 11 stopped pods had blocker chains ending at `express-06` in Waterloo berth 04.
At minute 80, after the fault cleared, ten stopped pods on that line still had chains ending at berth 04, then occupied by `express-14`.

At minute 90, the candidate had 39 extra Express orders waiting, including 30 at Waterloo, and five fewer on-demand orders.
Both layouts had accepted 1,241 orders.
Across all 241 samples per layout, neither showed a stopped pod with a wait reason on a tagged approach or entry lane at Temple, Turnpike Lane, or Northolt.
These [five-second measurements](../measurements/station-access-blockers.csv) locate the observed congestion on the shared Express corridor.
The trace begins after the fault started, so it cannot identify which geometry change put `express-07` on the line.

#### Suppressing the fault on express-07

We replayed each layout through minute 90 and suppressed the fault command for `express-07` at simulation tick 120,402.
The driver drew the fault time and target before skipping that command and its scheduled clear.
Both replays matched their respective original queues at all 13 five-minute readings before the fault.
Each passed 162,985 full checks and 162,985 lateral checks.
All four cases accepted 1,241 orders by minute 90.

| Layout at minute 90 | Fault on express-07 | Waterloo Express orders waiting | All Express orders waiting | All orders waiting | Completed trips |
| --- | --- | ---: | ---: | ---: | ---: |
| Default | Present | 39 | 51 | 96 | 984 |
| Three shorter approaches | Present | 69 | 90 | 130 | 955 |
| Default | Suppressed | 38 | 49 | 92 | 991 |
| Three shorter approaches | Suppressed | 32 | 43 | 83 | 987 |

At minute 75 the candidate had five Waterloo Express orders waiting for access to Bank with the fault present.
It had zero at every five-second reading from minute 70 through 90 with the fault suppressed.
The default had zero in both cases.
Across the 20-minute interval, the candidate averaged 16.0 more pending Express orders than the default with the fault and 2.7 fewer without it.
These are queue lengths sampled every five seconds up to, but excluding, minute 90.
The [minute-by-minute measurements](../measurements/station-access-fault-suppression.csv) also give on-demand queue lengths and trip completions.

Suppressing the fault reversed the Express queue gap on seed 2 and narrowed the trip completion deficit from 29 to four.
Within each layout, the submitted order count matched the original at all 241 detailed readings.
The other observed incidents started at the same ticks with the same kinds, although some affected different pods as traffic changed.
The result includes those downstream effects.
Keep the current default and compare both layouts on a fresh mixed-incident seed with normal fault sampling before deciding on adoption.

#### Fresh mixed-incident comparison on seed 3

Both layouts ran six simulated hours with normal fault sampling, followed by 30 minutes of recovery with demand still active.
The two runs used the simulator at `3b01f67c` and finished in 34 min 24 s under a shared 6 GiB memory limit.
The table includes trips and waits through the end of recovery.

| Seed 3 run | Completed trips, default / shorter | Mean wait (s), default / shorter | Time to settle (s), default / shorter |
| --- | ---: | ---: | ---: |
| Incident-free reference | 5,073 / 5,078 | 461.2 / 467.9 | N/A |
| Mixed incidents | 4,201 / 3,718 | 766.4 / 898.5 | 1,091 / 1,237 |

At minute 90, both mixed runs had accepted 1,261 orders and had 96 waiting.
The default had 35 Express orders waiting and the shorter layout had 36.
By minute 180, those counts were 139 and 186.
The first five-minute reading at the 200-order queue limit came at minute 240 on the default and minute 145 on the shorter layout.
At six hours, both queues held 199 orders, but the default had accepted 4,291 orders and the shorter layout had accepted 3,826.
The [five-minute measurements](../measurements/station-access-seed3.csv) include both directions of Express service and a separate count for Waterloo-to-Bank orders.

Both mixed runs passed the incident checks, including six saves and six rewinds each.
The default passed 707,071 full and lateral motion checks each, and the shorter layout passed 707,020 of each.
All 80 observed emergencies on the default and all 78 on the shorter layout met the 600 s deadline.

The maintainer kept the current approaches at Temple, Turnpike Lane, and Northolt and closed this combined layout study.
The shorter layout saves 2,473 m² across the three sites, but mixed-incident mean wait increased by 27.3% on seed 2 and 17.2% on seed 3.
Completed trips fell by 5.6% and 11.5%, respectively.
Seed 3 reproduced the loss of service later in the run.
The queue samples do not identify which incident or station change caused it.
The [corridor fault comparison](corridor-fault-recovery.md) isolates one pod fault on the adopted layout and traces the return service after clearance.

## Combined Bank and shorter-station layout

The native generator trial adds 40 m at Bank and shortens the approaches at Queensbury, Balham, and Chalk Farm by 10 m each.
The measured rectangles gain about 4,921 m² at Bank and save 3,654 m² elsewhere, a net increase of about 1,267 m².
The separate Wharf trial adds 60 m at Waterloo, about 7,486 m².

The combined layout drained all 6,282 parties across 27 matched schedules.
Each p95 below is the mean of the three seed p95 values.

| Load | Mean wait, original / combined (s) | p95 wait, original / combined (s) |
| --- | ---: | ---: |
| Bank, alternating arrivals and departures | 378.4 / 343.7 | 1,206.5 / 1,057.7 |
| Queensbury departure burst | 1,180.0 / 1,178.2 | 1,562.6 / 1,551.8 |
| Balham departure burst | 801.1 / 793.0 | 1,142.5 / 1,126.4 |
| Chalk Farm departure burst | 661.3 / 661.3 | 1,093.3 / 1,093.6 |
| City morning profile | 317.3 / 315.8 | 1,064.0 / 1,063.4 |
| City evening profile | 176.0 / 177.8 | 463.4 / 470.3 |

At Bank, mean order-to-alight time fell from 1,881.4 to 1,692.3 s.
The previously failing incident branch cleared all 12 emergencies within the deadline.
The longest took 141.6 s, compared with 767.7 s on the original paired layout.

### Six-hour incident runs

Each candidate ran two seeds with a reference, emergency-only, and mixed-incident arm per seed.
Each checked arm saved and rewound six times.
Both release runs finished inside the two-hour wall limit with no demotions or late emergency records.

| Candidate | Wall time | Emergency records | Longest unblocked emergency | Ticks checked by both motion oracles |
| --- | ---: | ---: | ---: | ---: |
| Bank and three shorter stations | 70 min 24 s | 316 | 460.7 s | 2,828,536 |
| Wharf with 60 m added at Waterloo | 80 min 56 s | 314 | 537.5 s | 2,831,698 |

In Wharf's previously failing mixed seed 2, the longer approach cut mean wait from 634.9 to 420.2 s and peak queue from 200 to 150 orders.
Settling after the last fault cleared, with demand still running, took longer, from 221 to 524 s on Wharf seed 2 and from 15 to 677 s on seed 1.
For the combined Bank layout, mixed queues took 428 and 819 s to settle, compared with 127 and 44 s on the original paired layout.

### Branch and CI checks

The combined Bank layout passed all nine checked branches, including the former Bank failure.
All 93 observed emergencies met the deadline.
The CI case passed both motion checks on 162,848 ticks.

Wharf passed its CI case on 162,981 ticks and eight of nine checked branches.
Seed 1, mixed incidents, branch 1 failed the progress check after the last active fault cleared.
Demand continued, and the check found no passing sample in 30 simulated minutes.
At the final sample, Compact pod `london-pod-020` still had the fault hold bit set.
It reported no wait reason or blocking pod.
All 15 observed emergency records in this branch met the deadline.
The branch queue peaked at 93 orders, below its reference peak of 95.

A replay of that branch reproduced both the reference and incident outcomes.
When fault `i10.48` cleared, pod 020 was empty with 26,474 m left on its recovery route to White City.
Even at the posted limits, it needed at least 1,891 s to reach its destination.
The pod moved at every one-second sample and had 1,323 m left when the 1,800 s deadline expired.
It released its hold by second 1,902, after reaching White City berth 01.
The extra 102 s were observed after the qualification measurement ended.
The maintainer adopted the 60 m Waterloo extension for the opt-in Wharf preset and approved the [empty recovery deadline](../contracts/recovery-drive-gate-proposal.md#option-a-in-detail).
The native export matches the release candidate byte for byte.

The amended gate passed on the same seed and branch.
At the last clear the remaining lanes and compatible berth path gave pod 020 a baseline of 56,838 ticks (1,894.60 s).
Its deadline was 110,838 ticks (3,694.60 s).
It reached the berth at tick 57,051 and released its hold at tick 57,052.
The 3,052 ticks beyond the original cutoff took 3.48 wall seconds.
All other progress predicates held together at the first one-second sample.
The incident arm again completed 1,584 trips, interrupted 25, and recorded no late emergency among 15.
Mean passenger wait was 209.5 s and the queue peaked at 93.
The original reference and incident results matched for demand, commands, safety checks, queues, waits, and incident counters through the 30-minute cutoff.
The earlier failure remains on record under its original gate.

### Tick timing and qualification status

The combined layout passed the emergency worst-case test and the cold and warm sampled-tick and choice tests.
The timed incident soak failed in the first two batches.
It compares each incident run with a reference on the same preset and seed.
The maximum may be at most twice the reference, and the median at most 10% above it.

| Batch and seed | Median, incident / reference | Maximum, incident / reference | Failed limit |
| --- | ---: | ---: | --- |
| Initial, seed 1 | Within limit | 299.118 / 27.284 ms | Maximum |
| Isolated rerun, seed 2 | 127.289 / 77.145 µs | 189.120 / 15.554 ms | Median and maximum |

Seed 1 passed on the rerun, with maxima of 16.156 and 15.410 milliseconds.
The earlier shared layout also missed the initial timing gate but passed on the rerun.
The measurements leave the source of the variation open.
A diagnostic repeat passed the two seeds that had missed a limit.
The maintainer then approved local adoption if one complete isolated batch passed on the exact candidate.
The three incident medians and maxima below passed both limits on November 27, 2026.

| Seed | Median, incident / reference (µs) | Maximum, incident / reference (ms) |
| ---: | ---: | ---: |
| 1 | 74.250 / 72.987 | 10.765 / 8.017 |
| 2 | 77.756 / 74.189 | 9.947 / 8.133 |
| 3 | 80.181 / 77.016 | 14.619 / 7.444 |

The combined layout is now the local `shared-compact` default.
Its network SHA-256 is `fde1ae10d2b1103236ede6a2dbd8d310171dc4aae2b92ca871592962acbeb211`.
The archived release export matches the adopted preset byte for byte.
Formal qualification still requires desktop review.

The original Wharf branch miss stopped the conditional server-cost and tick-timing runs in that batch.

### Server cost of the combined layout

Each server ran twice at speed 60 with a streaming client, reversing the case order on the second pass.
Each sample covered 60 wall seconds.
All ten samples delivered between 59.97 and 60.03 simulated seconds per wall second.

| Project | Server CPU (s) | Peak RSS (MiB) | GC cycles | Stream (kB/s) |
| --- | ---: | ---: | ---: | ---: |
| Ordinary LondonFull | 13.05 / 13.20 | 315.3 / 315.2 | 13 / 13 | 126.3 / 126.2 |
| Dedicated fixture | 14.29 / 14.20 | 313.2 / 315.2 | 13 / 13 | 135.7 / 134.0 |
| Earlier shared layout | 13.50 / 13.85 | 317.4 / 317.4 | 14 / 14 | 126.5 / 126.4 |
| Combined Bank layout | 13.30 / 13.43 | 299.2 / 299.3 | 14 / 14 | 124.8 / 124.8 |
| Combined layout without Express pods | 13.08 / 13.16 | 299.3 / 300.2 | 13 / 13 | 125.3 / 125.5 |

The maintainer accepted these server measurements for the local `shared-compact` default on November 27, 2026.
The desktop Chrome review is pending.

### Timing of the adopted Wharf layout

At `1307ab1f`, Wharf passed the three-seed incident timing comparison and the cold and warm latency checks.
It missed the HX12 median limit with four simultaneous emergencies in both the first batch and an isolated repeat.
These measurements cover the 60 m Waterloo extension.
The [original Wharf qualification](../contracts/express-wharf-qualification-proposal.md) records the earlier geometry separately.

The timing test ran Wharf, dedicated, then shared in one process with two Go processors, a 6 GiB memory cap, and zero swap.
Each seed ran for 0.1 simulated hours plus the clear window, with one incident run and its own reference.
The median limit is 10% above the reference median, and the maximum is twice the reference maximum.

| Layout | Seed | Median, incident / reference (µs) | Maximum, incident / reference (ms) |
| --- | ---: | ---: | ---: |
| Wharf | 1 | 81.77 / 82.59 | 10.65 / 8.52 |
| Wharf | 2 | 86.58 / 84.04 | 9.33 / 7.86 |
| Wharf | 3 | 93.71 / 89.82 | 15.12 / 14.88 |
| Dedicated | 1 | 101.63 / 99.52 | 19.69 / 17.40 |
| Dedicated | 2 | 157.42 / 97.79 | 218.26 / 41.17 |
| Dedicated | 3 | 168.24 / 158.96 | 39.79 / 27.94 |
| Shared | 1 | 133.74 / 131.38 | 46.50 / 273.90 |
| Shared | 2 | 135.79 / 133.77 | 29.30 / 48.77 |
| Shared | 3 | 143.21 / 138.48 | 38.43 / 357.63 |

Dedicated seed 2 exceeded both limits.
All three dedicated seeds passed when repeated in a fresh process.
Seed 2 then measured 99.82 / 92.13 µs at the median and 12.12 / 8.72 ms at the maximum.

All 12 cold and warm latency cases passed the 50 ms limit.
The last column shows the slowest step across the four runs at the maximum emergency count.

| Layout | Slowest sampled tick, cold / warm (ms) | Slowest emergency choice, cold / warm (ms) | Slowest tick at maximum emergencies (ms) |
| --- | ---: | ---: | ---: |
| Wharf | 0.93 / 3.53 | 2.24 / 2.31 | 2.04 |
| Dedicated | 1.01 / 4.61 | 2.37 / 3.19 | 2.07 |
| Shared | 0.93 / 1.82 | 2.33 / 2.27 | 2.00 |

The worst-case test placed four emergencies on Wharf and three on each control.
Each run compares its median tick time with the median from the same state without the emergency records.
The gate uses the median of those four differences.
Wharf added 6.111 µs against a 3.897 µs allowance in the first batch.
The isolated repeat added 5.585 µs against 3.865 µs, or 14.45% of the 38.653 µs reference median.
The repeat missed by 1.720 µs.
Every worst-case maximum passed its own limit, including the 2.055 ms peak on the repeat.

#### Emergency queue cost on ticks with no reservation request

At `f9e690e8`, four 300-tick samples measured where the four-emergency case spent its time.
The emergency queue priority calculation took a median of 4.068 µs per tick, compared with 0.030 µs in the reference.
On 1,028 of the 1,200 emergency ticks, no pod requested a reservation.
One pod requested a reservation on 168 ticks and two pods on four ticks.

Two temporary builds ran the original four-pair test without the timing probes.

| Change | Median overhead (µs) | Allowed (µs) | Result |
| --- | ---: | ---: | --- |
| Cache the end of the queue span for each route and read the current owners each tick | 4.217 | 3.804 | Fail |
| Skip priority calculation after berth selection if no pod requests a reservation | 1.708 | 3.797 | Pass |

The second build also passed all four maximum-tick checks.
In a separate replay, its serialized simulation state matched the original after every measured tick in both arms, 600 comparisons in total.
The maintainer approved the empty-tick exception in section 9.3.1 of the [emergency contract](../contracts/incident-emergency-contract-proposal.md#931-queue-promotion).
With the exception in the simulator, Wharf added 1.188 µs against a 3.866 µs allowance in a fresh four-pair run.
All four maximum-tick checks passed, with a slowest emergency tick of 1.939 ms.

### Server cost of the adopted Wharf layout

All five layouts sustained the requested speed of 60 simulated seconds per wall second in both passes.
The maintainer accepted the HX7 server measurements for the adopted Wharf layout on November 27, 2026.
Wharf remains opt-in, with the desktop review pending.

At `293d8092`, each case started a fresh server with background demand of 10 orders per simulated minute and seed 20260929.
One Go client streamed the simulation over loopback.
Each measurement covered 60 wall seconds and started two seconds after the speed change.
The second pass ran the five cases in reverse order.
Peak RSS includes project load.
Wharf matched the release network, and removing its 32 Express pods was the only project change for the same-layout control.

| Project | Achieved speed | Server CPU (s) | Peak RSS (MiB) | GC cycles | Stream (kB/s) |
| --- | ---: | ---: | ---: | ---: | ---: |
| Ordinary LondonFull | 60.00 / 59.99 | 13.63 / 13.77 | 311.2 / 314.6 | 13 / 13 | 126.2 / 126.3 |
| Dedicated | 60.00 / 60.00 | 15.13 / 14.70 | 311.4 / 313.6 | 13 / 13 | 135.4 / 134.0 |
| Shared | 60.00 / 60.00 | 13.91 / 14.07 | 314.3 / 316.5 | 13 / 14 | 126.5 / 126.4 |
| Wharf | 60.00 / 59.98 | 14.57 / 14.47 | 315.8 / 316.9 | 14 / 14 | 128.0 / 128.1 |
| Wharf without Express pods | 60.00 / 60.00 | 13.58 / 13.65 | 315.9 / 316.1 | 12 / 13 | 127.4 / 127.5 |

Across the two samples, Wharf averaged 14.52 CPU seconds per measured minute, 3.8% above shared and 6.6% above Wharf without Express pods.
Compared with shared, Wharf averaged 0.95 MiB more peak RSS and 1.3% more stream bandwidth.
The Go client supplied no browser frame or responsiveness measurements.

### Reproduce the native qualification layouts

Use a temporary checkout of `7780936e` to reproduce the original comparison.
The native generator patch (`tools/londonfull/station_qualification_study.patch`, kept in git history at `e6ea20e6`) recreates both measured candidates.
The fixtures include effective fault settings.

```sh
git apply tools/londonfull/station_qualification_study.patch
go test ./internal/scenarios -count=1 -run '^(TestSharedCompactExpressFixture|TestWharfExpressFixture)$' \
    -args -update-shared-express
sha256sum internal/sim/testdata/shared_compact_express_project.json.gz internal/sim/testdata/wharf_express_project.json.gz
```

The SHA-256 digests in that order are `d1e028bd6bbb0b9271f4f47f0a79c657f0e0d185470824a54b8a1c2a7c030913` and `68a6a511c569b7918e43008eff396307f3251a52a27359f7432f598ba0c3d601`.
Run the [local qualification commands](shared-compact-qualification.md#running-the-checks) in that checkout for the combined candidate.
Use `test:express-wharf` and `london-full:wharf` for the Waterloo extension.

## Reproduce a screen

The [per-schedule measurements](../measurements/station-admission.csv) include the passenger counts, wait and journey times, and stopped feeder-head samples on each road.

Use the local default at `7780936e` as the control for these historical screens.
The footprint patch can also generate historical layouts and changes the generator for that purpose.

```sh
go run ./cmd/scenario -preset london-full -output "$dir/default.json"
go run ./cmd/scenario -preset london-full -express wharf -output "$dir/wharf.json"
python3 tools/londonfull/station_footprint.py "$dir/default.json" "$dir/default.json" \
    entry-buffer "$dir/buffer.json" --stations 940GZZLUWLO --buffer-meters 40
```

To generate the combined station layout for the schedule screen, apply both changes in sequence.

```sh
python3 tools/londonfull/station_footprint.py "$dir/default.json" "$dir/default.json" \
    shorter-access "$dir/shorter.json" --stations 940GZZLUQBY,940GZZLUBLM,940GZZLUCFM
python3 tools/londonfull/station_footprint.py "$dir/shorter.json" "$dir/shorter.json" \
    entry-buffer "$dir/combined.json" --stations 940GZZLUBNK --buffer-meters 40
```

In a temporary checkout, apply the three patches in order.
Each simulation uses one worker.

```sh
git apply tools/londonfull/station_footprint_study.patch
git apply tools/londonfull/station_operations_study.patch
git apply tools/londonfull/station_admission_study.patch
FOOTPRINT_FILES="$dir/buffer.json" go test ./internal/scenarios -run '^TestFootprintFiles$' -count=1 -v
STUDY_FOCUS=940GZZLUWLO STUDY_ENTRY_PROJECT="$dir/buffer.json" \
    go test ./internal/sim -run '^TestStationEntrySpan$' -count=1 -v
STUDY_FOCUS=940GZZLUWLO STUDY_ADMISSION=control go run ./cmd/compare \
    -project "$dir/buffer.json" -focus 940GZZLUWLO -patterns destination,hub-burst \
    -burst-size 3 -request-every 8s -arrivals-for 15m -duration 90m -stop-when-drained \
    -platoon-policies virtual -seeds 1,2,3 -workers 1 -format csv
```

To reproduce the first same-footprint candidate, use `offset-entry` in the geometry command with `--entry-offset 47 21` in place of `--buffer-meters 40`.
Use `STUDY_ADMISSION=pair`, `rolling`, `early-link`, `arrival-limits`, `arrival-local`, or `arrival-empties` to select an experimental rule.
The default samples separation, the simulation contract, and order accounting every five simulated seconds.
Use `STUDY_EVERY_TICK=1` to check each tick, including the independent body oracle.
With the arrival-path speed rules, this also checks a physical restore of the first linked follower on a focus approach.
For alternating incoming and outgoing parties, set `STUDY_MIXED=1`, use `-pattern hub-burst`, and set `-request-every 4s`.
At Stratford, use `STUDY_FOCUS=940GZZLUSTD` and compare `control` with `arrival-empties` on the exported default.
The compare command writes passenger outcomes to standard output and station counters to standard error.
Match them by schedule ID, load pattern, and seed.
A head-blocker count includes only the first refused resource for the stopped lead pod on each road at each one-second sample.

To replay the two late Bank emergencies on the original geometry, run the incident branch in the instrumented checkout.

```sh
PODSIM_SOAK=1 PODSIM_SOAK_PRESETS=london-full:shared-compact \
    STUDY_EMERGENCY_RECORDS=i9.32,i9.37 \
    go test ./internal/session -count=1 -v -parallel=1 -timeout=40m \
    -run '^TestIncidentSoak$/^london-full:shared-compact$/^seed-1$/^reference$/^incidents$/^branch-3$'
```

To compare the two Bank layouts, generate each from the exported default with `--stations 940GZZLUBNK`.
Use `entry-buffer --buffer-meters 40` or `extra-row`, putting the output path after the layout name as in the Waterloo example.
Set `STUDY_LOCAL_PROJECT` to the resulting project file in the branch command.
The driver runs the reference and incident traffic on that geometry.
To reproduce the circular wait, run the comparison on the three-berth project.

```sh
STUDY_BLOCKER_TRACE=1 STUDY_MIXED=1 STUDY_FOCUS=940GZZLUBNK \
    go run ./cmd/compare -project "$dir/bank-third.json" -focus 940GZZLUBNK \
    -pattern hub-burst -burst-size 3 -request-every 4s -arrivals-for 15m -duration 3h \
    -stop-when-drained -platoon-policies virtual -workers 1 -seeds 1 -format csv
```

Each trace line gives the refused resource and its owner.
A repeated owner closes the cycle.

For the Wharf comparison, use a Wharf project with the Waterloo entry extension and select the six-hour seed.

```sh
PODSIM_SOAK=1 PODSIM_SOAK_PRESETS=london-full:wharf PODSIM_SOAK_SHAPE=seeds \
    PODSIM_SOAK_FIRST_SEED=2 PODSIM_SOAK_SEEDS=1 PODSIM_SOAK_HOURS=6 \
    PODSIM_SOAK_ARMS=reference,incidents STUDY_WHARF_PROJECT="$dir/wharf-buffer.json" \
    go test ./internal/session -count=1 -v -parallel=1 -timeout=90m \
    -run '^TestIncidentSoak$/^london-full:wharf$/^seed-2$/^reference$'
```
