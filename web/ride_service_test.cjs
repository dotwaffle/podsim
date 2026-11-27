const test = require("node:test");
const assert = require("node:assert/strict");
const ride = require("./ride.js");
const { nearbyBoards } = require("./ride-service.js");

test("a moving pod has closed doors even between two bay display updates", () => {
  assert.equal(ride.doorFraction(0.8, true, 0.01, 0.1), 0);
  assert.equal(ride.doorFraction(0, true, 0, 0.1), 0.2);
  assert.equal(ride.doorFraction(0.5, false, 0, 0.25), 0);
});

test("each board uses its own berth, stop and status", () => {
  const bays = new Map([["w1", {berthID: "w1", x: 0, z: 0}], ["w2", {berthID: "w2", x: 3, z: 0}], ["far", {berthID: "far", x: 90, z: 0}]]);
  const rows = [
    {pod: "02", berth: "w2", destination: "b", status: "Held: Pod ahead"},
    {pod: "01", berth: "w1", destination: "b", status: "Boarding", doorsOpen: true},
    {pod: "far", berth: "far"}, {pod: "removed", berth: "old"},
  ];
  const boards = nearbyBoards(rows, bays, new Map([["b", "Bank"]]), 1, 0);
  assert.deepEqual(boards.map(b => [b.bay.berthID, b.destination, b.service.status]), [
    ["w1", "Bank", "Boarding"], ["w2", "Bank", "Held: Pod ahead"],
  ]);
});
