"use strict";

const assert = require("node:assert/strict");
const test = require("node:test");
const ride = require("./ride.js");
const platforms = require("./ride-platforms.js");

// The stub records the buffers sent to Babylon. The box vertices are in Babylon's local frame.
function build(stations) {
  const atlases = [];
  class Mesh {
    constructor(name) { this.name = name; }
    thinInstanceSetBuffer(kind, buffer, stride, fixed) {
      assert.equal(kind, "matrix");
      assert.equal(stride, 16);
      assert.equal(fixed, true);
      this.matrices = buffer;
    }
    freezeWorldMatrix() {}
  }
  class VertexData {
    static CreateBox({ width, height, depth }) {
      return { positions: [-width / 2, -height / 2, -depth / 2, width / 2, height / 2, depth / 2], normals: [-1, 0, 0, 1, 0, 0], indices: [] };
    }
    applyToMesh(mesh) { mesh.data = this; }
  }
  class DynamicTexture {
    constructor(name, size) {
      this.size = size;
      this.glyphs = [];
      atlases.push(this);
    }
    getContext() { return { fillRect() {}, fillText: (value, x, y) => this.glyphs.push({ value, x, y }) }; }
    update() {}
  }
  const B = { Mesh, VertexData, Color3: class {}, StandardMaterial: class {}, DynamicTexture };
  return { ...platforms.build(B, {}, stations, {}, ride.boxUVs), atlases };
}

function berth(id, x, y, heading, height) { return { id, x, y, heading, height }; }

function close(actual, expected) {
  assert.ok(Math.abs(actual - expected) < 1e-5, `got ${actual}, expected ${expected}`);
}

// Return the point in the parked pod's frame. Local x is its right side.
function local(berth, [x, y, z]) {
  const dx = x - berth.x, dy = -z - berth.y;
  return [-dx * Math.sin(berth.heading) + dy * Math.cos(berth.heading), y - berth.height, dx * Math.cos(berth.heading) + dy * Math.sin(berth.heading)];
}

test("islands and signs follow each arrived pod at its berth height", () => {
  const berths = [berth("near", 1200, -800, Math.PI * 25 / 180, 1), berth("far", 1206, -800, -1.4, 4.25)];
  const station = { id: "s", berths };
  const world = build([station]);
  const islands = world.meshes.find((mesh) => mesh.name === "boarding islands");
  const signs = world.meshes.find((mesh) => mesh.name === "bay numbers");
  const panel = platforms.platformParts(false).find((part) => part.name === "number panel");
  for (const [index, berth] of berths.entries()) {
    const matrix = islands.matrices.slice(16 * index, 16 * (index + 1));
    assert.deepEqual(Array.from(matrix.slice(12, 15)), [berth.x, berth.height, -berth.y]);
    close(matrix[8], Math.cos(berth.heading));
    close(matrix[10], -Math.sin(berth.heading));
    close(matrix[0], -Math.sin(berth.heading));
    close(matrix[2], -Math.cos(berth.heading));
    const bay = world.bays[index];
    assert.equal(bay.berthID, berth.id);
    assert.equal(bay.stationID, station.id);
    assert.equal(bay.number, index + 1);
    const [right, up, along] = local(berth, [bay.x, bay.height, bay.z]);
    close(right, panel.right); close(up, panel.up); close(along, panel.along);
    for (const side of [-1, 1]) {
      const start = 24 * index + (side === 1 ? 12 : 0);
      const corner = (i) => local(berth, signs.data.positions.slice(start + 3 * i, start + 3 * i + 3));
      const left = corner(0), right = corner(1), top = corner(2);
      assert.ok((left[2] - along) * side > panel.length / 2, "the number is in front of its backing");
      assert.ok((right[0] - left[0]) * side < 0, "text reads from left to right on each face");
      assert.ok(top[1] > right[1], "text reads upright");
    }
  }
  assert.equal(world.receivers.length, 1);
  assert.ok(world.receivers.includes(islands));
});

test("depots share service walks and have no passenger signs or platform view", () => {
  const b = berth("b", 18, 3, 0.46, 2);
  const depot = { id: "depot", parkingOnly: true, berths: [b] };
  const empty = build([{ id: "empty", berths: [] }]);
  assert.deepEqual(empty.meshes, []);
  assert.deepEqual(empty.atlases, []);
  const yard = build([depot]);
  assert.deepEqual(yard.meshes.map((mesh) => mesh.name), ["depot walks"]);
  assert.equal(yard.atlases.length, 0);
  assert.equal(yard.bays.length, 0);
  assert.equal(yard.platformViews.size, 0);
  const parts = platforms.platformParts(true);
  assert.ok(parts.some((part) => part.name === "service cabinet"));
  assert.ok(parts.some((part) => part.name === "hazard bar"));
  assert.ok(!parts.some((part) => part.name === "canopy" || part.name === "edge strip"));
});

test("bay numbers reuse one atlas and three meshes across stations", () => {
  const berths = Array.from({ length: 200 }, (_, i) => berth(String(i), i * 6, 0, 0, 1));
  const world = build([{ id: "one", berths }, { id: "two", berths: berths.slice(0, 5) }, { id: "yard", parkingOnly: true, berths }]);
  assert.equal(world.meshes.length, 3);
  assert.equal(world.bays.length, 205);
  assert.equal(world.bays.at(-1).number, 5);
  const [atlas] = world.atlases;
  assert.equal(world.atlases.length, 1);
  assert.deepEqual(atlas.size, { width: 2048, height: 2048 });
  const numbers = atlas.glyphs.filter((glyph) => glyph.value !== "BAY");
  assert.equal(numbers.length, 200);
  assert.deepEqual([numbers[0].value, numbers.at(-1).value], ["01", "200"]);
  const { uvs } = world.meshes.find((mesh) => mesh.name === "bay numbers").data;
  for (const i of [0, 15, 16, 199, 203]) {
    const glyph = numbers[world.bays[i].number - 1];
    const u = glyph.x / atlas.size.width, v = 1 - glyph.y / atlas.size.height;
    const index = i * 16;
    assert.ok(uvs[index] < u && u < uvs[index + 4], `bay ${i} samples its atlas column`);
    assert.ok(uvs[index + 1] < v && v < uvs[index + 5], `bay ${i} samples its atlas row`);
  }
});

test("a compact platform camera stands on the deck and sees the pod below its short canopy", () => {
  const berths = Array.from({ length: 4 }, (_, i) => berth(String(i + 1), i * 6, 0, 25 * Math.PI / 180, 1.3));
  const world = build([{ id: "compact", berths }]);
  assert.deepEqual(world.platformViews.get("2"), platforms.platformView(berths[1]));
  const view = world.platformViews.get("1"), parts = platforms.platformParts(false);
  const deck = parts.find((part) => part.name === "island"), roof = parts.find((part) => part.name === "canopy");
  const strip = parts.find((part) => part.name === "edge strip");
  const ribs = parts.filter((part) => part.name === "tactile rib");
  assert.ok(ribs.length > 1 && ribs.every((part) => part.up > strip.up));
  close(deck.right - deck.width / 2, 0.86);
  assert.ok(roof.length < deck.length && roof.right - roof.width / 2 > 0.86, "the roof covers only the island");
  const eye = local(berths[0], view.eye);
  assert.ok(Math.abs(eye[0] - deck.right) < deck.width / 2 && Math.abs(eye[2] - deck.along) < deck.length / 2);
  const standingHeight = eye[1] - deck.up - deck.height / 2;
  assert.ok(standingHeight > 1.5 && standingHeight < 1.9);
  const at = local(berths[0], view.target);
  assert.ok(Math.abs(at[0]) < 0.75 && Math.abs(at[2]) < 2 && at[1] > 0.6 && at[1] < 1.8);
  for (let i = 0; i <= 100; i++) {
    const point = view.eye.map((value, axis) => value + (view.target[axis] - value) * i / 100);
    for (const berth of berths) {
      const [right, up, along] = local(berth, point);
      for (const part of parts) {
        assert.ok(Math.abs(right - part.right) > part.width / 2 || Math.abs(up - part.up) > part.height / 2 || Math.abs(along - part.along) > part.length / 2, `view passes through ${part.name} at ${berth.id}`);
      }
    }
  }
});

test("the bay service board sweeps clear of all platform parts and the pod body", () => {
  const service = require("./ride-service.js");
  const b = berth("b1", 25, -40, 0.35, 1.5);
  const world = build([{ id: "s", berths: [b] }]);
  const bay = world.bays[0];
  const [boardRight, boardUp, boardAlong] = local(b, [bay.boardX, bay.boardY, bay.boardZ]);
  const radius = service.BOARD_WIDTH / 2;
  const halfHeight = service.BOARD_HEIGHT / 2;
  const parts = platforms.platformParts(false);
  for (const part of parts) {
    const verticalOverlap = boardUp - halfHeight < part.up + part.height / 2 && boardUp + halfHeight > part.up - part.height / 2;
    if (!verticalOverlap) continue;
    const dx = Math.max(part.right - part.width / 2 - boardRight, 0, boardRight - (part.right + part.width / 2));
    const dz = Math.max(part.along - part.length / 2 - boardAlong, 0, boardAlong - (part.along + part.length / 2));
    assert.ok(Math.hypot(dx, dz) > radius, `service board sweep intersects ${part.name}`);
  }
  assert.ok(boardRight - radius > 0.75, "service board clears the pod body horizontally");
  assert.ok(boardUp - halfHeight > 2.2, "service board clears the pod roof and platform sightline");
});
