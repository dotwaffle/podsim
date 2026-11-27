# Generated Express orders in London

LondonFull includes shared-track Express.
Keep automatic assignment of generated orders to Express opt-in.
Across three seeds, 37 of 3,600 ordinary AM peak offers matched the Waterloo and Bank services.
With the shared-track network and fleet held fixed, sending those parties by Express gave the same mean hub wait to one decimal place in seed 1 and longer waits in seeds 2 and 3.

## Waterloo and Bank

Each arm ran the session's AM peak profile at 10 one-passenger orders per minute for two simulated hours, with up to two more hours to clear.
The four arms used seeds 1, 2, and 3 and the same directed offers at the same ticks.
The driver added no hub parties.
It checked separation and the state contract each simulated minute.
All 12 runs finished all 1,200 offered trips, with no refusals or interruptions.

| Arm | Network and fleet | Generated trips |
| --- | --- | --- |
| Plain | LondonFull | Private, on demand |
| Shared | Shared track, 16 Express pods | Private, on demand |
| Consent | Same as Shared | Shared consent, on demand |
| Express | Same as Shared | Shared consent, first matching Express service, otherwise on demand |

The hub rows count trips between Waterloo and Bank in either direction.
The other rows count all remaining trips.
Each cell shows seconds to board in seed order.

| Arm | Mean hub wait | 95th percentile hub wait | Mean other wait | 95th percentile other wait |
| --- | --- | --- | --- | --- |
| Plain | 76.7, 98.1, 54.1 | 152.1, 182.3, 101.6 | 215.9, 203.2, 200.8 | 879.2, 762.2, 805.1 |
| Shared | 38.0, 31.4, 6.9 | 92.7, 84.7, 61.0 | 211.6, 202.7, 199.2 | 874.5, 784.6, 809.4 |
| Consent | 38.0, 31.4, 6.9 | 92.7, 84.7, 61.0 | 211.6, 202.7, 199.2 | 874.5, 784.6, 809.4 |
| Express | 38.0, 40.3, 30.3 | 72.8, 84.7, 74.0 | 212.1, 202.7, 197.2 | 877.3, 784.6, 806.4 |

The change from Plain to Shared already reduced mean hub waits in every seed.
Choosing Express then added 0.0, 8.9, and 23.4 seconds to the mean hub wait compared with Consent.
The hub samples contained only 13, 15, and 9 parties.
Compared with Plain, 94, 81, and 90 trips exceeded the [individual pickup limit](../design/experimental-adoption.md#numerical-limits).
Compared with Consent, 28, 3, and 81 trips exceeded it.
All comparisons matched every offer.
This screen covers one demand band and no train-arrival bursts.

## Paddington and Liverpool Street

The second screen added a shared-track route through Baker Street and King's Cross to the existing hubs network.
The combined layout passed the junction, berth geometry, parking, and project checks with 327 Compact and 48 Express pods.
The existing hubs arm used its four service pairs and 32 Express pods.
The layout control used the expanded network and fleet with the four existing pairs.
The candidate also accepted generated Express orders between Paddington and Liverpool Street in both directions.

All nine runs completed all 1,200 offers without interruptions.
Only 3, 6, and 5 offers matched the new pair in seeds 1, 2, and 3.
The table gives the mean wait to board, in seconds, for those offers.

| Arm | Seed 1 | Seed 2 | Seed 3 |
| --- | ---: | ---: | ---: |
| Existing hubs | 69.0 | 12.9 | 86.3 |
| Expanded layout and fleet | 0.0 | 0.3 | 4.5 |
| Expanded layout and fleet with the new service | 185.8 | 28.3 | 4.5 |

Compared with the layout control, 33, 64, and 0 trips across the network exceeded the individual pickup limit.
The new service gave the target trips a longer mean wait in two seeds and the same mean in the third.
Keep this pair as a test fixture.

## Run

```sh
PODSIM_GENERATED_EXPRESS=1 go test ./internal/session -run '^TestGeneratedExpressStudy$' -parallel 3 -timeout 40m -count=1 -v
```

To reproduce the Paddington screen, use the same output directory for all three tests.

```sh
export PODSIM_PADDING_DIR=/tmp/build/podsim/paddington
mkdir -p "$PODSIM_PADDING_DIR"
mise run scenario -- -preset london-full -express hubs -output "$PODSIM_PADDING_DIR/hubs.json"
go test ./internal/sim -run '^TestPaddingtonHubsGeometry$' -count=1
go test ./internal/scenarios -run '^TestPaddingtonHubsProject$' -count=1
go test ./internal/session -run '^TestGeneratedPaddingtonStudy$' -parallel 3 -timeout 40m -count=1 -v
```
