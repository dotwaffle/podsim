# Reference

This document gives the exact project file format, its limits, and the command-line tools.
The [user guide](user-guide.md) covers the browser controls, and the [simulation model](model.md) explains the behavior that these settings select.

## Project file

A project file holds the design and the settings of a scenario, and it does not hold the exact running state.
Save points hold the exact state, but they stay in server memory and end when the server stops, also with `-state`.
The saved session state of `-state` is a separate file (see [session state](operations.md#session-state)).

### Two forms

A project travels in one of two forms.

| Form | Content | Accepted by |
| --- | --- | --- |
| Server file | The `project` object from `/api/project`, as `mise run scenario` writes it. | `-project`, **Import JSON**, the compare command, and `projectcheck`. |
| Browser export | The `project` object as `scenario`, with an optional background image. | **Import JSON** only. `-project` does not accept it. |

When a file leaves out an optional setting, such as the party limit, the shared ride mode, or the platoon limit, **Import JSON** uses the default value.

With `-project`, the server reads an existing file at startup and keeps it up to date.
It writes compact JSON without indentation.
Before the server applies a setting change, it saves the file with an atomic replacement, and if the save fails, it rejects the change.
A rewind that restores the project of a save point also rewrites the file.
Validation limits each project to 32 MiB in this compact form, also after a demand change, so that the server can read the file at the next start.

### Top-level members

| Member | Value | Absent means |
| --- | --- | --- |
| `version` | The project version, now 1. | Required |
| `name` | The scenario name. | Required |
| `network` | `nodes`, `lanes`, and `stations`, with optional `maneuverGroups` and `depots`. | Required |
| `fleet` | One placement for each pod: `id`, `stationID`, `berthID`, and an optional `class`. | Required |
| `demand` | The demand settings: `enabled`, `perMinute`, `pattern`, `seed`, and the optional `destination`, `profile`, `band`, and `dailyStartMinute`. | Required |
| `redistribution` | A Boolean that turns on [guarded positioning](model.md#redistribution). The presets and the example project set it to true. | Off |
| `demandProfiles` | Origin-destination [demand profiles](#demand-profiles). | None |
| `railArrivals`, `railDepartures` | Fixed train plans. See [scheduled rail arrivals](rail-arrivals.md) and [scheduled train connections](rail-connections.md). | None |
| `sharedRidePartyLimit` | The most [parties](model.md#parties) in one pod, from 1 to 8. | 1 |
| `sharedRideMode` | `drop-offs` or `destination`. | `drop-offs` |
| `sharedRideMaxStops` | The stops before the last stop in `drop-offs` mode, from 1 to 7. | 3 |
| `generatedOrderConsent` | `private` or `shared`, the consent of each generated order. | `private` |
| `generatedExpress` | Let generated parties with shared consent request the first Express service with the same origin and destination, in project order. Other trips use on-demand service. | Off |
| `onboardPickups` | A Boolean that lets an occupied pod pick up parties. It needs a party limit above 1 and `drop-offs` mode. | Off |
| `pickupReassignment` | A Boolean for [pickup reassignment](#pickup-reassignment). The presets and the example project set it to true. | Off |
| `platoonLimit` | The most pods in one [virtual platoon](model.md#virtual-platoons), from 2 to 4. A value of 0 turns platoons off. | Off |
| `geo` | The [geographic reference](#geographic-reference). | No reference |
| `map` | The [live backdrop](#live-backdrop). | No backdrop |
| `faults` | [Fault settings](operations.md#faults). Faults are on with or without this member. | The default values |
| `emergencies` | [Emergency settings](operations.md#emergencies). Emergencies are on with or without this member. | The default values |
| `orderContract` | `express-v1`, which selects the [Express](model.md#vehicle-classes) order bounds. | Plain bounds |
| `expressServices` | Directed hub pairs for Express, at most 300. | None |

### Shape clearance

The [shape clearance](design/shape-clearance.md) rule applies to each network and to all vehicle classes.
No network member turns it on or off.
Two lanes that merge or split at a shallow angle form a [lateral merge pair](model.md#junctions) with shorter junction zones.

A bank audit sweeps the union body of each lane over the lane and its join turns, and it certifies two lanes that share no node when the swept bodies never meet.
Pods on such a shape pair keep the side-by-side distance of their classes, and not 12 or 20 meters.
The distance is 3.1 meters for two small pods, 3.55 meters for a small and a large pod, and 4.0 meters for two large pods.
Merge and split pairs admit each class, and they use the union body of the classes that each lane admits.
The audit checks every pair of lanes, small pairs included, and it takes the planes of a large pod by position on the path.
On the London networks, validation with this rule took up to 1.25 times as long as with the earlier rules.
The editor has no lane gap check of its own.
It runs the same lane check as the server after each change.

With a large pod in the fleet, the envelope of a pod comes from a compiled envelope reach, and not from the largest front bound of the network.
Each lane has an anchor front, the larger of 6 meters and its own front bound.
A curved lane with no geometry tail gets a front of at most 16.2 meters.
The anchor front does not take the front of another lane, so one long front widens the reach of its own lane only.
The reach also holds the positions within 1 millimeter of the published lane position, across nodes, along the paths through that lane.
A lane of a maneuver group in the envelope brings each lane at a node of its cluster.
The server compiles the reach once, when it prepares the network.
The separation oracle reads the compiled span at the published lane position of a pod, and keeps the lanes of its route, the origin berth before the origin release, and the berth of a pod at a berth.
The bank audit builds the same index, so each plane that the oracle can test is a plane that the audit tested.
The envelope holds each lane under the body of a pod, under rule A1 of the [shape clearance](design/shape-clearance.md) design: paths in different separation groups can cross on different levels.
The network keeps no levels, and validation does not check the groups against the geometry.

### Removed network members

On 2026-11-20, the format removed the network members `lateralMerges` and `shapeClearance`, because the rule now applies to each network.
Each entry point refuses a project, a command, a saved state, a topology, or an editor draft with either member, because the member is unknown.
There is no migration.
The values `true`, `false`, and `null` give the same error.
With both members, the error names the first member in the document.
The error text depends on the entry point, where `<m>` is the member.
The library wording of the decode error varies, so the table gives the stable part: the prefix, and the clause `unknown object member name "<m>"`.
The editor and the saved-state restore name the member and its place in the network, as in `json: invalid JSON object at /network/<m>: unknown object member name "<m>"`.

| Entry point | Error | Result |
| --- | --- | --- |
| Project file of `serve -project` | `read project <path>: json: unknown field "<m>"` | The server does not load the file. |
| Project file of `projectcheck` | `decode project: json: unknown field "<m>"` | The command exits with status 1. |
| Project file of the compare `-project` flag | `read project <path>: json: unknown field "<m>"` | The command exits with status 1. |
| Project command | `invalid command JSON` | HTTP 400, and the session does not change. |
| Saved state | `decode session state: json: ...unknown object member name "<m>"` | `invalid_state`. The file moves aside, and the server starts a new session. |
| Topology of the stream, the HTTP state, or the Go client | `json: unknown field "<m>"` | The client refuses the topology. |
| Editor call, `validate` | `decode editor project: json: invalid JSON object at /network/<m>: unknown object member name "<m>"` | Refused. |
| Editor engine `sync` and `validate`, and each edit of either entry point, also an edit of `name` | `decode project branch network: json: invalid JSON object at /network/<m>: unknown object member name "<m>"` | Refused. |
| Editor checks | `decode bank geometry: json: ...unknown object member name "<m>"` | A check error. With both members, it can name either one. |

A project file with either member and `"version":2` also gets the unknown-member error.
To use an old file, remove both members from its network.
The project can then fail the audit of the rule (see [refused lane pairs](#refused-lane-pairs)).

### Generated order consent

The member `generatedOrderConsent` says whether generated passengers can share a pod, and it sits beside the shared ride settings.
With `shared`, each order that the demand run offers has shared consent, with all patterns, including `rail-arrivals` and `rail-services`.
Any other value is refused with `generated order consent must be "private" or "shared"`.
A value of `shared` with a party limit of 1 is valid and pools nothing.

The setting changes with the project, so it takes effect when an apply rebuilds the demand run.
The live `demand` command does not carry it, and a demand run that this command rebuilds keeps the consent of the project.
An apply that changes only this member resets the run, as any project apply does, so waiting and riding orders end.

Traffic demo orders stay private.
The compare command ignores this member, and it keeps its own `-sharing-consent` flag, so that a project file cannot change a study without a trace (see [sharing consent](compare-sharing-consent.md)).
A rider of a `rail-services` connection can share a pod, so a detour can make that rider miss the connection, and the connection counts report the miss.

The editor sets this member with the **Generated passengers** select, in the shared ride section.

### Demand profiles

A demand profile lists weighted flows between stations for named time bands.
It has the members `id`, `name`, `bands`, `stations`, and `flows`.
The `stations` member lists each station that a flow names one time.
Each flow is an array: the index in `stations` of the origin, the index of the destination, and then one weight for each band.
For example, with the stations `["harbor","garden"]` and two bands, the flow `[0,1,3,0.25]` goes from `harbor` to `garden`.
An index is an integer from 0, with no fraction and no exponent.

A project is not valid when its station list has a station two times or a station that no flow names.
The server writes the stations in the order of their first use in the flows.

### Geographic reference

The optional `geo` member places world position 0, 0 on the Earth, for the map tools only, because simulation physics does not use it.
It has `latitude` and `longitude` in degrees, `projection` with the value `equirectangular`, and `radius` with the value 6371000.
The latitude must be from -80 to 80 degrees, and the longitude must be from -180 to 180 degrees.

A point at latitude `lat` and longitude `lon` is at x = R cos(lat0) (lon - lon0) and y = -R (lat - lat0), with lat0 and lon0 the reference, the angles in radians, and R the radius.
Thus x increases to the east, and y increases to the south.

### Live backdrop

The optional `map` member selects the live backdrop, for example `{"provider":"osm","opacity":0.45}`, and it needs `geo`.
The `provider` must be `osm`.
The `opacity` must be a finite number from 0 to 1.
An omitted opacity is zero, which requests no tiles.
Leaving out `map` keeps the plain background.

## Validation and limits

The server and the editor both validate a project, and the server checks it again at each apply.
The editor runs the same project validation as the server, so the editor checks include each limit below.

| Item | Limit |
| --- | --- |
| Project JSON, in compact form | 32 MiB |
| Stations | 600 |
| Nodes | 12,000 |
| Lanes | 20,000 |
| Pods | 1,000 (600 with Express) |
| Berths in a station | 200 |
| Lanes at a node, counted at the start node and at the end node of each lane | 64 |
| Lane pairs, totaled over all nodes | 250,000, for example about 62 nodes with 64 lanes each |
| Coordinate of a node position or a lane control point | -100,000 to 100,000 meters |
| Track cells | About 30 meters each, at least 2 in each lane, and at most 64,000 in all, for example about 1,900 km of lanes |
| Lane length | At least 24 meters. See the exceptions below. |
| Maneuver groups | 8, each with at most 64 lanes, 64 reverse lanes, and 8 berths |
| Depot lanes | 8 for each depot |
| Demand profiles | 8, each with at most 24 bands and 400,000 flows |
| ID | At most 64 bytes of A-Z, a-z, 0-9, `.`, `+`, and `-` |
| Name | At most 80 bytes with no control character |

At each node, the simulator compares each ordered pair of two different lanes at the node when it starts, and that is the count of lane pairs.
Two lanes cannot have the same start node, end node, and path.

Some lanes can be shorter than 24 meters.
A lane of a [maneuver group](model.md#compact-bays) has no minimum length, but its length must be more than 0.
A chain lane of a [depot](model.md#parking-depots) needs only its reduced retention.
A [qualifying slow lane](model.md#slow-lanes) needs 2R meters.
A lane that admits a large class needs at least 40 meters.

Validation also checks routes, because each pair of passenger stations must be connected through the berths.
A route between passenger stations goes from each berth of one station to each berth of the other station, and it can use all lanes.
A berth route goes from the station entry to the berth, or from the berth to the station exit.
It can use a chain of lanes, as in the London stations, and it cannot pass through the entry, exit, or berth node of a station.
A route to a depot slot can pass through the other slots of its depot lane.
For each class of the fleet that has a parking goal, each passenger berth that accepts the class also needs a route to a parking goal and a route from one, for a pod of that class.
A parking goal is a berth of a parking station that accepts the class, or the entry of a depot that accepts it.
Without such a route, an idle pod of the class cannot leave the berth for parking when another pod needs the berth.
The error gives the count of the berths with such a gap and names the first.
Validation further checks pod placement and resource IDs.

Some limits apply to the project in transit:

| Item | Limit |
| --- | --- |
| Command body | 16 MiB. The editor sends the project in one command, and it compresses a command of more than 64 KiB with gzip. |
| Command JSON after decompression | 32 MiB plus 64 KiB |
| Topology JSON | 32 MiB plus 4 KiB (`topology exceeds supported limit`) |

The topology limit is a guard that a valid project does not reach.
A topology at the node, lane, and station limits, with the widest IDs and names, has about 9 MB, where the topology JSON writes each `<`, `>`, and `&` of a name as 6 bytes.

The editor has limits of its own for imports and images (see [Import and export](user-guide.md#import-and-export) and [Import an image](user-guide.md#import-an-image)).

### Refused lane pairs

Validation runs the audit of the [shape clearance](#shape-clearance) rule on each pair of lanes of each network.
A project or a draft that was valid before 2026-11-20 can fail this audit, also when it has neither [removed member](#removed-network-members).
For example, the audit refuses two small lanes that are 3.0 meters apart and share no node.
There is no migration and no exemption.

The error names the first refused pair only.
In the editor, a geometry edit that repairs one pair still fails the network check on another refused pair, and the editor refuses the edit.
Thus you cannot repair a network with two independent refused pairs one pair at a time in the editor.
Repair such a project in its JSON file:

1. Run `go run ./cmd/projectcheck -project <file>` to get the first refused pair.
2. In the project JSON, move or remove a lane of that pair.
3. Do steps 1 and 2 again until the project is valid.
4. Open the valid project in the editor.

## Compare command

The compare command runs a seeded demand schedule against several policies and reports the differences.
Each pair of arms uses identical orders, so a difference in the results comes from the policy.
This example runs the London preset at 3 orders per minute with redistribution off and on:

```sh
mise run scenario -- -preset london-central -output /tmp/podsim-london.json
mise run compare -- -project /tmp/podsim-london.json -pattern profile -bands am-peak -focus 940GZZLUEUS -loads 20s -duration 30m -redistribution-policies off,on
```

The report gives:

- Demand throughput, backlog, drain time, fleet use, and pickup wait.
- Journey time from order to alight, and the 95th percentile wait and journey time.
- Completed and remaining journeys, and skipped orders.
- Peak queues and berth use at the focus station.
- Passenger and empty travel, loaded-distance percentage, and positioning moves.

Schedule IDs identify the identical orders in each off and on pair, and each arm starts with the same fleet.
Pending orders contribute their elapsed wait at the end of the measurement window.
The `on` redistribution policy is guarded positioning, as in the server, with two differences.
The command gives the policy no configured rate, so the rate gate reads the mean rate of the accepted orders.
At the first skipped arrival, the command turns the policy off for the rest of the arm.
See [qualification results](studies/qualification.md#guarded-positioning-in-the-london-sweep).

When `-project` is given, the command inherits unset policy flags (`redistribution`, `pickupReassignment`, `generatedOrderConsent`, `sharedRidePartyLimit`, `sharedRideMode`, `sharedRideMaxStops`, `onboardPickups`, and `platoonLimit`) from the input project without adding optional report columns, while still ignoring `generatedExpress`.
Explicit `-redistribution-policies`, `-pickup-reassignment`, `-sharing-consent`, `-sharing-limits`, `-sharing-modes`, `-sharing-max-stops`, `-onboard-pickups`, and `-platoon-policies` flags override the project settings.
Without `-project` or explicit policy flags, each arm runs with one party for each pod, no onboard pickups, no platoons, and redistribution and pickup reassignment on, as the presets do.
It keeps `faults` and `emergencies`.
An arm of a project with a rate has both operations on and runs the samplers, from the seed of the arm, so arms with one seed get one event schedule.
An interrupted order is terminal and it is not served, so it does not count as remaining or as completed.
To measure the delay that incidents cause, run one project with a rate and one with none, on one seed list.

### Demand patterns

`-pattern` selects one pattern, and its default is `hotspot`.

| Pattern | Orders |
| --- | --- |
| `balanced` | Between all passenger stations. |
| `destination` | From the other passenger stations to the focus station. |
| `hotspot` | Favor the focus station as an origin, with the weight 6 against 2 for each other station. Positioning reads the same weights. |
| `bursty-hotspot` | As `hotspot`, in bursts of `-burst-size` orders at the same simulated time. |
| `hub-burst` | From the focus station, in bursts of `-burst-size` orders. |
| `profile` | The origin-destination bands of a project demand profile. |
| `profile-daily` | The project profile with its authored clock and rates. See [daily demand](daily-demand.md). |
| `rail-arrivals` | The fixed arrival plan. See [scheduled rail arrivals](rail-arrivals.md). |
| `rail-services` | The arrival and departure plans. See [scheduled train connections](rail-connections.md). |

The focus station is the `-focus` station, then the `demand.destination` of the project, then a station with the ID `market`, then the last passenger station.

### Flags

| Flag | Effect |
| --- | --- |
| `-project scenario.json` | Test another network. |
| `-pattern`, `-patterns all` | The demand pattern, or a comma list of patterns. `all` runs `balanced`, `destination`, `hotspot`, `bursty-hotspot`, and `hub-burst`, and does not run the profile or rail patterns. |
| `-seed`, `-seeds 1,2,3` | The seed, default 1, or a list of seeds. |
| `-loads 30s,45s,60s` | The intervals between orders to run. |
| `-request-every` | The interval between orders without `-loads`. Default 45s. |
| `-duration` | The length of the measurement window. Default 30m. |
| `-arrivals-for` | Stop new orders before the measurement ends. |
| `-stop-when-drained` | Stop an arm after all accepted orders complete. |
| `-adaptive-limit` | With `-stop-when-drained`, find capacity limits with fewer arms. |
| `-past-limit` | The number of rates that an adaptive group runs after its limit. Default 1. |
| `-bands all` | With `-pattern profile`, the bands to run. |
| `-daily-start-minute 420` | Start a daily comparison at 07:00 simulated time. |
| `-focus` | The station of the focus metrics in the report, and the station that the focused patterns favor. |
| `-burst-size` | Group burst-pattern orders at the same simulated time. Default 3. |
| `-queue-limit` | Change the limit of 200 pending orders. At the limit, the comparison skips new arrivals. |
| `-workers` | Run independent arms concurrently. Reports keep their deterministic order. |
| `-format json` or `-format csv` | Machine-readable results. The default is a table. |
| `-output` | Write the report to a file. |
| `-sharing-limits 1,4` | Compare shared ride party limits. |
| `-sharing-modes drop-offs,destination` | Compare the shared ride modes. Default `drop-offs`. A limit of 1 runs one time and shows the destination mode, because no party joins a pod. |
| `-sharing-max-stops` | The stop limit of the drop-offs mode, from 1 to 7. Default 3. |
| `-sharing-consent shared` | Give every offered party the consent `private` (default) or `shared`. The command ignores `generatedOrderConsent` in the project. See [sharing consent](compare-sharing-consent.md). |
| `-onboard-pickups off,on` | Compare occupied pickup policies. `on` needs a party limit above 1 and the drop-offs mode. |
| `-redistribution-policies off,on` | Select the positioning policies. The default is `on`, which is guarded positioning. |
| `-wait-rules current,strict,none` | Compare the [wait rules](model.md#wait-rules) of a finishing pod. |
| `-platoon-policies off,virtual` | The experimental platoon comparison. `virtual` lets queued pods follow the pod ahead at a short gap. |
| `-pickup-reassignment off,on` | Compare independent pickup reassignment settings. The default is on. A table or CSV column appears only when the flag is given. |
| `-energy-file` | Add energy estimates from an authored energy model file. See [energy model design](design/energy-model-design.md). |
| `-fleet-classes plain,express` | Compare the project with an Express form of it. See [Express against plain](#express-against-plain). |

With `-adaptive-limit`, arms that differ only in offered rate and seed form a group.
Each group runs its rates from the lowest offered rate, with all seeds of a rate together.
After the first rate at which a seed does not drain, the group runs `-past-limit` more rates and skips the rest.
The report omits the skipped arms, and the other rows are identical to the rows of a full run.

Before the command runs an arm, it refuses a matrix whose request schedules need more than 256 MiB, at 96 bytes a request.
The arms that differ only in a policy share a schedule, so the bound counts one schedule for each pattern or profile band, each load, and each seed.
A schedule has one request for each interval in the arrival window, so `-duration 24h -request-every 1s` allows at most 32 seeds.
When the command reads the flags, it counts one band for `profile`, and after it reads the project, it counts each band of `-bands`.
The `profile-daily`, `rail-arrivals`, and `rail-services` patterns have their own 256 MiB bounds.

When `GOGC` is not set, the command sets the Go GC percent to 400.
An earlier LondonCentral measurement used about 14% less CPU and about 120 MB more memory than at the default of 100, and the September 29 review kept 400 after testing both London presets.
CPU and memory costs depend on the workload, and these measurements do not set the server GC policy.
The reports do not change, and you can set `GOGC` to use another value.

### Pickup reassignment

Pickup reassignment is on in the presets and the example project, and off in a project file that omits the member.
The editor has a control for it.
**Pause and apply** activates the draft setting in the server, and the compare command uses only `-pickup-reassignment`.
Without the flag, pickup reassignment is on, and JSON output includes its policy value and statistics.
The flag adds a policy column to table and CSV output.
JSON output records controller work, swaps, transfers, and predicted seconds saved.
These predictions exclude future traffic, so they do not establish a realized service improvement.

### Express against plain

`-fleet-classes` selects the fleets to run, in list order, and each fleet runs on each schedule.
Without the flag, the command runs the fleet in the file.
If that fleet includes Express pods, the command uses their physical profiles and loads the directed Express services from the file.

| Name | Arm |
| --- | --- |
| `plain` | The project as the file gives it. The arm ignores an `orderContract` marker and requires a fleet without Express pods. |
| `express` | The same project with all classes on each lane, station, and berth, an Express pod in each placement, and the marker `express-v1`. |

The command makes the `express` form in memory and checks it with the project validation.
A project that fails this check stops the command with the validation error.
`compact-station` fails on its Compact bays, `london-central` and plain `london-full` (`-express none`) fail on their depots, and default `london-full` (`shared-compact`) is refused on `plain` first because its fleet includes Express pods.

| Refused combination | Reason |
| --- | --- |
| `express` with no `-project` | The built-in network is not a project, so the validation cannot run. |
| `express` with `-energy-file` | An energy file cannot hold an Express profile. |
| `express` with `-platoon-policies virtual` | An Express pod does not link, so the arm would repeat the `off` arm. |
| `plain` with a project that has an Express pod | A plain arm cannot start the pod. |

The Express arm of a pair has `served_percent_of_plain`: 100 times its served orders divided by the served orders of the plain arm.
A pair has the same schedule ID and differs only in the fleet.
The value is absent when the plain arm did not run, as after `-adaptive-limit` skips it, and when the plain arm served no order.
The table shows `-` in these cases.

The percent is not a capacity measure.
Each order has one passenger, so an arm does not use the standee places, and the difference also includes the effect of the large-class tails on each lane.
An arm does not run the separation oracle, and `TestExpressArmSeparation` runs it on `rail-hub`.
The command does not apply `expressServices`.
See [Express against plain](studies/express-standees.md#express-against-plain) for the recorded results.

### Express London screen

`go run ./cmd/compare screen` runs the screen of the [Express London adoption screen proposal](contracts/express-london-adoption-screen-proposal.md).
It has its own flags, and it refuses the other flags of the command.
It runs `LF` (`london-full`), `D0` (`london-full:dedicated` without its Express pods, its Express services, and its order contract), and `D` (`london-full:dedicated`) on the same offered events.
It can also run `S` (`london-full:shared`), `SC` (`london-full:shared-compact`), and `W` (`london-full:wharf`), and `S0`, `SC0`, and `W0`, which are `S`, `SC`, and `W` without their Express pods, Express services, and order contract.
The report compares each other arm with `LF`, `S` with `S0` and with `D`, `SC` with `SC0` and with `S`, and `W` with `W0` and with `S`.
Only the pair of `D` and `LF` decides the result.
Each arm also has measures with no gate: the hub passengers and parties of each direction of each line, the waits, the queue, the empty distance, and the time of Compact pods blocked by Express and by Compact pods.
A pair has the changes of the matched background waits.

| Flag | Default | Meaning |
| --- | --- | --- |
| `-seeds` | `1,2,3` | The seeds, at most 100. |
| `-bands` | `busy,quiet` | The LondonFull bands. `busy` and `quiet` select the bands with the most and the fewest observed journeys a minute. |
| `-configs` | `LF,D0,D` | The configurations, from `LF`, `D0`, `D`, `S0`, `S`, `SC0`, `SC`, `W0`, and `W`. |
| `-arrivals` | `2h` | The simulated time with offered events. |
| `-clear` | `2h` | The longest simulated time after the arrivals. A run stops when every accepted order is terminal. |
| `-background-per-minute` | 0 | The background requests a minute. 0 uses the rate of the LondonFull preset. |
| `-hub-mean` | `15s` | The mean time between two hub events of Waterloo and Bank, from 15 s to 24 h. |
| `-queue-limit` | 200 | The live queue limit. It admits or refuses a whole event. |
| `-workers` | 3 | The arms that run at the same time. |
| `-check-every` | 1 | The simulated seconds between two checks of the safety oracle, the state contract, and the order accounting. |
| `-output` | none | The file of the JSON report. |

Before the command builds the offered events, it refuses a screen whose events, outcomes, and background schedule need more than 1 GiB.
The events of each band and seed and the outcomes of each arm stay in memory until the report.
The bound holds one band and seed of 24 hours at 1,800 background requests a minute in the three configurations.
It does not count the memory of the simulations.

A seed gives the background requests of the band, as the `profile` pattern does, and a separate hub stream.
The hub stream offers a shared party of 1 to 20 passengers between Waterloo and Bank at each `-hub-mean` on average, three in four from Waterloo.
With `W` or `W0` in the configurations, each arm also gets a hub stream between London Bridge and Canary Wharf, with a mean of 28 s and 17 in 20 from London Bridge.
In an arm whose Express services serve the line, a hub party is one Express order.
In another arm, it splits before admission into orders of at most the largest new party of a pod in the fleet, 4 for Compact.
The wait of an event ends when its last order boards, and its journey when its last order finishes.

The command prints a line for each arm and a line for each gate of each pair against `LF`.
Only the pairs of `D` decide the screen.
The last line and the `result` field of the JSON report give the result: `pass`, `fail`, or `unevaluated`.
The screen passes when it has a pair of `D` and each gate of each pair of `D` passes.
The screen fails when a deciding gate fails, and the command then exits with status 3.
A screen without `LF` or without `D` has no pair of `D`, so it is unevaluated, and the command exits with status 4.

### Report columns

Some columns show only when you ask for what they report.

| Column or field | Present when |
| --- | --- |
| `wait_rule` | You give `-wait-rules`. |
| `platoon_policy` | You give `-platoon-policies`. |
| `sharing_mode` | Always in JSON and CSV. The table does not show it. |
| `sharing_consent` | Always in JSON. The table (`SHARING CONSENT`) and CSV add it only when you give `-sharing-consent`. |
| `onboard_pickups` | You give `-onboard-pickups`. The table names it `ONBOARD PICKUPS`. |
| `daily_start_minute` | A `profile-daily` run, in JSON and CSV. The table prints the daily clock on a separate line. |
| `energy`, `energy_*` | You give `-energy-file`. JSON has an `energy` object and CSV has the `energy_*` columns. The table prints one `energy` line for each arm after the table. |
| `pickup_reassignment`, `pickup_reassignment_stats` | Always in JSON. The table and CSV add a policy column only when you give `-pickup-reassignment`. |
| `fleet_class`, `served_percent_of_plain` | You give `-fleet-classes`. The table names them `FLEET` and `SERVED % PLAIN`. |
| `interrupted`, `fault_started`, `fault_skipped`, `emergency_started`, `emergency_skipped` | The project has a fault rate or an emergency rate above 0. |

The JSON report has `schema_version` 16, because each result has a `pickup_reassignment` value.
It is 17 with an `onboard_pickups` column, 18 with energy estimates, and 19 with `fleet_class`.

#### Waits and journeys

These columns give the waits and journeys of the passengers.
The command reads a separate record for each party from the simulation.
Each party that joins a shared ride has its own wait and journey, its boarding time is the time of the join, and its journey ends when the pod completes unloading at its stop.

| Column | Definition |
| --- | --- |
| `wait_average_seconds` | The mean wait from order to boarding. The set has each party that boarded, and each order that is pending at the end of the arm with its elapsed wait. |
| `wait_maximum_seconds` | The longest wait in the wait set. |
| `wait_p95_seconds` | The 95th percentile of the wait set. |
| `journey_average_seconds` | The mean journey time from order to alight. The set has each party that alighted at its destination before the end of the arm. |
| `journey_p95_seconds` | The 95th percentile of the journey set. |
| `journey_maximum_seconds` | The longest journey time in the journey set. |

A party alights when its pod completes unloading at the destination berth, and at that tick, `served` counts the party.
Each percentile is the nearest-rank value: sort the n values, and use the value at position ceil(0.95 n).
A column with no values is 0.
The journey set does not have the parties that are pending or aboard at the end of the arm, so for an arm that does not drain, the journey columns do not include the longest journeys.

#### Distances

These columns give the distances of the parties that alighted.

| Column | Definition |
| --- | --- |
| `occupancy` | The rider distance of the parties that alighted, divided by the sum of the longest rider distance in each sharing group. |
| `rider_distance_meters` | The sum of the distances that the parties that alighted rode, from the berth where they boarded to the berth where they alighted. |
| `direct_distance_meters` | The sum of the free-flow distances of the same parties between the same two berths. |
| `detour_ratio_mean` | The mean, over the same parties, of the ratio of the rider distance to the free-flow distance. |
| `detour_ratio_max` | The largest ratio for one party. |
| `intermediate_stops` | The number of stops where parties alighted and the pod continued with other parties. |

A sharing group is the party that boarded the pod first and the parties that joined it.
The occupancy is the rider distance of the completed parties divided by the sum of the longest completed rider distance in each sharing group.
Without sharing, the occupancy is 1.
It equals the mean number of parties aboard, weighted by distance, when each group boards at one berth.
With occupied pickups at different berths, it is an approximation.
The value is 0 when no party alighted.
It does not include the parts of pod journeys after the last party that alighted before the end of the arm.

The free-flow distance is the length of the shortest route from the berth where the party boarded to the entry of its destination station, and then along the station path to the berth where it alighted.
A detour ratio of 1 means that the pod took this route, and a route around a full station or a stop for another party makes the ratio larger than 1.

#### Stopped pods

These columns give the time that pods spend stopped, in pod-seconds.
A pod is stopped when it has a wait reason and its speed is less than 0.1 m/s, and a pod at a berth that waits for track admission also has a wait reason.
The command examines the pods at each whole simulated second, and each stopped pod adds 1 second.

| Column | Definition |
| --- | --- |
| `stopped_pod_seconds` | The time of all stopped pods, for each wait reason. |
| `junction_wait_seconds` | The time of the stopped pods with the wait reason "Junction traffic". |
| `track_wait_seconds` | The time of the stopped pods with the wait reason "Pod ahead". |

The other stopped pods wait for a berth or for parking, brake or stop for a fault, wait because of an incident, or have no forward route, so `stopped_pod_seconds` is at least the sum of the other two columns.
The `peak_stopped_vehicles` column counts only the pods with a speed of less than 0.01 m/s, so it can count fewer pods.

#### Busiest node

These columns give the busiest node.
A pod passes a node when it enters a lane that starts at the node, so a pod that leaves a berth passes the berth node, and a pod that stops at the end of its route does not pass that node.
The simulation records each pass at the tick at which the pod enters the lane, and the command reads these records.

| Column | Definition |
| --- | --- |
| `peak_node_throughput_per_minute` | The most passes of one node in 60 seconds. For each pass at time t, the window holds the passes of the same node after t - 60 s and at or before t. |
| `peak_node` | The ID of the node with that count. When two nodes have the same count, it is the lower node ID in byte order. It is empty when no pod passes a node. |

#### Platoon time

The `platoon_time_percent` column gives the time that pods travel in a platoon.
The command examines the pods at each whole simulated second.
Each traveling pod adds 1 second to the travel time, and each traveling pod that has a pod ahead or a pod behind in its platoon also adds 1 second to the platoon time.
The value is the platoon time divided by the travel time, as a percentage.
It is 0 when no pod travels, and always 0 without the `virtual` platoon policy.

## Generated scenarios

The scenario command writes a repeatable project file, which you can give to the server or to the compare command:

```sh
mise run scenario -- -preset scale100 -output /tmp/podsim-scale100.json
mise run serve -- -project /tmp/podsim-scale100.json
```

`-preset` selects the preset, and the default is `scale100`.
`-output` names the project file.
Without `-output`, the command writes the project to standard output.

Generated files hold raw server settings.
The editor can export the loaded scenario with optional local background data.
See [qualification results](studies/qualification.md) for safety checks, performance measurements, and redistribution limits.

### Presets

| Preset | Network | Pods |
| --- | --- | --- |
| `small` | A ring with 16 passenger berths and 4 parking berths. | 12 |
| `busy` | A ring with 35 passenger berths and 10 parking berths. | 32 |
| `parking-constrained` | A ring with 20 passenger berths and 1 parking berth. | 20 |
| `rail-hub` | Six passenger stations with six berths each, and 12 parking berths with 12 initial reserve pods. | 30 |
| `rail-hub-incidents` | `rail-hub`, with 10 faults and 10 emergencies an hour. Each fault lasts 120 s, the debris share is 0.25, and debris is 2 m long. Its project name is the name of `rail-hub`. | 30 |
| `scale100` | A connected grid of 19 passenger stations and one parking station, with 138 berths. | 100 |
| `london-central` | The [LondonCentral qualification network](london.md): 96 passenger stations, three depots, and 242 berths. | 114 Compact |
| `london-full` | [LondonFull](london-full.md): 309 Tube and DLR passenger sites, three Compact depots, and Express parking at Waterloo. | 327 Compact, 16 Express |
| `independent-banks` | A planar station with two independent gates and a separate parking station. | 3 |
| `compact-station` | A station with four Compact bays, in a loop with an ordinary station of three berths. | 6 Compact |

The `-express` flag selects the Express variant of `london-full`, and it applies to no other preset.
The documents name a variant as `london-full:<variant>`, which is also its key in the tests.
`PODSIM_SOAK_PRESETS` accepts the keys `london-full:dedicated`, `london-full:shared`, `london-full:shared-compact`, and `london-full:wharf` (see [incident soak](operations.md#incident-soak)).
The scenario command and the editor load shared-track Express when you select LondonFull.
Capacity flags select the plain network when you omit `-express`.
An explicit Express variant other than `none` refuses capacity flags.

| `-express` | Key | Network | Pods |
| --- | --- | --- | --- |
| `none` | `london-full` | LondonFull. | 327 Compact |
| `shared-compact` (local default) | `london-full:shared-compact` | Paired curves at 287 ordinary stations on the Waterloo to Bank shared network, +40 m approach at Bank, and 10 m shorter access roads at Harrow-on-the-Hill, Battersea Power Station, Queensbury, Balham, and Chalk Farm. Server checks passed; [desktop Chrome review is pending](studies/shared-compact-qualification.md). | 327 Compact, 16 Express |
| `shared` | `london-full:shared` | LondonFull Shared Express: LondonFull with Express on the link 100 track between Waterloo and Bank, shared with Compact pods, and Express parking beside Waterloo. | 327 Compact, 16 Express |
| `wharf` | `london-full:wharf` | LondonFull Shared Express Wharf: `shared` with a second Express pair on shared track, London Bridge and Canary Wharf, and a second Express parking beside London Bridge. | 327 Compact, 32 Express |
| `hubs` | `london-full:hubs` | Original Wharf layout with Express pairs on shared track between London Bridge and Waterloo, and between Waterloo and Canary Wharf. | 327 Compact, 32 Express |

Add `-generated-express` to an Express variant to set `generatedOrderConsent` to `shared` and `generatedExpress` to true.
Turn on demand in the running session to generate trips.
The [generated Express study](studies/generated-express.md) compares the option with ordinary LondonFull and the shared-track controls.

The summary line of a `london-full` run gives the variant after the preset, for example `preset=london-full express=shared`.

The `rail-hub` preset supports the recorded finite-arrival station-capacity experiment:

```sh
mise run scenario -- -preset rail-hub -output /tmp/podsim-rail-hub.json
mise run compare -- -project /tmp/podsim-rail-hub.json -pattern hub-burst -duration 30m -arrivals-for 5m -request-every 5s -burst-size 12 -seeds 1,2,3,4,5
```

The `scale100` preset separates incoming and outgoing traffic.
Each station has separate road connections for arrival and departure, 600 meters apart, and parallel arrival and departure lanes serve successive berth rows.
The grid has alternate routes and explicit junctions, and parking extends outside the road grid, which shortens the conflict sections at the parking entrance.
Demand starts off, so configure and start it from the **Demand** panel.

LondonCentral uses TfL station locations and topology, real station names, directed twin lanes, and berths outside the through lanes.
It keeps the central qualification network and sets `platoonLimit` to 4, so the server runs it with virtual platoons.
Its `geo` member is the reference of its projection, latitude 51.5074 and longitude -0.1278.
Its parking stations are [depots](model.md#parking-depots), and seven of its stations have [Compact bays](model.md#compact-bays), which are the Compact stations of LondonFull without Tower Gateway.

LondonFull starts with a configured rate of 10 orders per minute, and demand starts off.
Of its 1,456 station and Parking roads, 676 are curved, with a speed limit from the radius of each curve, and the others keep their chords (see [station roads](london-full.md#station-roads)).
West India Quay is left out for layout clearance, and Canary Wharf DLR and Jubilee stay separate stations.
A short DLR smoke run does not establish sustainable capacity, and the earlier finite-arrival studies used the Tube-only preset.
LondonFull has three Compact queue depots and eight Compact passenger stations.
The local default also has 16 independent Express parking berths beside Waterloo.
See [depots and Compact stations](london-full.md#depots-and-compact-stations) for the depot length limit, capacity rule, and measurements.
On either London preset, `-parking-lanes 0 -compact-stations none` gives ordinary parking stations and ordinary stations.

The internal `london-full:dedicated` fixture is project D of the [Express hub fixture](studies/express-hub-fixture.md), under the `express-v1` order contract.
Waterloo keeps 3 berths in its first bank and Bank keeps 2, and each has a second bank of 2 berths.
The 16 Express pods start at `express-parking`, a parking station east of North London Parking that only Express pods use and that is not a depot.
Each bank of Waterloo and Bank has Express routes to and from `express-parking`.
By default, generated demand does not choose an Express service, so the services carry only the trip orders that choose them.
Dispatch chooses by the estimated pickup time (see [dispatch order](model.md#dispatch-order)), and an Express pod at `express-parking` is about 9 minutes from Waterloo, against at most about 3.5 minutes for a Compact pod.
In a study of three seeds of 12 simulated hours each at the preset demand, with generated demand alone, the Express pods stayed at `express-parking` for the whole run.
Only the comparison and qualification tools use this fixture.
The [qualification proposal](contracts/express-london-qualification-proposal.md) gives its status.

The `london-full:shared-compact` variant is the local default of `cmd/scenario -preset london-full` and the editor's LondonFull preset.
It builds on `london-full:shared` by pairing curved approaches at 287 of the 309 ordinary stations, extending Bank's approach by 40 m, and shortening access roads by 10 m at Harrow-on-the-Hill, Battersea Power Station, Queensbury, Balham, and Chalk Farm.
The network has 4,498 nodes, 7,797 lanes, and 343 pods (327 Compact and 16 Express).
It passed all nine incident branches, both six-hour release seeds, the one-hour CI soak, server cost, and isolated tick timing; only the [desktop Chrome check](studies/shared-compact-qualification.md) is pending.

The `london-full:shared` variant is decision D11 of the [shape clearance](design/shape-clearance.md) design, and its build is in the [shared-track design](design/shared-track-preset.md).
It keeps D and adds a second Express project under the `express-v1` order contract.
Its Express pods run on the lanes of link 100 between Waterloo and Bank, on the four hub roads of that route, and on the access, berth, and junction lanes of the two hubs, all shared with Legacy and Compact pods.
There are no Express trunks.
The stations are tight, with parts of 41 meters at Waterloo and Bank, and each other station is as in `london-full`.
The roads are filleted as in `london-full`, except the roads of Waterloo and Bank, which stay straight.
The Waterloo throat is 90 meters from its junction, Bank is turned by 5 degrees, `road-in-05` at Waterloo is curved, and the junction lanes `940GZZLUWLO-move-05-01` and `940GZZLUBNK-move-08-06` are removed.
Together, these changes leave the [bank audit](station-banks.md) with no refusal.
There are two Express services, one in each direction between the two stations, with a party limit of 20.
The 16 Express pods start at `express-parking`, a comb of 16 berths beside Waterloo, between its berth rows and link 100.
Two roads join the comb to the link 100 portals at Waterloo, so an Express pod at the comb is about 650 to 700 meters of route from the first berth of Waterloo.
The layout audit treats the comb as a Parking facility of Waterloo, for this variant only.
The variant sets no capacity flag, and a capacity flag with it gives an error.
The network has 5,790 nodes and 9,089 lanes.
The project has 343 pods.
The variant is opt-in, and the [shared-track qualification](contracts/express-shared-track-qualification-proposal.md) gives its status: it qualified on 2026-11-20.

```sh
mise run scenario -- -preset london-full -express shared -output /tmp/podsim-london-full-shared.json
```

The `london-full:wharf` variant adds the first pair of the [Express London hubs](design/london-hubs-d8-d9.md) design to `london-full:shared`, which does not change.
It adds two Express services between London Bridge and Canary Wharf, on links 089, 088, and 154 through Bermondsey and Canada Water, and 16 Express pods at `express-parking-lnb`, a comb beside London Bridge.
Waterloo has a 60 m longer approach.
The roads of the two new hubs are straight, except `940GZZLULNB-road-out-01`, which is curved.
The two pairs share no Express route.
The variant is opt-in; its adopted +60 m Waterloo layout passed HX7 and HX10 to HX12 in the [station admission reruns](studies/station-admission.md#branch-and-ci-checks), with desktop Chrome review pending (see the [wharf qualification](contracts/express-wharf-qualification-proposal.md)).

The `london-full:hubs` variant adds decision HB-D19 C of the hubs design to the original Wharf layout.
It adds four Express services: between London Bridge and Waterloo through Southwark on links 280 and 350, and between Waterloo and Canary Wharf on these links and the links of the wharf pair.
It retains the original approach at Waterloo and the two existing combs.
The two Express networks become one, so each Express pod can serve each service, and an idle Express pod goes to the first Express parking in network order, `express-parking`.
The variant is opt-in and is not qualified.

The `compact-station` preset shows the bays at work.
Its bays are at 25 degrees with a 6 m pitch.
Pods wait at a holding node and go through a shared aisle one at a time to park at rest in a bay.
A pod that leaves backs out of its bay, stops for 1 second at the aisle, and drives forward to a receiving node.
The lanes of the bays and the aisle have a speed limit of 2 m/s.

```sh
mise run scenario -- -preset compact-station -output /tmp/podsim-compact.json
```

### Capacity flags

The capacity flags change the berths, the initial pods, the berth pitch, the station scale, the station shape, the Compact stations, the junctions, and the station roads of a preset.
A flag that is not on the command line keeps the preset value, so the output without flags does not change.
They do not apply to `independent-banks`, `compact-station`, or a `london-full` variant other than `none`.

| Flag | Effect |
| --- | --- |
| `-station-berths N` | Set the berths of each passenger station. |
| `-parking-berths N` | Set the berths of each parking station, or the slots of each lane of a depot. |
| `-parking-lanes N` | Ring and London presets. Make each parking station a [depot](model.md#parking-depots) with 1 to 8 lanes. `-parking-berths` then sets the slots of each lane, and `-berths` sets the slots of each lane of one London parking station. A London depot is at most 200 meters long. The London presets have depots of 2 lanes of 6 slots by default, and `-parking-lanes 0` gives ordinary parking stations with 12 berths. |
| `-berths ID=N,ID=N` | Set the berths of single stations by station ID, such as `station-19` or the ID of a TfL station. |
| `-station-pods N` | London presets only. Set the initial pods of each passenger station. |
| `-parking-pods N` | London presets only. Set the initial pods of each parking station. |
| `-berth-pitch M` | Set the distance in meters between two berths of a station. The minimum is 25. On a London preset, M is the pitch at station scale 1, and the station scale multiplies it. A tight London station keeps its pitch of 25 meters, so M sets only the wide stations, the Compact stations in the heading search, and the parking stations. |
| `-station-scale S` | London presets only. Multiply the size of each wide or Compact passenger station past its throat by S, which is greater than 0 and at most 1. The diverge and the merge stay 80 meters from the junction, and the entry, the berth rows, the berth pitch, and the distance of the arrival and departure lanes from the station axis scale. The scaled pitch must be at least 25 meters. A tight station and the parking stations do not change, and the arrival and departure lanes of a Compact station stay outside its bays. The default is 0.5. `london-full:dedicated` is built from `london-full` with wide stations at scale 1, so its approved geometry does not change. With `-wide-stations`, some scales give a layout conflict, such as 0.7 and 0.75 for `london-full`. |
| `-wide-stations` | London presets only. Give each passenger station that is not a Compact station the shape that `-station-scale` and `-berth-pitch` set. Without the flag, such a station is tight: its arrival and departure lanes are 25 meters from the station axis, its entry is 25 meters past the throat, its first berth row is 25 meters past the entry, and its berth pitch is 25 meters. The tight shape is the preset value since November 16, 2026. With the flag, the project name ends with " (custom capacity)". With no other flag, the stations then have the shape of the preset from before that date. The roads keep the preset value of `-road-fillets`: `london-full` has filleted roads, and `london-central` has straight roads. `-road-fillets=false` gives `london-full` with straight roads. |
| `-compact-stations ID,ID` | London presets only. Give at most 8 passenger stations the four bays of the [compact station](model.md#compact-bays), in place of the default list. `none` gives no Compact stations. With a Compact station, each pod is Compact. `-berths` must not name a Compact station. |
| `-junctions chords\|ramps` | London presets only. Select the junctions that join the links of each passenger station. `chords` gives a movement lane from each arrival portal to each departure portal, U-turns included. `ramps` gives the [ramp junctions](design/london-junctions.md): split nodes along each arrival, join nodes along each departure, and a ramp from each arrival to each other departure. There is no U-turn ramp, and no ramp for a turn that is too tight for 5 m/s. The default is `chords`. `london-full:dedicated` keeps its chords, so its approved geometry does not change. |
| `-road-fillets` | London presets only. Give each station road and each Parking facility road a quadratic curve that leaves the lane before it and joins the lane after it at their headings, by the [London road fillets proposal](contracts/london-fillets-proposal.md). The speed limit of a curved road is the smaller of 14 m/s and the square root of 2r, where r is its smallest radius in meters. A road keeps its chord at 14 m/s when an end is already tangent, when the headings do not meet ahead of both ends, or when its speed would be below 5 m/s. The movement lanes keep their chords. The flag has no effect with `-junctions ramps`. The preset value is on for `london-full` and off for `london-central`. `-road-fillets=false` gives `london-full` with straight roads, and the project name ends with " (custom capacity)". |

```sh
mise run scenario -- -preset scale100 -berths station-19=8 -berth-pitch 68 -output /tmp/podsim-station19-8.json
mise run scenario -- -preset london-central -station-berths 3 -berths 940GZZLUEMB=2 -parking-lanes 0 -parking-berths 24 -output /tmp/podsim-london-3.json
```

A ring station has a 30-meter pitch, and a `scale100` station has a 75-meter pitch.
A tight `london-central` or `london-full` station has a 25-meter pitch.
A wide station has a 75-meter pitch at station scale 1, which is 37.5 meters at the default scale 0.5.
The ring and `scale100` presets put the initial pods round robin on the passenger stations, and a full station gets no more pods.
With changed capacity, the project name ends with "(custom capacity)".

A changed preset gets a layout check.
If two lanes are too near each other, the command writes no project and gives an error that names the station and the lanes.
In a ring or `scale100` network, two lanes without a common node must be at least 12 meters apart on the paths that the pods follow.
For the London layout rules, see [London capacity options](london.md#capacity-options).
An unknown station ID, a berth count out of range, more pods than berths, or a network over the project limits also gives an error.

| Station | Berths |
| --- | --- |
| London station | 1 to 200 |
| Ring or mesh station | 1 to 62, because its entry and exit nodes have a lane for each berth, and a node can have at most 64 lanes |
| Ring depot | At most 200 slots |

The first lane of a ring depot is 12 meters from the through lane, its lanes are 6 meters apart, its slots are 6 meters apart, and the initial parking pods fill the heads of the lanes first.
Its run lanes and throats run at 2 m/s, so that the lane gap audit accepts the 6-meter spacing.
The layout check skips the depot lanes, because the lane gap audit of the server checks them.

### Incident flags

These flags write the [`faults`](operations.md#faults) and [`emergencies`](operations.md#emergencies) members.
A flag that is not on the command line writes nothing, so the output keeps the preset value.

| Flag | Writes |
| --- | --- |
| `-fault-rate` | `faults.perHour` |
| `-debris-share` | `faults.debrisShare`. It needs `-fault-rate`. |
| `-debris-meters` | `faults.debrisMeters`. It needs `-fault-rate`. |
| `-fault-duration` | `faults.duration`, as `fixed:S`, `uniform:MIN:MAX`, or `exponential:MIN:MAX:MEAN`. It needs `-fault-rate`. |
| `-evacuation-seconds` | `faults.evacuationSeconds` |
| `-emergency-rate` | `emergencies.perHour` |

### Summary line

The command writes one summary line to standard error.
The line gives the preset, the passenger and parking berths, the pods, the nodes and lanes with their limits, the output bytes, the SHA-256 of the network, and the number of soft layout conflicts.
A soft conflict does not stop the command.
The London presets can have soft conflicts, for example berths that are nearer to the TfL position of another station.

## Other tools

| Tool | Purpose |
| --- | --- |
| `cmd/projectcheck` | Checks a local project file. See [project check](project-check.md). |
| `cmd/parkride` | Runs finite car itineraries around pod journeys. See [its instructions](../internal/parkride/README.md) and the [offline workflow](offline-workflow.md). |
| `tools/londonfull` | Prepares the LondonFull source data. See [its instructions](../tools/londonfull/README.md). |
