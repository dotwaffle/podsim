"use strict";

const assert = require("node:assert/strict");
const test = require("node:test");
const corridor = require("./ride-corridor.js");
const {geoToWorld, laneSamples} = require("./ride.js");
const {validGeo} = require("./tiles.js");

const api = {geoToWorld, laneSamples, validGeo};
const london = {latitude: 51.5074, longitude: -0.1278, radius: 6371000, projection: "equirectangular"};

const B = {
  Mesh: class { freezeWorldMatrix() { this.frozen = true; } },
  VertexData: class { applyToMesh(mesh) { mesh.geometry = this; } },
  StandardMaterial: class {},
  Color3: class {},
};

function fixture(geo = london) {
  const slab = (id, lat, lon) => {
    const {x,y} = geoToWorld(geo,lat,lon);
    return {id, x, z: -y, width: 40, depth: 40};
  };
  return {geo, slabs: [slab("940GZZLUWLO",51.503299,-0.114780), slab("940GZZLUBNK",51.513132,-0.090047)],
    lanes: [], nodes: new Map(), hubs: [], pieces: []};
}

function render(layout) { return corridor.build(B, {}, layout, api); }

test("London scenery requires a supported projection and both station anchors", () => {
  const wrongProjection = fixture();
  wrongProjection.geo = {...london, radius: 1};
  assert.ok(render(wrongProjection) === null, "unsupported projection");
  assert.ok(render({...fixture(), geo: null}) === null, "missing projection");
  const missing = fixture();
  missing.slabs.pop();
  assert.ok(render(missing) === null, "missing anchor");
  const moved = fixture();
  moved.slabs[1].x += 750;
  assert.ok(render(moved) === null, "moved anchor");
});

test("The river and skyline follow the London reference when the projection origin changes", () => {
  const geo = {...london, latitude: 51.509, longitude: -0.19};
  for (const reference of [london,geo]) {
    const mesh = render(fixture(reference)), {positions, normals, indices, colors} = mesh.geometry;
    const northQuay = geoToWorld(reference,51.51125,-0.10068);
    const tate = geoToWorld(reference,51.507631,-0.099322);
    const dome = geoToWorld(reference,51.51383,-0.09835);
    const near = (p, height, radius) => {
      for (let i = 0; i < positions.length; i += 3) {
        if (positions[i+1] === height && Math.hypot(positions[i]-p.x,positions[i+2]+p.y) < radius) return true;
      }
      return false;
    };
    assert.ok(near(northQuay,0.06,.01), "water at the north quay");
    assert.ok(near(tate,95,8), "Bankside chimney");
    assert.ok(near(dome,110,2), "cathedral lantern");
    for (let i = 1; i < positions.length; i += 3) {
      assert.ok(positions[i] >= 0, `corridor vertex ${i} sits below ground at y=${positions[i]}`);
    }
    assert.equal(mesh.frozen, true);
    assert.equal(mesh.isPickable, false);
    assert.ok(indices.length / 3 < 12000);
    assert.equal(normals.length, positions.length);
    assert.equal(colors.length / 4, positions.length / 3);
    assert.ok(positions.every(Number.isFinite));
    assert.ok(indices.every(i => i >= 0 && i < positions.length / 3));
  }
});

function hasFrontage(layout) {
  const {positions} = render(layout).geometry;
  const center = geoToWorld(layout.geo,51.502815,-0.11295);
  for (let i = 0; i < positions.length; i += 3) {
    if (positions[i+1] === 23 && Math.hypot(positions[i]-center.x, positions[i+2]+center.y) < 25) return true;
  }
  return false;
}

test("Edited track and station geometry keep the Waterloo frontage clear", async t => {
  const site = geoToWorld(london,51.502815,-0.11295);
  const offset = (x,y) => ({x: site.x+x, y: site.y+y});
  const cases = {
    "nearby platform camera": l => l.slabs.push({id:"extra",x:site.x+60,z:-site.y,width:12,depth:12}),
    "hub deck": l => l.hubs.push({hull:[offset(-75,-75),offset(75,-75),offset(0,75)]}),
    "lane through a wall": l => {
      l.nodes.set("a",offset(-80,0)); l.nodes.set("b",offset(80,0));
      l.lanes.push({from:"a", to:"b"});
    },
    "rounded join": l => l.pieces.push({start:offset(-80,-70),end:offset(80,-70),control:offset(0,70)}),
  };
  assert.ok(hasFrontage(fixture()), "the frontage has a pediment before the edit");
  for (const [name, edit] of Object.entries(cases)) await t.test(name, () => {
    const layout = fixture(); edit(layout);
    assert.equal(hasFrontage(layout), false);
  });
  const outside = fixture();
  outside.nodes.set("a",offset(-90,-90)); outside.nodes.set("b",offset(90,-90));
  outside.lanes.push({from:"a",to:"b",control:offset(0,-55)});
  assert.ok(hasFrontage(outside), "a lane clear of the building leaves its frontage");
});
