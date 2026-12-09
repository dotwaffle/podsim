// Service boards use the same buffered stop as the pod doors.
(function (root) {
  "use strict";

  const BOARD_WIDTH = 2.05;
  const BOARD_HEIGHT = 0.64;

  function nearbyBoards(rows, bays, names, x, z) {
    const boards = [];
    for (const service of rows) {
      const bay = bays.get(service.berth);
      if (!bay) continue;
      const bx = bay.boardX ?? bay.x, bz = bay.boardZ ?? bay.z;
      const distance = Math.hypot(bx - x, bz - z);
      if (distance > 65) continue;
      boards.push({ bay, service, distance, destination: names.get(service.destination) || service.destination || "" });
    }
    return boards.sort((a, b) => a.distance - b.distance || a.bay.berthID.localeCompare(b.bay.berthID)).slice(0, 6);
  }

  function createBoards(B, scene) {
    const signs = [];
    function makeSign() {
      const plane = B.MeshBuilder.CreatePlane("bay-service", { width: BOARD_WIDTH, height: BOARD_HEIGHT }, scene);
      const texture = new B.DynamicTexture("bay-service", { width: 512, height: 160 }, scene, true);
      const material = new B.StandardMaterial("bay-service", scene);
      material.emissiveTexture = texture;
      material.disableLighting = true;
      material.backFaceCulling = false;
      plane.material = material;
      plane.billboardMode = B.Mesh.BILLBOARDMODE_Y;
      plane.isPickable = false;
      return { plane, texture, key: "" };
    }
    return function update(boards) {
      while (signs.length < boards.length) signs.push(makeSign());
      signs.forEach((sign, i) => {
        const board = boards[i];
        sign.plane.setEnabled(!!board);
        if (!board) return;
        const { bay, service, destination } = board;
        sign.plane.position.set(bay.boardX ?? bay.x, bay.boardY ?? (bay.height - 0.75), bay.boardZ ?? bay.z);
        const key = JSON.stringify([service.pod, service.status, destination]);
        if (sign.key === key) return;
        sign.key = key;
        const ctx = sign.texture.getContext();
        ctx.fillStyle = "#11252a"; ctx.fillRect(0, 0, 512, 160);
        ctx.fillStyle = service.doorsOpen ? "#a4eee3" : "#f4c681";
        ctx.font = "600 38px system-ui, sans-serif";
        ctx.fillText(service.status, 16, 53, 480);
        ctx.fillStyle = "#f6faf7"; ctx.font = "bold 46px system-ui, sans-serif";
        ctx.fillText(destination || service.pod, 16, 123, 480);
        sign.texture.update();
      });
    };
  }

  const api = { BOARD_WIDTH, BOARD_HEIGHT, nearbyBoards, createBoards };
  root.PodsimRideService = api;
  if (typeof module !== "undefined" && module.exports) module.exports = api;
})(globalThis);
