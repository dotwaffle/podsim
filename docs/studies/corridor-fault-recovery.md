# Express service after a Waterloo-to-Bank pod fault

A ten-minute fault on the shared Waterloo-to-Bank lane cost 32 Express trips on seed 3 and 25 on seed 4 by the one-hour cutoff.
In both cases the repaired pod was the first Express pod to reach Bank's corridor entrance road after clearance.
It was also the first Express pod to enter the return lane toward Waterloo.
A fault in a Waterloo berth had a different effect on each schedule.

## Passenger service at one hour

All cases accepted all 600 ordinary offers and all Express offers (245 on seed 3 and 240 on seed 4).

| Seed | Fault location | Express trips completed | Express mean wait (s) | Ordinary trips completed | Ordinary mean wait (s) |
| ---: | --- | ---: | ---: | ---: | ---: |
| 3 | No fault | 212 | 246.3 | 452 | 131.2 |
| 3 | Waterloo berth 04 | 180 | 623.2 | 452 | 132.0 |
| 3 | Shared lane | 180 | 617.8 | 452 | 131.9 |
| 4 | No fault | 196 | 292.5 | 464 | 117.7 |
| 4 | Waterloo berth 05 | 203 | 276.1 | 464 | 119.0 |
| 4 | Shared lane | 171 | 609.2 | 464 | 119.9 |

The same pod, `express-02`, qualified on both schedules.
On seed 3 it was boarding party 89 at second 603 and had traveled 60.3 m on the lane at second 639.
On seed 4 it was boarding party 93 at second 640 and had traveled 56.1 m at second 679.
The berth fault interrupted one party on seed 3 and two on seed 4, as did the lane fault on each seed.
Seven more Express parties finished in the berth case than in the seed 4 control, despite those two interruptions.

## Traffic after the lane cleared

The times below start at clearance or the corresponding second of the control.
Entries count all pod classes during the first five minutes.

| Seed | Case | First Express onto Bank's entrance road | First Express onto the return lane | Return lane entries |
| ---: | --- | ---: | ---: | ---: |
| 3 | No fault | 24 s | 19 s | 8 |
| 3 | Shared lane fault | 132 s | 186 s | 3 |
| 4 | No fault | 37 s | 47 s | 10 |
| 4 | Shared lane fault | 132 s | 207 s | 5 |

In both controls a different Express pod left Bank before the repaired pod would have reached it in the fault case.
On seed 4, an ordinary pod entered the return lane after 159 s, before the first returning Express pod.
During minutes five through fifteen after clearance, return entries recovered to 15 on each fault schedule, against 17 in each control.

The first Waterloo-bound head after lane clearance waited for an occupied berth on both schedules.
On seed 3, `express-12` reported the same blocking pod, `express-08`, for 78 consecutive seconds.
On seed 4, `express-07` reported `express-06` for five seconds before that reading changed.
In the first five minutes on seed 4, the head reported an occupied berth for 37 seconds.
Another Waterloo berth had neither an occupant nor a reservation in 35 of those seconds.
These readings do not establish that the head could reach the other berth or that another arrival had no plan for it.
The [earlier berth exchange study](../design/berth-displacement.md#the-probe) checked both conditions on Wharf.

Keep the current junction, headway, and berth rules.
The repeated delay was the time before Bank received an Express pod and sent one back.
The initial berth hold ended before the next Express departure in both cases.
The traces do not identify a reservation change that would restore the lost trips.
This test isolates one fault on the current layout.
The mixed-incident release runs include other faults and emergencies.

## Holding one Express pod at Bank

On the same two schedules, the reserve cases held the first available empty Express pod in a Bank passenger berth during the lane fault.
The pod occupied one of Bank's two passenger berths for 536 s on seed 3 and 597 s on seed 4.
At clearance, one case returned it to ordinary dispatch (`reserve`).
The other offered it to the oldest eligible Bank party without an assigned pod (`local`).
There were 14 unassigned Bank parties at clearance on seed 3 and 11 on seed 4.
Both cases used the existing fleet, boarding times, and track rules.

| Seed | Dispatch at clearance | First loaded return after clearance | Passengers on that pod | Loaded returns in first 5 min |
| ---: | --- | ---: | ---: | ---: |
| 3 | No reserve | 248 s | 19 | 1 |
| 3 | Release to ordinary dispatch | 249 s | 20 | 1 |
| 3 | Assign a Bank party first | 50 s | 20 | 2 |
| 4 | No reserve | 207 s | 18 | 1 |
| 4 | Release to ordinary dispatch | 50 s | 20 | 3 |
| 4 | Assign a Bank party first | 50 s | 20 | 3 |

On seed 3, ordinary dispatch sent the reserve back empty after 28 s.
Assigning a Bank party at clearance put 20 passengers on the return lane 198 s earlier than the first loaded return without a reserve.
On seed 4, both release rules put 20 passengers on the lane 157 s earlier.

The one-hour results below count passengers who reached their destination.
Mean waits weight each party by its size and include elapsed time for passengers still waiting.

| Seed | Dispatch at clearance | Waterloo to Bank completed | Mean wait (s) | Bank to Waterloo completed | Mean wait (s) | Ordinary completed |
| ---: | --- | ---: | ---: | ---: | ---: | ---: |
| 3 | No reserve | 1,162 | 761.3 | 490 | 514.6 | 452 |
| 3 | Release to ordinary dispatch | 1,178 | 773.5 | 480 | 509.7 | 450 |
| 3 | Assign a Bank party first | 1,254 | 738.5 | 480 | 498.0 | 450 |
| 4 | No reserve | 1,272 | 764.1 | 463 | 510.8 | 464 |
| 4 | Release to ordinary dispatch | 1,141 | 826.2 | 460 | 599.7 | 463 |
| 4 | Assign a Bank party first | 1,141 | 826.2 | 460 | 599.7 | 463 |

Keep the current dispatch rule for this fault.
Assigning the reserve to a Bank party reduced the initial service gap on both schedules, but its effect over the hour depended on the schedule.
On seed 3, 82 more Express passengers finished overall.
On seed 4, 134 fewer finished, including 131 traveling from Waterloo, and mean passenger wait rose in both directions.
The comparison covers one fault location and a reserve held in a passenger berth.

All six runs passed the state, order balance, and lateral body checks on every tick.
The two no-reserve runs reproduced the previous lane-fault boarding and completion records.
The [service measurements](../measurements/bank-reserve-service.csv) include directional party counts and waits at clearance, five and fifteen minutes later, and at the hour.
The [crossing measurements](../measurements/bank-reserve-crossings.csv) record empty and loaded Express traffic in both directions.

## Workload and measurements

Each case runs the current `london-full:shared-compact` layout for one simulated hour.
No other faults or emergencies start.
The driver prepares the entire offer schedule before moving the first pod.
It offers ten ordinary trips per minute from the AM peak profile and uses the release driver's Waterloo-to-Bank Express party sizes, directions, and intervals.
Offers continue through the fault and recovery.

From minute ten, the control watches occupied Express pods boarding at Waterloo.
It selects the first such pod observed at least 50 m along the outbound shared lane with the same party aboard.
The berth case faults that pod at its last observed boarding second in Waterloo.
The lane case faults it at the first qualifying lane reading on the same trip.
Each fault lasts 600 s and retains the preset's evacuation behavior.
Both cases match the control's passenger counts and observed heads through fault onset.
Each recovery comparison uses the same clock interval from the control.

Once a second, the probe reads each direction's two shared lane segments and the receiving station's entrance road.
An entry is a pod newly observed on the first segment.
The head is the pod farthest along those three lanes toward the receiving station.
For a stopped head, the probe records the reported wait and follows the blocking pod IDs to their last reported owner.
An empty berth can still have a planned arrival or a blocked approach.

Trip counts use parties as the unit.
The reported mean includes elapsed wait for pending parties.
The service CSV also gives the mean for parties that boarded.
The cutoff is the end of the hour with demand still active.
All six cases passed the full state, order balance, and lateral body checks on each of their 108,000 ticks.
The [service measurements](../measurements/corridor-fault-service.csv) give offers, admissions, boardings, completions, waits, and pending orders by minute and service.
The [recovery measurements](../measurements/corridor-fault-recovery.csv) include both directions, entry counts, and observed head waits.
In that file, `out` means Waterloo to Bank and `in` means Bank to Waterloo.

## Reproduce

Apply the [measurement patch](../../tools/londonfull/corridor_fault_study.patch) in a scratch checkout at `ff43130a`.
Export `CORRIDOR_DIR` with the absolute path of an existing output directory.
Run the three cases in order for each seed.

```sh
for seed in 3 4; do
    for arm in control berth lane; do
        CORRIDOR_SEED="$seed" CORRIDOR_ARM="$arm" go test ./internal/session \
            -run '^TestCorridorFault$' -count=1 -v || exit 1
    done
done
```

The control writes the target pod, order, berth, and trigger times for the other two cases.
Each case logs the SHA-256 of its offer schedule and writes a tab-separated event trace.

To reproduce the Bank reserve comparison, start a scratch checkout at `a07be31d` and apply the same measurement patch.
Then apply the [Bank reserve patch](../../tools/londonfull/bank_reserve_study.patch) from this revision with `git apply --unidiff-zero`.
Use the same command and output directory setup above with the arms `control lane reserve local`, in that order.
The trace adds the origin, destination, and size of each offer and the number of passengers on each Express pod observed on the first corridor segment.
