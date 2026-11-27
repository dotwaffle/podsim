# Qualification of the local LondonFull default

The local default now uses the 40 m longer Bank approach and 10 m shorter approaches at Queensbury, Balham, and Chalk Farm.
Its [release, branch, and timing results](station-admission.md#tick-timing-and-qualification-status) passed on the exported layout.
The local `shared-compact` default has Waterloo to Bank Express service in both directions.
It has 327 Compact and 16 Express pods, 4,498 nodes, 7,797 lanes, 313 stations and depots, and 786 berths.
The separately selectable `shared` variant holds the earlier qualified geometry.
The maintainer kept the desktop Chrome review pending for `shared-compact` on November 27, 2026.
The [shared-track contract](../contracts/express-shared-track-qualification-proposal.md) defines rows SX1 through SX13.

## Earlier geometry

The measurements below describe the first paired layout, before the Bank extension.
Its incident branch soak failed the emergency progress and queue gates.
The fixture contains the network, placements, directed services, platoon limit, and effective fault settings.
Its gzip SHA-256 is `6eee323db83fae3155fe0e62e01570d4336a6d574aef253fcbf5d86cd47e4005`.
The fixture test compares the decoded contents with the generator.

## Automated evidence for the first paired layout

The fixture matched the generator.
Both layouts support all 20 routes between the five Waterloo and two Bank berths and all 224 routes between the hubs and the 16 Express parking berths.
On the first paired layout, the motion test compared 2,469,600 indexed and reference envelopes in 7,200 ticks.
Express and Compact pods shared link 100 for 4,067 ticks.
The test restored physical checkpoints during mixed traffic, a fault, an emergency, and a platoon link.
The shape sweeps covered 47 shape pairs and 97 merge or split pairs with an Express lane.
The dwell, occupied pickup, and Compact body-support tests passed.

The session passed the physical checkpoints, incident fixtures, byte bounds, and recovery chain.
The largest observed saved state was 5,490,528 bytes, or 1,709,377 bytes compressed.
The largest full stream was 281,698 bytes, the largest delta was 94,082 bytes, and the largest HTTP state was 2,327,055 bytes.
The Go remote client passed the load and epoch-recovery checks, including a topology replacement from 7,797 to 9,399 lanes.

The one-hour CI soak and 30-minute clear passed with 162,848 separation and independent body checks.
It completed 991 trips and interrupted three.
Neither emergency was late.
The longest time free of faults was 392.4 s against a limit of 600 s.
Both cold and warm emergency-choice and sampled-tick latency checks passed.
Across the three timed incident runs, the median step was 75.5 to 81.9 microseconds, against 72.5 to 77.6 in the references.
All three passed the performance gate.
The worst-case emergency test also passed with three active emergencies.

### Incident branch failure

Eight of the nine checked branches passed.
In the `incidents` arm of seed 1, branch 3, two emergencies exceeded the 600 s progress limit.
The longest reached 767.7 s free of faults.
The queue still held 90 orders after the clear, above the reference peak of 86.
The branch completed 1,328 trips, interrupted 24, and reported zero demoted pods after its save and six rewinds.
The maximum queue was 178.
The two emergency records were `i9.32` on `london-pod-173` and `i9.37` on `london-pod-060`.

A replay traced both emergency pods to Bank and Monument.
Record `i9.32` spent 557 s stopped on link 100 while free of faults.
Record `i9.37` spent 686 s stopped on link 096 under the same condition.
The blocking chains ended at Bank berth one for 244 s and 307 s respectively, and also on its approach and exit lanes.
These samples locate the queue upstream of Bank on two separate feeders.
A [40 m longer approach at Bank](station-admission.md#bank-and-monument-under-incidents) passed the same branch and all three two-way traffic trials on an experimental project.

### Six-hour release soak

Both release seeds passed the six-hour service period and 30-minute clear.
The test ran two cases concurrently and finished in 57 minutes, inside the two-hour wall limit.
Across the four incident cases, the driver ran both the separation check and the independent body check on 2,828,469 ticks.
All 334 observed emergency records stayed within the 600 s limit.

| Seed | Case | Completed | Interrupted | Peak queue | Time to settle | Longest unblocked |
| ---: | --- | ---: | ---: | ---: | ---: | ---: |
| 1 | Emergencies | 4,689 | 91 | 200 | 1 s | 554.7 s |
| 1 | Incidents | 3,924 | 108 | 200 | 127 s | 372.6 s |
| 2 | Emergencies | 5,055 | 77 | 162 | 1 s | 503.7 s |
| 2 | Incidents | 4,953 | 116 | 200 | 44 s | 344.0 s |

The routine branch test restores a warm state and rewinds six times.
The combined layout subsequently passed that branch and the other eight checked branches.

### CPU cost of the release checks

A CPU profile covered 9,000 incident ticks on seed 2, from simulated minute 40 to minute 45.
The queue grew from 67 to 72 orders.
The sample covered 20.16 wall seconds and 22.75 CPU seconds across all threads.
The per-tick checks used 56.8% of sampled CPU.
Building and validating the saved-state snapshot accounted for 24.8% of total CPU, included in the checks.
Advancing the session used 24.4% of total CPU, and background garbage collection used 15.4%.
These percentages describe one five-minute interval of the incident arm.

## Server cost

A Go client read one stream while the server ran a project with ten on-demand orders per minute at speed 60.
Each sample covered 60 wall seconds, starting two seconds after the client set the speed.
Each project ran twice, in reverse order on the second pass, at low priority with three CPUs available and `GOMAXPROCS=4`.
Each pair of numbers shows the first and second samples.

| Project | Achieved speed | Server CPU (s) | GC cycles | Peak RSS (MiB) | Stream (kB/s) |
| --- | ---: | ---: | ---: | ---: | ---: |
| Ordinary LondonFull (`none`) | 60.00 / 60.02 | 14.31 / 14.04 | 14 / 12 | 317.5 / 317.1 | 126.2 / 126.2 |
| Dedicated fixture | 60.03 / 60.03 | 15.15 / 17.96 | 13 / 14 | 320.0 / 317.8 | 135.4 / 135.5 |
| First paired layout (`shared-compact`) | 60.03 / 60.07 | 13.94 / 15.12 | 14 / 14 | 303.1 / 301.4 | 124.7 / 124.7 |
| Local geometry without the 16 Express pods | 60.03 / 60.03 | 14.13 / 13.96 | 13 / 13 | 301.3 / 303.3 | 125.7 / 125.4 |

All four projects sustained the requested speed.
Peak RSS includes project load.
The client measured bytes from the server through a TCP proxy.
These samples contain no browser frame counts or tab memory measurements.

## Running the checks

```sh
mise run test:express-shared-compact
PODSIM_QUALIFY=1 go test ./internal/session -count=1 -v \
    -run '^TestIncidentSoakCI$/^london-full:shared-compact$'
PODSIM_SOAK_PRESETS=london-full:shared-compact mise run soak
PODSIM_SOAK_PRESETS=london-full:shared-compact mise run soak:full
```

The one-hour CI case and the two six-hour release seeds check separation and the independent body oracle on every incident tick.
The driver also injects hub parties, faults, and emergencies, clears incidents, and compares the queue with a reference run.
The release task enforces a two-hour wall limit and records which seeds finished.
The browser review covers Waterloo to Bank parties of 12, 13, and 20, reloading mid-trip, refusing a 20-person trip without Express service, and tab responsiveness.
