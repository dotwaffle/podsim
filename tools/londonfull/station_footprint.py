"""Build London passenger station study layouts from the London and Compact presets."""

import argparse
import json
import math
from pathlib import Path


def xy(point):
    return complex(point["x"], point["y"])


def point(z):
    return {"x": z.real, "y": z.imag}


def curve_limit(start, control, finish):
    """Use the minimum quadratic radius and the London ramp acceleration."""
    first = xy(control) - xy(start)
    change = xy(finish) - xy(control) - first
    cross = abs((first * change.conjugate()).imag)
    if cross == 0:
        return 14
    t = max(0, min(1, -(first * change.conjugate()).real / abs(change) ** 2))
    radius = 2 * abs(first + t * change) ** 3 / cross
    if radius < 5:
        raise ValueError(f"Compact turn radius is only {radius:.2f} m")
    return min(14, math.sqrt(2 * radius))


def independent(network, positions, at, pitch, split, site):
    lanes = {lane["id"]: lane for lane in network["lanes"]}
    for index in range(4):
        row = site + f"{index + 1:02d}-"
        y = 17 + index * pitch
        if split:
            y = 16 + (1 if index < 2 else -1) * (17 + (index % 2) * pitch)
        for suffix, x in [("arrival", -25), ("node", 0), ("departure", 25)]:
            positions[row + suffix]["position"] = at(x, y)
        lanes[row + "arrival-link"].update({"from": site + "entry", "control": at(-43, y)})
        lanes[row + "departure-link"].update({"to": site + "exit", "control": at(43, y)})


def curved_fan(network, positions, at, site, offsets):
    """Bring each approach tangent to the parallel platform at the stop."""
    removed = set()
    remove_lanes = set()
    lanes = {lane["id"]: lane for lane in network["lanes"]}
    for index, y in enumerate(offsets):
        row = site + f"{index + 1:02d}-"
        positions[row + "node"]["position"] = at(0, y)
        removed.update([row + "arrival", row + "departure"])
        remove_lanes.update([row + "arrival-link", row + "departure-link"])
        lanes[row + "in"].update(
            {"from": site + "entry", "to": row + "node", "control": at(-23, y)}
        )
        lanes[row + "out"].update({"from": row + "node", "to": site + "exit", "control": at(23, y)})
    network["nodes"] = [n for n in network["nodes"] if n["id"] not in removed]
    network["lanes"] = [lane for lane in network["lanes"] if lane["id"] not in remove_lanes]


def angled_pull_through(network, positions, station, at):
    """Stagger four independent stops and tilt each stop tangent by 8 degrees."""
    site = station["id"] + "-"
    offsets = [13, 27, -13, -27]
    curved_fan(network, positions, at, site, offsets)
    lanes = {lane["id"]: lane for lane in network["lanes"]}
    for index, (berth, y) in enumerate(zip(station["berths"], offsets, strict=True)):
        outer = index % 2 == 1
        x = 3 if outer else -3
        slope = math.copysign(math.tan(math.radians(8)), y) * (1 if outer else -1)
        positions[berth["node"]]["position"] = at(x, y)
        for suffix, control_x in [("-in", -23), ("-out", 23)]:
            lane = lanes[berth["id"] + suffix]
            lane["control"] = at(control_x, y + (control_x - x) * slope)
            lane["speedLimit"] = curve_limit(
                positions[lane["from"]]["position"],
                lane["control"],
                positions[lane["to"]]["position"],
            )


def infill_rows(network, positions, station, extra):
    """Keep the two inboard stops within the 25 m throat. Add others outboard."""
    count = len(station["berths"])
    if count not in (3, 4):
        raise ValueError("infill needs a three- or four-berth row station")
    first = station["berths"][0]
    lanes = {lane["id"]: lane for lane in network["lanes"]}
    for index in range(count, count + extra):
        berth_id = f"{station['id']}-{index + 1:02d}"
        node_id = berth_id + "-node"
        station["berths"].append(dict(first, id=berth_id, node=node_id))
        node = dict(id=node_id, position=positions[first["node"]]["position"])
        network["nodes"].append(node)
        positions[node_id] = node
        for suffix in ["-in", "-out"]:
            network["lanes"].append(dict(lanes[first["id"] + suffix], id=berth_id + suffix))
    offsets = [13, 26, -12.5, -25]
    offsets.extend(13 * (i - 1) for i in range(4, count + extra))
    return offsets[: count + extra]


def angled(network, station, template, at, aisles, trim, offset):
    site = station["id"] + "-"
    old_rows = tuple(berth["id"] + "-" for berth in station["berths"])
    for key in ["nodes", "lanes"]:
        network[key] = [item for item in network[key] if not item["id"].startswith(old_rows)]
    group = template["maneuverGroups"][0]
    template_points = {node["id"]: xy(node["position"]) for node in template["nodes"]}
    aisle_center = (template_points["hold"] + template_points["receive"]) / 2
    count = 4 // aisles
    for aisle in range(aisles):
        prefix = site + f"aisle-{aisle + 1}-"

        # Aisles on opposite sides of the station axis face outward.
        def place(p):
            depth = 14 + 26 * (aisle // 2) + p["y"] - aisle_center.imag
            return at(p["x"] - aisle_center.real, offset + (depth if aisle % 2 == 0 else -depth))

        branches = range(1, count + 1)
        kept = {"aisle-out"} | {f"aisle-{i}" for i in branches}
        bay_prefixes = tuple(f"bay-{i}-" for i in branches)
        kept.update(k for k in group["laneIDs"] if k.startswith(bay_prefixes))
        nodes = set()
        for lane in template["lanes"]:
            key = lane["id"]
            if key not in kept:
                continue
            start = f"branch-{count}" if key == "aisle-out" else lane["from"]
            end = lane["to"]
            nodes.update([start, end])
            copy = dict(lane, id=prefix + key)
            copy["from"], copy["to"] = prefix + start, prefix + end
            if "control" in copy:
                copy["control"] = place(copy["control"])
            network["lanes"].append(copy)
        for node in template["nodes"]:
            key = node["id"]
            if key not in nodes:
                continue
            position = node["position"]
            if key == "receive" and trim:
                position = point(template_points[key] - trim)
            network["nodes"].append(dict(id=prefix + key, position=place(position)))
        for key, start, end in [
            ("approach", site + "entry", prefix + "hold"),
            ("leave", prefix + "receive", site + "exit"),
        ]:
            network["lanes"].append(
                {
                    "id": prefix + key,
                    "from": start,
                    "to": end,
                    "speedLimit": 4,
                    "stationID": station["id"],
                    "stationRole": "berth-access" if key == "approach" else "departure",
                }
            )
        berths = station["berths"][aisle * count : (aisle + 1) * count]
        for i, berth in enumerate(berths, start=1):
            berth.pop("separationGroup", None)
            berth.update(node=prefix + f"berth-{i}", vehicleClasses=["compact"])
        network.setdefault("maneuverGroups", []).append(
            dict(
                id=prefix + "group",
                stationID=station["id"],
                berthIDs=[b["id"] for b in berths],
                laneIDs=[prefix + k for k in group["laneIDs"] if k in kept],
                reverseLaneIDs=[prefix + k for k in group["reverseLaneIDs"] if k in kept],
            )
        )


def measure(network, orientation, whole, site):
    nodes = {n["id"]: xy(n["position"]) / orientation for n in network["nodes"]}
    bounds = [[], []]
    for lane in network["lanes"]:
        key = lane["id"]
        if not key.startswith(site) or (
            not whole and key.startswith((site + "move-", site + "road-"))
        ):
            continue
        a, c = nodes[lane["from"]], nodes[lane["to"]]
        b = xy(lane["control"]) / orientation if "control" in lane else (a + c) / 2
        for values, first, mid, last in zip(
            bounds, [a.real, a.imag], [b.real, b.imag], [c.real, c.imag]
        ):
            values.extend([first, last])
            curvature = first - 2 * mid + last
            if curvature:
                t = (first - mid) / curvature
                if 0 < t < 1:
                    values.append((1 - t) ** 2 * first + 2 * t * (1 - t) * mid + t * t * last)
    return tuple(round(max(axis) - min(axis), 2) for axis in bounds)


def shift_three_berth_site(network, station, nodes, variant, center, axis, lateral):
    """Move the outer stop or bring the whole core 10 m closer to its junction."""
    site = station["id"] + "-"
    second = station["berths"][1]
    stop = nodes[second["node"]]

    def reflect(p):
        return point(center + axis * ((xy(p) - center) / axis).conjugate())

    if variant in ("junction-side-berth", "compact-access"):
        stop["position"] = reflect(stop["position"])
        for lane in network["lanes"]:
            if lane["id"] in (second["id"] + "-in", second["id"] + "-out"):
                lane["control"] = reflect(lane["control"])
    if variant == "junction-side-berth":
        return

    shift = -10 * lateral
    for key, node in nodes.items():
        if key.startswith(site):
            node["position"] = point(xy(node["position"]) + shift)
    for lane in network["lanes"]:
        key = lane["id"]
        if not key.startswith(site) or key.startswith(site + "move-") or "control" not in lane:
            continue
        road = key.startswith(site + "road-")
        lane["control"] = point(xy(lane["control"]) + (shift / 2 if road else shift))
        if road:
            lane["speedLimit"] = curve_limit(
                nodes[lane["from"]]["position"], lane["control"], nodes[lane["to"]]["position"]
            )


def append_straight_row(network, station, positions):
    """Continue the arrival and departure lanes by one berth row."""
    if len(station["berths"]) < 2 or station.get("banks"):
        raise ValueError("the extra row needs two straight berth rows and no banks")
    previous, last = station["berths"][-2:]
    old = last["id"]
    new = station["id"] + f"-{len(station['berths']) + 1:02d}"
    node_suffixes = ("-arrival", "-node", "-departure")
    lane_suffixes = ("-arrival-link", "-in", "-out", "-departure-link")
    lanes = {lane["id"]: lane for lane in network["lanes"]}
    if any(berth["id"] + s not in positions for berth in (previous, last) for s in node_suffixes):
        raise ValueError("the extra row needs arrival and departure nodes at both rows")
    if any(old + s not in lanes for s in lane_suffixes):
        raise ValueError("the extra row needs arrival and departure lanes at the last row")
    if any(new + s in positions for s in node_suffixes) or any(new + s in lanes for s in lane_suffixes):
        raise ValueError("the extra row would reuse an existing node or lane")
    copies = {previous["id"] + suffix: old + suffix for suffix in ("-arrival", "-departure")}
    new_nodes = []
    new_lanes = []
    for suffix in node_suffixes:
        node = positions[old + suffix]
        position = xy(node["position"])
        step = position - xy(positions[previous["id"] + suffix]["position"])
        copies[old + suffix] = new + suffix
        new_nodes.append(dict(node, id=new + suffix, position=point(position + step)))
    for suffix in lane_suffixes:
        lane = lanes[old + suffix]
        if "control" in lane or lane["from"] not in copies or lane["to"] not in copies:
            raise ValueError("the extra row needs a straight arrival and departure chain")
        new_lanes.append(dict(lane, id=new + suffix, **{"from": copies[lane["from"]], "to": copies[lane["to"]]}))
    network["nodes"].extend(new_nodes)
    network["lanes"].extend(new_lanes)
    station["berths"].append(dict(last, id=new, node=new + "-node"))


def extend_arrival_rows(network, station, positions, meters, fixed_outer):
    """Lengthen the lane before the first row. Optionally keep the last row in place."""
    berths = station["berths"]
    first = berths[0]["id"] + "-arrival"
    if first not in positions or len(berths) < 2:
        raise ValueError("the stopping section needs at least two arrival rows")
    direction = xy(positions[first]["position"]) - xy(positions[station["entry"]]["position"])
    axis = direction / abs(direction)
    shifts = {}
    previous = 0
    for i, berth in enumerate(berths):
        shift = meters * (1 - i / (len(berths) - 1)) if fixed_outer else meters
        arrival = xy(positions[berth["id"] + "-arrival"]["position"])
        distance = ((arrival - xy(positions[station["entry"]]["position"])) / axis).real + shift
        if distance <= previous:
            raise ValueError("the stopping section would reverse the arrival rows")
        previous = distance
        for suffix in ("-node", "-arrival", "-departure"):
            key = berth["id"] + suffix
            shifts[key] = shift * axis
            positions[key]["position"] = point(xy(positions[key]["position"]) + shifts[key])
    for lane in network["lanes"]:
        start, end = shifts.get(lane["from"], 0), shifts.get(lane["to"], 0)
        if (start or end) and "control" in lane:
            lane["control"] = point(xy(lane["control"]) + (start + end) / 2)
            if start != end:
                limit = curve_limit(positions[lane["from"]]["position"], lane["control"], positions[lane["to"]]["position"])
                lane["speedLimit"] = min(lane["speedLimit"], limit)


def edit_station(network, station, template, variant, pitch, extra, buffer_meters=60, fixed_outer=False, entry_offset=None):
    site = station["id"] + "-"
    positions = {n["id"]: n for n in network["nodes"]}
    entry, exit_ = [xy(positions[station[k]]["position"]) for k in ["entry", "exit"]]
    center = (entry + exit_) / 2
    axis = (exit_ - entry) / abs(exit_ - entry)
    lateral = xy(positions[site + "01-node"]["position"]) - center
    lateral /= abs(lateral)

    def at(x, y):
        return point(center + x * axis + y * lateral)

    if variant == "extra-row":
        append_straight_row(network, station, positions)
        return measure(network, axis, False, site), measure(network, axis, True, site)
    if variant == "offset-entry":
        if site + "01-arrival" not in positions or entry_offset is None:
            raise ValueError("the entry offset needs a row station and two coordinates")
        along, back = entry_offset
        toward_rows = xy(positions[site + "01-arrival"]["position"]) - entry
        positions[station["entry"]]["position"] = point(entry + along * axis - back * toward_rows / abs(toward_rows))
        return measure(network, axis, False, site), measure(network, axis, True, site)
    if variant == "entry-buffer":
        extend_arrival_rows(network, station, positions, buffer_meters, fixed_outer)
        return measure(network, axis, False, site), measure(network, axis, True, site)
    if variant in ("junction-side-berth", "shorter-access", "compact-access"):
        if len(station["berths"]) != 3 or site + "01-arrival" in positions:
            raise ValueError("this study needs three paired passenger berths")
        shift_three_berth_site(network, station, positions, variant, center, axis, lateral)
        return measure(network, axis, False, site), measure(network, axis, True, site)
    if variant == "angled-pull-through":
        angled_pull_through(network, positions, station, at)
        return measure(network, axis, False, site), measure(network, axis, True, site)
    trim = 0
    if variant in ("two-short-aisles", "four-short-aisles"):
        # End each aisle after its last retained bay.
        points = {n["id"]: xy(n["position"]) for n in template["nodes"]}
        last = "branch-1" if variant == "four-short-aisles" else "branch-2"
        trim = (points["branch-4"] - points[last]).real
    offset = {
        "split-independent": 16,
        "two-aisles": 16,
        "two-short-aisles": 16,
        "four-short-aisles": 48,
    }.get(variant, 0)
    if variant not in ["baseline", "curved-fan", "split-curved-fan", "infill"]:
        for key, x in [("entry", -45), ("exit", 45 - trim)]:
            positions[station[key]]["position"] = at(x, offset)
    if variant in ["curved-fan", "split-curved-fan", "infill"]:
        count = len(station["berths"])
        if variant == "infill":
            offsets = infill_rows(network, positions, station, extra)
        elif variant == "split-curved-fan":
            per_side = (count + 1) // 2
            offsets = [13 + i * pitch for i in range(per_side)]
            offsets += [-13 - i * pitch for i in range(count - per_side)]
        else:
            offsets = [13 + i * pitch for i in range(count)]
        curved_fan(network, positions, at, site, offsets)
    elif variant in ["independent", "split-independent"]:
        independent(network, positions, at, pitch, variant == "split-independent", site)
    elif variant in ["one-aisle", "two-aisles", "two-short-aisles", "four-short-aisles"]:
        aisles = {"one-aisle": 1, "two-aisles": 2, "two-short-aisles": 2, "four-short-aisles": 4}
        angled(network, station, template, at, aisles[variant], trim, offset)
    if variant in ["independent", "split-independent", "curved-fan", "split-curved-fan", "infill"]:
        for lane in network["lanes"]:
            if lane["id"].startswith(site + "0") and "control" in lane:
                lane["speedLimit"] = curve_limit(
                    positions[lane["from"]]["position"],
                    lane["control"],
                    positions[lane["to"]]["position"],
                )
    return measure(network, axis, False, site), measure(network, axis, True, site)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("london", type=Path)
    parser.add_argument("template", type=Path)
    parser.add_argument(
        "variant",
        choices=[
            "infill",
            "baseline",
            "curved-fan",
            "split-curved-fan",
            "independent",
            "split-independent",
            "one-aisle",
            "two-aisles",
            "two-short-aisles",
            "four-short-aisles",
            "angled-pull-through",
            "entry-buffer",
            "offset-entry",
            "extra-row",
            "shorter-access",
            "compact-access",
            "junction-side-berth",
        ],
    )
    parser.add_argument("output", type=Path)
    parser.add_argument("--pitch", default=13.0, type=float)
    parser.add_argument(
        "--stations",
        default="940GZZLUOXC",
        help="Comma-separated ordinary station IDs, or all for the split curved fan",
    )
    parser.add_argument("--max-berths", type=int, help="Limit an all-stations run by berth count")
    parser.add_argument(
        "--extra-berths",
        type=int,
        default=0,
        help="Additional stopping places for the infill study",
    )
    parser.add_argument("--buffer-meters", type=float, help="Length added before the first arrival row (default 60 m)")
    parser.add_argument("--fixed-outer-row", action="store_true", help="Keep the outer row in its original position")
    parser.add_argument("--entry-offset", nargs=2, type=float, metavar=("ALONG", "BACK"),
                        help="Move the entry toward the exit and away from the first row, in meters")
    args = parser.parse_args()
    if (args.entry_offset is not None) != (args.variant == "offset-entry"):
        parser.error("--entry-offset requires the offset-entry layout and both coordinates")
    if args.entry_offset and not all(math.isfinite(value) for value in args.entry_offset):
        parser.error("entry coordinates must be finite")
    if (args.buffer_meters is not None or args.fixed_outer_row) and args.variant != "entry-buffer":
        parser.error("buffer options need the entry-buffer layout")
    buffer_meters = 60 if args.buffer_meters is None else args.buffer_meters
    if not math.isfinite(buffer_meters) or buffer_meters <= 0:
        parser.error("buffer length must be finite and positive")
    if args.extra_berths < 0 or (args.extra_berths and args.variant != "infill"):
        parser.error("--extra-berths needs a nonnegative count and the infill layout")
    if args.max_berths is not None and (args.stations != "all" or args.max_berths < 1):
        parser.error("--max-berths needs --stations all and a positive count")
    if not math.isfinite(args.pitch) or args.pitch <= 0:
        parser.error("pitch must be finite and positive")
    config = json.loads(args.london.read_bytes())
    network = config["network"]
    template = json.loads(args.template.read_bytes())["network"]
    excluded = {g["stationID"] for g in network.get("maneuverGroups", [])}
    if args.variant not in ("entry-buffer", "offset-entry", "extra-row"):
        for service in config.get("expressServices", []):
            excluded.update([service["from"], service["to"]])
    eligible = {
        s["id"]: s for s in network["stations"] if not s["parkingOnly"] and s["id"] not in excluded
    }
    if args.stations == "all":
        if args.variant not in ["baseline", "split-curved-fan"]:
            parser.error("--stations all supports baseline and split-curved-fan")
        sites = [
            key
            for key, station in eligible.items()
            if args.max_berths is None or len(station["berths"]) <= args.max_berths
        ]
        if not sites:
            parser.error("no matching ordinary station")
    else:
        sites = args.stations.split(",")
        if len(set(sites)) != len(sites) or set(sites) - eligible.keys():
            parser.error("use distinct ordinary passenger station IDs")
    for site in sites:
        station = eligible[site]
        if (
            args.variant
            not in [
                "baseline",
                "curved-fan",
                "split-curved-fan",
                "infill",
                "entry-buffer",
                "offset-entry",
                "extra-row",
                "shorter-access",
                "junction-side-berth",
                "compact-access",
            ]
            and len(station["berths"]) != 4
        ):
            parser.error("this layout needs four berths")
        core, whole = edit_station(
            network, station, template, args.variant, args.pitch, args.extra_berths,
            buffer_meters, args.fixed_outer_row, args.entry_offset,
        )
        print(station["id"], len(station["berths"]), *core, *whole)
    if args.variant != "baseline":
        label = args.variant.replace("-", " ")
        location = eligible[sites[0]]["name"] if len(sites) == 1 else f"{len(sites)} stations"
        if args.variant == "infill" and len(sites) == 1:
            label = f"infill, {len(eligible[sites[0]]['berths'])} berths"
        config["name"] = f"{config['name']} ({label}, {location})"
    with args.output.open("w") as file:
        json.dump(config, file, separators=(",", ":"))


if __name__ == "__main__":
    main()
