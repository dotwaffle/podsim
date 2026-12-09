"use strict";

(function (root) {
  // All dimensions are in meters in the parked pod's frame. Local x points
  // toward the door and local z points toward the nose.
  const SIGN = { right: 2.13, up: 2.28, along: 2.32, width: 1.12, height: 0.78, depth: 0.1 };
  // Hang the bay service display under the canopy center so its Y-billboard
  // clears the canopy posts, roof, sign post, pod body, and camera sightline.
  const BOARD = { right: 1.85, up: 2.62, along: 0 };
  const CELL = 128;
  const steel = [0.26, 0.34, 0.38], concrete = [0.76, 0.77, 0.74], aluminum = [0.77, 0.82, 0.82];
  const teal = [0.09, 0.48, 0.5], amber = [0.96, 0.64, 0.16], charcoal = [0.19, 0.23, 0.25];

  function bayPoint(berth, right, up, along) {
    const c = Math.cos(berth.heading), s = Math.sin(berth.heading);
    return [berth.x + along * c - right * s, berth.height + up, -(berth.y + along * s + right * c)];
  }

  function bayMatrix(berth) {
    const c = Math.cos(berth.heading), s = Math.sin(berth.heading);
    return [-s, 0, -c, 0, 0, 1, 0, 0, c, 0, -s, 0, berth.x, berth.height, -berth.y, 1];
  }

  // The camera stands on the open end of the assigned island. Its eye and
  // its sight line to the pod stay below the roof and inside the rear posts.
  function platformView(berth) {
    return { center: { x: berth.x, y: berth.y }, eye: bayPoint(berth, 2.85, 2.08, -2.46), target: bayPoint(berth, 0, 1.14, 0.45) };
  }

  // The passenger and depot modules each share one mesh across the network.
  function platformParts(parkingOnly) {
    const parts = [];
    function box(name, right, up, along, width, height, length, tint) {
      parts.push({ name, right, up, along, width, height, length, tint });
    }
    if (parkingOnly) {
      box("inspection walk", 1.42, 0.06, 0, 1.12, 0.26, 4.6, charcoal);
      box("service cabinet", 1.52, 0.65, 1.6, 0.64, 0.92, 0.86, steel);
      box("cabinet cap", 1.52, 1.14, 1.6, 0.68, 0.08, 0.91, amber);
      for (const end of [-1, 1]) {
        box("bracket", 0.87, -0.18, end * 1.76, 1.74, 0.24, 0.2, steel);
        box("hazard bar", 1.43, 0.205, end * 1.91, 1.0, 0.03, 0.14, amber);
      }
      return parts;
    }

    box("island", 2, 0.29, 0, 2.28, 0.3, 5.4, concrete);
    box("edge strip", 1.05, 0.455, 0, 0.28, 0.03, 5.28, amber);
    for (let i = -8; i <= 8; i++) box("tactile rib", 1.05, 0.48, i * 0.31, 0.21, 0.02, 0.06, [0.98, 0.77, 0.37]);
    box("underside girder", 2.68, -0.04, 0, 0.22, 0.36, 5.15, steel);
    for (const end of [-1, 1]) {
      box("bracket", 1.36, -0.29, end * 1.76, 2.72, 0.24, 0.24, steel);
      box("canopy post", 2.94, 1.8, end * 0.96, 0.1, 2.72, 0.14, steel);
    }
    box("canopy", 2.34, 3.24, 0, 1.58, 0.16, 2.86, aluminum);
    box("fascia", 1.56, 3.21, 0, 0.055, 0.14, 2.87, teal);
    box("light strip", 1.69, 3.145, 0, 0.09, 0.03, 2.56, [0.95, 0.96, 0.84]);
    box("sign post", SIGN.right, 1.18, SIGN.along, 0.075, 1.48, 0.075, steel);
    box("number panel", SIGN.right, SIGN.up, SIGN.along, SIGN.width, SIGN.height, SIGN.depth, charcoal);
    return parts;
  }

  function moduleMesh(B, scene, name, parts, matrices, material, boxUVs) {
    const data = new B.VertexData();
    data.positions = []; data.normals = []; data.indices = []; data.colors = [];
    for (const part of parts) {
      const box = B.VertexData.CreateBox({ width: part.width, height: part.height, depth: part.length });
      const base = data.positions.length / 3;
      for (let i = 0; i < box.positions.length; i += 3) {
        data.positions.push(part.right + box.positions[i], part.up + box.positions[i + 1], part.along + box.positions[i + 2]);
        data.colors.push(...part.tint, 1);
      }
      data.normals.push(...box.normals);
      data.indices.push(...box.indices.map((index) => base + index));
    }
    data.uvs = boxUVs(data.positions, data.normals, 4);
    const mesh = new B.Mesh(name, scene);
    data.applyToMesh(mesh);
    mesh.material = material;
    mesh.isPickable = false;
    mesh.thinInstanceSetBuffer("matrix", Float32Array.from(matrices), 16, true);
    mesh.freezeWorldMatrix();
    return mesh;
  }

  // Each station uses the first slots of the same atlas. The largest
  // station sets its size. A gutter keeps neighboring numbers out of the mipmaps.
  function numberMesh(B, scene, cards, maxNumber) {
    const columns = 2 ** Math.ceil(Math.log2(Math.ceil(Math.sqrt(maxNumber))));
    const rows = 2 ** Math.ceil(Math.log2(Math.ceil(maxNumber / columns)));
    const texture = new B.DynamicTexture("bay numbers", { width: columns * CELL, height: rows * CELL }, scene, true);
    const context = texture.getContext();
    context.fillStyle = "#142f36";
    context.fillRect(0, 0, columns * CELL, rows * CELL);
    context.textBaseline = "middle";
    context.textAlign = "center";
    for (let index = 0; index < maxNumber; index++) {
      const x = (index % columns) * CELL, y = Math.floor(index / columns) * CELL;
      context.fillStyle = "#9fe5db";
      context.font = "bold 22px system-ui, sans-serif";
      context.fillText("BAY", x + 64, y + 29);
      context.fillStyle = "#ffffff";
      context.font = "bold 70px system-ui, sans-serif";
      context.fillText(String(index + 1).padStart(2, "0"), x + 64, y + 80, 105);
    }
    texture.update();
    const data = new B.VertexData();
    data.positions = []; data.normals = []; data.uvs = []; data.indices = [];
    for (const { berth, number } of cards) {
      const col = (number - 1) % columns, row = Math.floor((number - 1) / columns);
      for (const side of [-1, 1]) {
        const base = data.positions.length / 3;
        for (const [u, v] of [[0, 0], [1, 0], [1, 1], [0, 1]]) {
          const right = SIGN.right - side * (u - 0.5) * (SIGN.width - 0.04);
          const up = SIGN.up + (v - 0.5) * (SIGN.height - 0.04);
          data.positions.push(...bayPoint(berth, right, up, SIGN.along + side * (SIGN.depth / 2 + 0.008)));
          data.normals.push(side * Math.cos(berth.heading), 0, -side * Math.sin(berth.heading));
          data.uvs.push((col + 0.04 + 0.92 * u) / columns, 1 - (row + 0.96 - 0.92 * v) / rows);
        }
        data.indices.push(base, base + 1, base + 2, base, base + 2, base + 3);
      }
    }
    const material = new B.StandardMaterial("bay numbers", scene);
    material.disableLighting = true;
    material.emissiveColor = new B.Color3(1, 1, 1);
    material.diffuseTexture = texture;
    const mesh = new B.Mesh("bay numbers", scene);
    data.applyToMesh(mesh);
    mesh.material = material;
    mesh.isPickable = false;
    mesh.freezeWorldMatrix();
    return mesh;
  }

  function build(B, scene, stations, material, boxUVs) {
    const bays = [], cards = [], meshes = [], receivers = [], platformViews = new Map();
    const passenger = [], depot = [];
    let maxNumber = 0;
    for (const station of stations) {
      for (const [index, berth] of station.berths.entries()) {
        const matrices = station.parkingOnly ? depot : passenger;
        matrices.push(...bayMatrix(berth));
        if (station.parkingOnly) continue;
        const number = index + 1;
        platformViews.set(berth.id, platformView(berth));
        maxNumber = Math.max(maxNumber, number);
        cards.push({ berth, number });
        const [x, height, z] = bayPoint(berth, SIGN.right, SIGN.up, SIGN.along);
        const [boardX, boardY, boardZ] = bayPoint(berth, BOARD.right, BOARD.up, BOARD.along);
        bays.push({ stationID: station.id, berthID: berth.id, number, x, z, height, boardX, boardY, boardZ });
      }
    }
    for (const [name, parkingOnly, matrices] of [["boarding islands", false, passenger], ["depot walks", true, depot]]) {
      if (!matrices.length) continue;
      const mesh = moduleMesh(B, scene, name, platformParts(parkingOnly), matrices, material, boxUVs);
      meshes.push(mesh);
      receivers.push(mesh);
    }
    if (cards.length) meshes.push(numberMesh(B, scene, cards, maxNumber));
    return { bays, meshes, receivers, platformViews };
  }

  const api = { build, platformView, platformParts };
  if (typeof module !== "undefined" && module.exports) module.exports = api;
  root.PodsimRidePlatforms = api;
})(typeof globalThis !== "undefined" ? globalThis : this);
