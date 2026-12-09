"use strict";

(function (root) {
  const names = {};
  for (const side of ["left", "right"]) {
    const prefix = side === "left" ? "doorLeft" : "doorRight";
    names[side] = { shell: prefix + "Shell", glass: prefix + "Glass", lining: prefix + "Lining", seal: prefix + "Seal" };
  }

  // Each leaf first moves clear of its gasket, then slides behind the opening.
  // Coordinates are meters in the Babylon pod frame, after the class stretch.
  function offset(side, openness) {
    const progress = Math.min(1, Math.max(0, openness));
    const out = 0.09 * Math.min(1, progress * 5);
    const aft = 0.93 * Math.max(0, (progress - 0.2) / 0.8);
    return [side === "left" ? -out : out, -aft];
  }

  const api = { parts: (side) => names[side], offset };
  if (typeof module !== "undefined" && module.exports) module.exports = api;
  root.RideDoors = api;
})(typeof globalThis !== "undefined" ? globalThis : this);
