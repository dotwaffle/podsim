"use strict";
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const ride = require("./ride.js");
const doors = require("./ride-doors.js");

test("each plug door clears the shell before sliding and uncovers the full doorway", () => {
  const bytes = fs.readFileSync(path.join(__dirname, "pod.glb"));
  const model = ride.parsePodModel(bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.length));
  for (const length of [4, 6]) {
    for (const side of ["left", "right"]) {
      const sign = side === "left" ? -1 : 1;
      const names = Object.values(doors.parts(side));
      let rear = Infinity, front = -Infinity;
      for (const name of names) {
        const { positions } = ride.stretchPart(model.parts[name], length / model.length, model.length);
        for (let i = 0; i < positions.length; i += 3) {
          assert.ok(sign * positions[i] > 0, name + " is on the boarding side");
          rear = Math.min(rear, positions[i + 2]);
          front = Math.max(front, positions[i + 2]);
        }
      }
      const [plug, startZ] = doors.offset(side, 0.2);
      assert.ok(sign * plug > 0.04, "the leaf clears the 4 cm wall");
      assert.equal(Math.abs(startZ), 0);
      const [midX, midZ] = doors.offset(side, 0.6);
      const [endX, endZ] = doors.offset(side, 1);
      assert.equal(midX, plug);
      assert.equal(endX, plug);
      assert.ok(midZ < 0 && midZ > endZ);
      assert.ok(front + endZ < rear, side + " doorway clears in the " + length + " m class");
      assert.deepEqual(doors.offset(side, -1), doors.offset(side, 0));
      assert.deepEqual(doors.offset(side, 2), doors.offset(side, 1));
    }
  }
});
