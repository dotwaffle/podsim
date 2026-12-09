# LondonCentral qualification network

LondonCentral (`london-central`) maps the central London Underground topology onto a PRT network.
Pods use the guideways as independent vehicles.
The preset does not simulate Underground trains or service patterns.
[LondonFull](london-full.md) extends the source boundary to 269 normalized Tube sites plus 40 DLR sites (309 passenger sites).
Historical London measurements refer to this central preset.
Its topology and demand data remain unchanged after the rename.

## Initial boundary

The preset contains 96 passenger stations and three Parking facilities.
It includes all Underground stations in Zone 1 and Zone 1+2, the first adjacent stations outside that boundary, and contiguous extensions to selected radial gateways.
The gateways include Brixton, Canada Water, Finsbury Park, Hammersmith, Mile End, Shepherd's Bush, and Willesden Green.

The source has 127 unique station adjacencies.
Shared Underground corridors produce one PRT connection, not duplicate overlapping guideways.
Each connection has two offset, directed guideways.

Each passenger station has two off-line berths.
Seven passenger stations are Compact stations with four bays in place of their berths.
These are Regent's Park, Lambeth North, Lancaster Gate, Edgware Road (Bakerloo), Bayswater, Hyde Park Corner, and Borough.
West, north, and east Parking facilities are depots, each with 2 lanes of 6 slots.
The Parking facilities connect at Hammersmith (west), Finsbury Park (north), and Mile End (east).
The initial fleet has 114 Compact pods: one at each passenger station and six at each Parking facility.
The scenario command can change these counts and layouts.
See [capacity options](#capacity-options) and [depots and Compact stations](london-full.md#depots-and-compact-stations).

Paddington's two Underground stop records are one PRT station.
Bank and Monument are also one station because they form one interchange complex.
Other lines connect only where the source uses the same station or where this normalization explicitly joins an interchange.
A crossing on the two-dimensional drawing does not create a connection.

## Geometry

The checked-in source keeps the TfL latitude and longitude for each station.
The generator uses a local meter projection centered on Charing Cross.
This keeps the distance and density differences across the selected area.
It adds no mapping dependency.

Guideway links are straight between station areas.
Their two directions are 18 meters from the centerline, one on each side.
Each link has a separate arrival portal and departure portal at each end.
The portals prevent opposite directions from sharing one station node.

Short movement lanes connect each arrival portal to each departure portal.
These lanes let pods continue through the station area, change corridors, or reverse direction.
Each movement has a separate separation group.
Movements conflict when they share a portal.
Unconnected movement crossings represent grade-separated paths.
Two lanes that merge or split at a shallow angle form a [lateral merge pair](model.md#junctions) with shorter junction zones.
The [shape clearance](reference.md#shape-clearance) rule gives these pairs to each network.

Station access branches from every arrival portal and rejoins every departure portal.
Each station has distinct diverge, entry, exit, and merge nodes.
Berths use separate arrival and departure spines.
This layout keeps access lanes away from occupied berths.
A road lane goes from each arrival portal to the diverge node, and from the merge node to each departure portal.
The road lanes of LondonCentral are straight.
LondonFull gives 676 of its 1,456 road lanes a curve, and most of these curves have a lower speed limit (see [station roads](london-full.md#station-roads)).
The core lanes of a station go from the diverge node, through the berths, to the merge node.
The station axis goes from the TfL station position through the middle of the berth rows.
The diverge and merge nodes are 80 meters out on this axis and 30 meters to each side of it.
A passenger station that is not a Compact station is tight.
Its entry and exit nodes are 105 meters out, its first berth row is 130 meters out, and its berth pitch is 25 meters.
Its arrival and departure lanes are 25 meters to each side of the axis.
The [station scale](reference.md#capacity-flags) sets the rest of a Compact station, and the preset uses 0.5.
At this scale, the entry and exit nodes are 140 meters out.
The arrival and departure lanes of a Compact station are about 54 meters to each side of the axis, so that they stay outside the bays.
With [`-wide-stations`](reference.md#capacity-flags), the station scale also sets the other passenger stations.
At scale 0.5, the entry and exit nodes are then 140 meters out, the first berth row is 185 meters out, the berth pitch is 37.5 meters, and the arrival and departure lanes are 50 meters to each side.
At station scale 1, these values are 200 meters, 290 meters, 75 meters, and 100 meters.
The [station scale study](studies/station-scale.md) measures the smaller and the tight stations.
The portals are 60 meters along the link from the station position, or nearer on a short link.
Thus pods do not make a hairpin turn between a guideway and the station.

Each station points its berth rows into the free space beside its own links.
The generator starts each station at the middle of the widest free angle between its links.
A through station then lies parallel to its line.
A terminus extends past the end of its line.
Then a search tries 72 headings at 5-degree steps for each station, in source order.
It does a maximum of three passes and stops after a pass that changes no heading.
The search adds a penalty for each of these:

- A core lane that crosses a guideway or a movement lane.
- A crossing or overlap with another station.
- A core lane that is nearer than 36 meters to a core lane of another station.
  This is the distance between the two directions of a guideway.
- A different station whose TfL position is nearer to the berths than the TfL position of the station.

A heading that makes a road lane too short for project validation gets a much larger penalty.
A small penalty increases with the angle from the middle of the free angle.
A through station can also use the other side of its line for a slightly larger penalty.
The Parking facilities use the same search.
Their preferred headings are west, north, and east, and their gateway station is an obstacle.

After the heading search, the generator compares each station with its mirror image.
It reverses the complete arrival and departure arrangement, including the berth spines, without moving the berths or changing station IDs.
It accepts a mirror only when access-road crossings decrease and the existing layout penalties do not increase.
It checks both orientations against the actual links and nearby stations, not a compass-angle cutoff.
A tie keeps the current orientation.
The pass makes at most three sweeps.

In the layout of September 29, 2026, this reduced crossings among each station's access roads from 524 to 318 in LondonCentral and from 1,167 to 581 in LondonFull.
At that time, Acton Town in LondonFull decreased from 11 such crossings to 5.
In the current presets, the pass mirrors 84 of 99 station layouts in LondonCentral and 288 of 312 in LondonFull, including Parking facilities.
Some crossings remain because each arrival portal connects to the station and each departure portal connects from it.
Existing saved projects keep their stored geometry.
Historical capacity measurements describe the earlier geometry and do not qualify the mirrored presets.
The [paired load and restore study](studies/station-mirror-load.md) passes its safety checks but finds mixed service results.
LondonCentral Early demand has higher waits with mirroring.

The following crossing counts describe the layout before the mirror pass.
In the generated network, no core lane crosses a guideway or a movement lane.
Near the junction, road lanes cross guideways at 22 stations and movement lanes at 80 stations.
Each road lane has its own separation group, so the separation oracle treats such a crossing as grade-separated.
The road lanes of each Parking facility and its gateway station cross once, because they connect to the same portals.
No other lanes of two different stations cross.
The core lanes of two different stations are at least 42 meters apart.
For the 48 through stations, the median angle between the berth rows and the line is 2.6 degrees.
One is more than 30 degrees off.
Mansion House lies between three stations: Bank and Monument, Cannon Street, and St. Paul's.
With wide stations at station scale 1, each of its headings crosses a guideway or puts its berths nearer to one of these stations, so its berths are nearer to St. Paul's.
The tight stations of the preset do not have this conflict.
The two links of Willesden Green go in almost the same direction.
No road lane turns more than 135 degrees from its guideway.

Each station lane has one maneuver role: approach, entry, berth access, through, departure, or exit.
A lane of a Compact maneuver group takes its phase from the route.
At the end of each tick, the simulation sets each pod's station phase from its berth, its current lane, or its next lane.
The pod inspector shows phases such as `Approaching station`, `Accessing berth`, and `Departing berth`.
The station name shows on the line below the phase.
When a pod has no station phase, the inspector shows `Main network`.
These roles describe the existing movement and reservation flow.
They do not change route selection, admission priority, or resource ownership.

The network does not store tunnel depth.
Instead, each guideway, movement lane, and station path has an explicit separation group.
Different groups declare that unrelated paths can cross at different physical levels.
Only the separation oracle uses these groups.
The qualification tests run this oracle.
With `-state`, a `physical` or `logical` restore also checks the restored pods with it.
The oracle still checks paths that share a junction, even when their groups differ.
Projects without separation groups keep the original two-dimensional check.

## Demand

The checked-in demand snapshot is [`internal/scenarios/data/london-od-2019.csv`](../internal/scenarios/data/london-od-2019.csv).
It comes from TfL's 2019 midweek NUMBAT Underground OD matrix: <https://crowding.data.tfl.gov.uk/NUMBAT/NUMBAT%202019/NBT19_OD_data/NBT19MTT2b_od__LU_tb_wf.csv>.

The snapshot contains 8,474 directed OD pairs whose endpoints are both in the modeled network.
It covers 94 of the 96 passenger stations.
Nine Elms and Battersea Power Station have no rows because they opened after the 2019 source data.

The source defines eight bands:

| Band | Time |
| --- | --- |
| Early | 03:00-05:00 |
| Morning | 05:00-07:00 |
| AM peak | 07:00-10:00 |
| Interpeak | 10:00-16:00 |
| PM peak | 16:00-19:00 |
| Evening | 19:00-22:00 |
| Late | 22:00-00:30 |
| Night | 00:30-03:00 |

`LondonCentralDemand` normalizes the retained OD weights separately for each band.
The caller can apply one scale factor to choose the simulated request rate.
This keeps the source station and OD ratios.
It does not claim that the PRT system carries the complete Underground volume.

The portable London project includes the OD weights and all eight bands.
The preset rounds each weight to four significant digits.
This changes each band total by at most 12 parts per million.
Its demand settings select the AM peak band at 20 requests per simulated minute by default.
This rate is above the AM peak recovery limit of 13 requests per minute in the [London capacity envelope](studies/qualification.md#london-capacity-envelope).
The shared session samples those weights when automatic demand runs.
The editor can select another band before it applies the project.
State frames contain only the selected profile and band IDs, not the complete OD matrix.

A deterministic AM peak qualification, `TestLondonAMPeakSampleCompletes`, submits 40 OD-weighted requests at five-second intervals with seed 20260922.
With the code at commit `3b02de8`, all 40 completed by 1,411.0 simulated seconds.
Average pickup wait was 56.203 seconds, and maximum pickup wait was 389.950 seconds.
The current code gives different values, so do not compare these values with current runs.
At the end of the run, the test also rejects any pod at a station without an assigned berth.
It runs the geometric separation oracle once per simulated second.
The oracle skips only pod pairs in distinct separation groups that do not share a junction.

## Sources

The normalized topology snapshot is [`internal/scenarios/data/london-tube.json`](../internal/scenarios/data/london-tube.json).
It was captured on 2026-09-22 from TfL Unified API line route-sequence responses.
TfL describes these responses as line branches, ordered stops, station locations, and interchange information:

- <https://tfl.gov.uk/info-for/open-data-users/unified-api>
- <https://api.tfl.gov.uk/line/central/route/sequence/outbound>

Data provided by Transport for London.
Use of the source data remains subject to the TfL transport data terms: <https://tfl.gov.uk/corporate/terms-and-conditions/transport-data-service>.

The preset includes no map tiles or background image.
An optional background must use a permitted source, preserve attribution, and avoid dependence on public tile servers during tests.

## Generate

```sh
mise run scenario -- -preset london-central -output /tmp/podsim-london.json
mise run serve -- -project /tmp/podsim-london.json
```

The generated project has 99 stations, 1,907 nodes, 3,248 lanes, and 114 pods.
Project validation checks directed reachability between all passenger berths.
The preset starts with automatic demand disabled, and with redistribution and pickup reassignment on.
It turns on [virtual platoons](model.md#virtual-platoons) with at most 4 pods in a platoon.

A project can have at most 600 stations, 12,000 nodes, and 20,000 lanes.
The lane pairs at the nodes can be at most 250,000 in total.
The London preset has 21,132 pairs and the largest London capacity options in the tests have 29,336.
The lanes can have at most 64,000 track cells of about 30 meters in total.
The London preset has 14,829 cells and the largest London capacity options in the tests have 24,674.
These limits also apply to an edit of the London project in the editor.
The `serve` and `compare` commands read a `-project` file of 32 MiB or less.
The central generated file is indented, so it is about 2.6 MiB (2,701,745 bytes).
The generator uses compact JSON when indentation would exceed the project file limit.
Project validation also limits the compact JSON form of a project to 32 MiB, with room for the widest demand settings.
In that form, the London project is about 1.1 MiB (1,199,279 bytes).
The server writes the `-project` file in this form when it saves it.
When the editor applies the project, it compresses the command with gzip, so it sends about 0.2 MiB.
The server accepts a compressed command of 16 MiB or less, with 32 MiB plus 64 KiB of JSON or less after decompression.
Change a limit only after measured editor validation.

The view treats this project as a dense map because it has more than 30 stations.
Until the berths of a station separate on the screen, the station shows one marker.
The marker of a passenger station is at its junction, at the mean position of its arrival portals.
This point is within about 60 meters of the TfL station position.
The berths are about 100 to 250 meters away, and their rings replace the marker when you zoom in.
At the largest zoom, each station shows its berths, also the 6-meter slots of a depot and the Compact bays (see [Map navigation](user-guide.md#map-navigation)).
A Parking marker stays at the center of its depot slots, so it does not cover the marker of its gateway station.
The project also has more than 100 lanes, so the map sizes change with the zoom.
A marker has a radius of 150 meters on the map, but at least 3 and at most 10 CSS pixels.
A lane has a width of 30 meters on the map, but at least 2 and at most 5 CSS pixels.
A lane shorter than 24 CSS pixels on the screen has no direction arrow.
In a window smaller than 1100 by 728 CSS pixels, these sizes become smaller with the rest of the view.
The overview labels, expanded labels, and pod labels keep their size.
An expanded label that covers a lane can show as a short label, as on all maps.
The short label does not show the reserved-empty and free berths or the approaching pods.
At the largest zoom, the map shows only the full label.
As on all maps, where two direction arrows in about the same direction overlap, the map shows only one of them.
While a station shows one marker, its lanes are thinner and dimmer than the other lanes.
The direction arrows on these lanes are also dimmer.
A station lane that connects two lanes outside stations keeps the normal style.
Because of this, the rings of the `busy` and `rail-hub` presets stay continuous at each station.
Node dots show only when you zoom in far enough for the berths of a station to separate.
The slots of a depot and the bays of a Compact station are 6 meters apart, so these stations show one marker up to near the largest zoom, and their berths at the largest zoom.
Networks with 100 lanes or fewer, such as the example, keep each marker at the center of its berths.
They keep fixed marker and lane sizes and show node dots at all zoom levels.
A lane of any length can have a direction arrow.

On a dense map, the overview labels for the `From` and `To` stations and the selected pod's stations always show.
The view places the other overview labels in order of station size.
Parking facilities come first.
Their markers look like station markers, and the map does not show the idle pods in a collapsed station, except the selected pod.
Only the label tells that a marker is a Parking facility and how many pods it holds.
Then come the stations with more approach lanes.
Each link to a neighbor station has its own approach lane, so interchanges such as Baker Street and King's Cross St. Pancras come before stations on one line.
Stations with the same number of approach lanes keep the network order.
A label with a queue line comes before the labels without one.
The queue line is an alert, so a label without a queue line cannot hide it.
The view omits a label that covers an earlier label or the marker of an earlier station.
It also omits a label when an earlier label covers the station marker.
Thus, when neither station has a queue, the label of a large station can cover the marker of a smaller station, but not the opposite.
The other overview labels do not cover the label of the selected pod.
An overview label leaves out the word Station and the space after it at the start of a station name.
It shows a name of up to 20 characters in full.
For a longer name, it shows the first 19 characters and an ellipsis.
Only the selected pod has a map label until you zoom in to four times the `Fit` scale.
The view omits the label of another pod where it overlaps an overview label or an expanded label.

## Capacity options

The capacity flags of the scenario command change the berths and the initial pods of the London stations, and the berth pitch.
A `-berths` item names a station by its TfL ID, or by `parking-west`, `parking-north`, or `parking-east`.
The heading search uses the new berth counts.
Thus a change at one station can also change the heading of a nearby station.

After the build, a layout check finds the conflicts that the geometry rules above forbid:

- A core lane that crosses a guideway or a movement lane.
- A lane that crosses a lane of another station.
  The road lanes of a Parking facility and its gateway station can cross.
- A core lane that is nearer than 36 meters to a core lane of another station.
- A core node inside the area of another station.
- A road lane that is shorter than 25 meters.

For the check, a lane crosses another lane also when an end of one lane is on the other lane, or when the two lanes overlap along a line.
Two lanes that touch only at a common node do not cross.

Each of these conflicts stops the command.
The error names the station and the lanes.
The check also counts soft conflicts.
A soft conflict is a station whose berths are nearer to the TfL position of another station, or a TfL position inside the area of a station.
The preset has no soft conflicts.

All 96 passenger stations take 3 berths.
With wide stations at station scale 1, a core lane at Embankment then crosses a guideway, and a 40-meter pitch lets all 96 stations take 3 berths.
The next two projects use `-parking-lanes 0 -compact-stations none`.
3 berths at each passenger station and 24 berths at each Parking facility give 2,238 nodes and 3,629 lanes, with no soft conflicts.
The generated file has 2,870,074 bytes.
With wide stations at station scale 1 and a 40-meter pitch, 3 berths at each passenger station and 200 berths at each Parking facility give 3,822 nodes and 5,741 lanes, with 1 soft conflict.
This generated file has 3,835,570 bytes.
When the editor applies this project, the command has about 1.9 MiB of JSON, and the editor sends about 0.3 MiB with gzip.
Capacity options must also pass the layout audit.
A project below the node limit can still have station lanes that cross guideways.
The capacity tests in the [qualification results](studies/qualification.md#more-london-berths) did not find a change with the same 114 pods.

On a London station, the editor **Add physical berth** button adds one more row at the end of the berth chain.
The row gets the IDs that the scenario command gives to one more berth.
See [Edit the network](user-guide.md#edit-the-network).
