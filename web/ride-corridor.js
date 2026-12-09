(function (root) {
  "use strict";

  // The two London presets use these TfL station anchors. Their berth rows
  // can lie several hundred meters from the station's geographic point.
  const stops = [
    ["940GZZLUWLO", 51.503299, -0.114780],
    ["940GZZLUBNK", 51.513132, -0.090047],
  ];

  // Each section goes from the north quay to the south quay, downstream.
  // The last column marks a bridge deck between this section and the next.
  const sections = [
    [51.50518, -0.12298, 51.50462, -0.11960],
    [51.50755, -0.12231, 51.50585, -0.11938, true],
    [51.50774, -0.12205, 51.50602, -0.11912],
    [51.50880, -0.12049, 51.50698, -0.11739],
    [51.50986, -0.11857, 51.50757, -0.11562, true],
    [51.51000, -0.11833, 51.50769, -0.11534],
    [51.51070, -0.11631, 51.50845, -0.11349],
    [51.51136, -0.11378, 51.50908, -0.11111],
    [51.51170, -0.11058, 51.50945, -0.10898],
    [51.51174, -0.10733, 51.50955, -0.10663],
    [51.51173, -0.10473, 51.50926, -0.10491, true],
    [51.51172, -0.10427, 51.50925, -0.10447],
    [51.51164, -0.10367, 51.50920, -0.10392, true],
    [51.51162, -0.10309, 51.50914, -0.10336],
    [51.51125, -0.10068, 51.50878, -0.10099],
    [51.51095, -0.09862, 51.50845, -0.09910, true],
    [51.51093, -0.09853, 51.50844, -0.09901],
    [51.51005, -0.09476, 51.50792, -0.09548, true],
    [51.51000, -0.09447, 51.50787, -0.09518],
    [51.50944, -0.09157, 51.50714, -0.09209, true],
    [51.50937, -0.09098, 51.50708, -0.09152],
    [51.50908, -0.08749, 51.50656, -0.08806, true],
    [51.50906, -0.08710, 51.50654, -0.08768],
    [51.50903, -0.08415, 51.50665, -0.08440],
  ];

  // Building coordinates are scenic approximations. Width and depth are
  // in meters. The angle turns the long wall from east toward north.
  const sites = [
    // Waterloo Road, the station frontage, and the railway arches.
    ["station", 51.502815, -0.11295, 72, 25, 17, -41],
    ["shed",    51.502055, -0.112813, 69, 55, 18, -41],
    ["arches",  51.50409, -0.11081, 76, 13, 9, 11],
    ["arches",  51.50426, -0.10934, 84, 13, 9, 11],
    ["stone",   51.50358, -0.116549, 28, 17, 16, -21],
    ["brick",   51.504638, -0.112915, 34, 19, 15, -24],
    ["brick",   51.504888, -0.11233, 42, 19, 17, -28],
    ["glass",   51.505136, -0.112894, 36, 21, 22, -22],
    ["stone",   51.5056, -0.112694, 42, 20, 16, -20],
    ["brick",   51.50598, -0.116105, 54, 21, 16, -21],
    ["stone",   51.504912, -0.109229, 36, 17, 15, -18],
    ["brick",   51.505456, -0.111162, 49, 21, 18, -18],
    ["slate",   51.50509, -0.108631, 28, 23, 21, 11],
    ["brick",   51.506228, -0.109015, 56, 26, 15, 10],
    ["glass",   51.50559, -0.10741, 42, 24, 24, 10],
    ["slate",   51.506594, -0.108254, 48, 28, 27, -4],
    ["brick",   51.50615, -0.10595, 53, 23, 17, -6],
    ["stone",   51.506554, -0.10491, 35, 25, 20, -8],
    ["glass",   51.507998, -0.10479, 38, 26, 32, -5],
    ["brick",   51.507304, -0.10301, 42, 19, 21, -9],
    ["slate",   51.50834, -0.10367, 36, 30, 35, -9],
    ["glass",   51.507838, -0.101438, 60, 30, 26, -10],
    ["brick",   51.508304, -0.100508, 45, 19, 18, -13],
    // Bankside and the north quay. The taller silhouettes stand behind them.
    ["tate",    51.507631, -0.099322, 61, 34, 95, -13],
    ["dome",    51.51383, -0.09835, 64, 49, 110, 8],
    ["glass",   51.512184, -0.101157, 46, 24, 30, -12],
    ["stone",   51.51121, -0.09767, 52, 29, 27, -14],
    ["slate",   51.511116, -0.096825, 49, 25, 25, -16],
    ["stone",   51.510524, -0.095038, 36, 21, 24, -16],
    ["brick",   51.51083, -0.09409, 43, 21, 20, -18],
    ["slate",   51.511556, -0.0955, 35, 19, 28, -17],
    ["stone",   51.512454, -0.094095, 43, 22, 25, -15],
    ["glass",   51.510665, -0.093278, 42, 20, 27, -18],
    ["stone",   51.512526, -0.093218, 38, 24, 24, -17],
    ["slate",   51.51127, -0.0921, 47, 28, 29, -18],
    ["stone",   51.512868, -0.092142, 28, 19, 22, -18],
    ["stone",   51.513218, -0.092361, 37, 24, 21, -18],
    ["stone",   51.513628, -0.087639, 63, 37, 24, -13],
    ["glass",   51.51447, -0.09297, 33, 22, 32, 3],
    ["stone",   51.51493, -0.09039, 37, 24, 24, -15],
    ["taper",   51.504288, -0.086915, 67, 55, 302, 10],
    ["flared",  51.511042, -0.083732, 56, 39, 159, -5],
    ["wedge",   51.51369, -0.08249, 64, 40, 221, -5],
    ["gherkin", 51.51445, -0.08032, 49, 45, 180, 9],
  ];

  function projectSites(layout, api) {
    if (!api.validGeo(layout.geo)) return null;
    const project = (lat, lon) => api.geoToWorld(layout.geo, lat, lon);
    for (const [id, lat, lon] of stops) {
      const slab = layout.slabs.find(s => s.id === id), anchor = project(lat, lon);
      if (!slab || Math.hypot(anchor.x - slab.x, anchor.y + slab.z) > 450) return null;
    }
    return sites.map(([kind, lat, lon, w, d, h, angle]) => {
      const {x, y} = project(lat, lon);
      const radians = angle * Math.PI / 180;
      return {kind, x, y, w, d, h, angle, cs: Math.cos(radians), sn: Math.sin(radians), radius: Math.hypot(w, d) / 2};
    });
  }

  function clearSites(sites, layout, laneSamples) {
    // Keep the platform camera, signs, and the full hub decks in the open.
    const bounds = layout.slabs.map(s => [s.x - s.width / 2, -s.z - s.depth / 2, s.x + s.width / 2, -s.z + s.depth / 2]);
    for (const {hull} of layout.hubs) {
      const xs = hull.map(p => p.x), ys = hull.map(p => p.y);
      bounds.push([Math.min(...xs), Math.min(...ys), Math.max(...xs), Math.max(...ys)]);
    }
    let free = sites.filter(s => bounds.every(([x0, y0, x1, y1]) =>
      Math.hypot(Math.max(x0 - s.x, s.x - x1, 0), Math.max(y0 - s.y, s.y - y1, 0)) > s.radius + 26));

    // A quadratic lies in the bounding box of its ends and its control.
    // Only sample curves whose box reaches a building.
    function exclude(a, b, control) {
      if (!a || !b) return;
      const c = control || a;
      const x0 = Math.min(a.x, b.x, c.x), x1 = Math.max(a.x, b.x, c.x);
      const y0 = Math.min(a.y, b.y, c.y), y1 = Math.max(a.y, b.y, c.y);
      let points;
      free = free.filter(s => {
        const r = s.radius + 18;
        if (s.x < x0 - r || s.x > x1 + r || s.y < y0 - r || s.y > y1 + r) return true;
        points ??= laneSamples(a, b, control);
        for (let i = 1; i < points.length; i++) {
          const p = points[i - 1], q = points[i];
          // The segment and rectangle overlap if their projections overlap
          // on the two building axes and on the normal of the segment.
          const ax = p.x - s.x, az = s.y - p.y, dx = q.x - p.x, dz = p.y - q.y;
          const u = s.cs * ax + s.sn * az, v = -s.sn * ax + s.cs * az;
          const du = s.cs * dx + s.sn * dz, dv = -s.sn * dx + s.cs * dz;
          const halfU = s.w / 2 + 12, halfV = s.d / 2 + 12;
          if (Math.abs(2*u + du) <= 2*halfU + Math.abs(du) &&
              Math.abs(2*v + dv) <= 2*halfV + Math.abs(dv) &&
              Math.abs(u*dv - v*du) <= halfU*Math.abs(dv) + halfV*Math.abs(du)) return false;
        }
        return true;
      });
    }
    for (const l of layout.lanes) exclude(layout.nodes.get(l.from), layout.nodes.get(l.to), l.control);
    for (const p of layout.pieces) exclude(p.start, p.end, p.control);
    return free;
  }

  // Faces use outward normals. Babylon draws their clockwise triangles.
  function geometry() {
    const positions = [], normals = [], colors = [], indices = [];
    function face(points, rgb) {
      const [a, b, c] = points, i = positions.length / 3;
      const ax = b[0] - a[0], ay = b[1] - a[1], az = b[2] - a[2];
      const bx = c[0] - a[0], by = c[1] - a[1], bz = c[2] - a[2];
      const nx = ay*bz - az*by, ny = az*bx - ax*bz, nz = ax*by - ay*bx, len = Math.hypot(nx, ny, nz);
      if (!len) return;
      for (const p of points) {
        positions.push(...p);
        normals.push(nx / len, ny / len, nz / len);
        colors.push(((rgb >> 16) & 255) / 255, ((rgb >> 8) & 255) / 255, (rgb & 255) / 255, 1);
      }
      for (let j = 1; j < points.length - 1; j++) indices.push(i, i + j + 1, i + j);
    }
    return {positions, normals, colors, indices, face};
  }

  function river(g, geo, project) {
    const path = sections.map(([nLat, nLon, sLat, sLon, bridge]) => {
      const n = project(geo, nLat, nLon), s = project(geo, sLat, sLon);
      return {n: [n.x, -n.y], s: [s.x, -s.y], bridge};
    });
    const bands = [0, 0.07, 0.24, 0.59, 0.85, 0.96, 1];
    const water = [0x527573, 0x547977, 0x557c7c, 0x557b7b, 0x537977, 0x527674];
    const lerp = (a, b, f) => a + (b - a) * f;
    for (let i = 1; i < path.length; i++) {
      const a = path[i - 1], b = path[i];
      function point(t, f, h) {
        return [lerp(lerp(a.s[0], a.n[0], f), lerp(b.s[0], b.n[0], f), t), h,
          lerp(lerp(a.s[1], a.n[1], f), lerp(b.s[1], b.n[1], f), t)];
      }
      const strip = (t, u, f, e, h, color) => g.face([point(t,f,h), point(t,e,h), point(u,e,h), point(u,f,h)], color);
      if (a.bridge) {
        // Low bridge decks preserve the crossing when map tiles are absent.
        strip(0, 1, 0, 1, 0.18, 0x757773);
        for (const t of [0, 0.92]) strip(t, t + 0.08, 0, 1, 0.24, 0xadaca1);
      } else {
        // Keep river water and ripples above y = 0 so they never bleed under
        // depth-write-disabled ground and map tile layers.
        for (let j = 0; j < water.length; j++) strip(0, 1, bands[j], bands[j + 1], 0.06, water[j]);
        for (let j = 0; j < 13; j++) {
          const t = 0.03 + 0.86 * ((i * 37 + j * 73) % 101) / 101;
          const f = 0.03 + 0.93 * ((i * 23 + j * 47) % 103) / 103;
          strip(t, t + 0.04, f, f + 0.003, 0.08, j % 3 === 0 ? 0x78958f : 0x648582);
        }
      }
      for (const f of [0, 1]) {
        const rim = f === 0 ? -0.012 : 1.012;
        const inner = [point(0, f, 0), point(1, f, 0), point(1, f, 0.5), point(0, f, 0.5)];
        const outer = [point(1, rim, 0), point(0, rim, 0), point(0, rim, 0.5), point(1, rim, 0.5)];
        g.face(f === 1 ? inner.reverse() : inner, 0x8f8980);
        g.face(f === 1 ? outer.reverse() : outer, 0x8f8980);
        strip(0, 1, Math.min(f, rim), Math.max(f, rim), 0.5, 0xb8b1a3);
      }
    }
  }

  function building(g, site) {
    const {kind, x, y, w, d, h} = site;
    const {cs, sn} = site;
    const at = (u, v, z) => [x + cs*u - sn*z, v, -y + sn*u + cs*z];
    const face = (points, color) => g.face(points.map(p => at(...p)), color);
    const rect = (w, d, h, u = 0, z = 0) =>
      [[u-w/2,h,z-d/2], [u-w/2,h,z+d/2], [u+w/2,h,z+d/2], [u+w/2,h,z-d/2]];
    function shell(bottom, top, color, roof) {
      for (let i = 0; i < bottom.length; i++) {
        const j = (i + 1) % bottom.length;
        face([bottom[i], bottom[j], top[j], top[i]], color);
      }
      if (roof) face(top, roof);
    }
    function box(w, d, base, top, color, roof = color, u = 0, z = 0) {
      shell(rect(w,d,base,u,z), rect(w,d,top,u,z), color, roof);
    }
    function round(w, d, tiers, sides, color) {
      const ring = ([v, scale]) => Array.from({length: sides}, (_, i) => {
        const t = -2 * Math.PI * i / sides;
        return [w * scale * Math.cos(t) / 2, v, d * scale * Math.sin(t) / 2];
      });
      let prev = ring(tiers[0]);
      for (const tier of tiers.slice(1)) {
        const next = ring(tier);
        shell(prev, next, tier[2] || color, tier === tiers.at(-1) ? color : 0);
        prev = next;
      }
    }
    if (kind === "dome") {
      box(w, d, 0, 24, 0xb3ab99);
      round(42,42,[[22,1],[35,1],[38,1.06,0xd5c9b0],[51,0.99],[55,1.06,0xc6bfab],
        [66,0.93,0x738887],[77,0.70,0x798d88],[86,0.38,0x7e9088],[88,0.21,0x86958d],
        [98,0.21],[102,0.29],[106,0.11,0x768782],[h,0.04]],16,0xb5af9c);
      return;
    }
    if (kind === "tate") {
      box(w,d,0,29,0x927c6b,0x70685d);
      box(w*0.92,d*0.80,29,32,0x737e7e);
      shell(rect(14,14,29),rect(8,8,h),0xa58773,0x756a62);
      box(8.7,8.7,h-4,h,0xb7a591);
      return;
    }
    if (kind === "gherkin") {
      round(w,d,[[0,0.63],[22,0.86],[57,1],[89,.99],[121,.86],[148,.65],[168,.38],[h,.07]],12,0x64868c);
      return;
    }
    if (kind === "wedge" || kind === "taper" || kind === "flared") {
      const rings = kind === "wedge" ? [[0,1,1,0],[h-8,1,.16,-d*.4],[h,.87,.14,-d*.4]]
        : kind === "taper" ? [[0,1,1,0],[48,.93,.94,0],[235,.26,.34,1],[h,.03,.05,2]]
        : [[0,.76,.70,0],[74,.87,.90,0],[130,1,1,0],[h,.89,.97,0]];
      let prev = null;
      for (const [v,s,t,z] of rings) {
        const next = rect(w*s,d*t,v,0,z);
        if (prev) shell(prev,next,kind === "flared" ? 0x879c9b : 0x8da3aa,0xabb8b9);
        prev = next;
      }
      return;
    }
    const brick = 0x99725f, limestone = 0xc5b9a2, glazing = 0x52666c, roof = 0x797d78;
    if (kind === "shed") {
      box(w,d,0,8,0xa49e8f);
      for (let bay = 0; bay < 3; bay++) {
        const z0 = -d/2 + bay*d/3;
        for (let j = 0; j < 6; j++) {
          const eave = i => [8 + (h-8)*Math.sin(i*Math.PI/6), z0+i*d/18];
          const [lo, z] = eave(j), [hi, next] = eave(j+1);
          face([[-w/2,lo,z],[-w/2,hi,next],[w/2,hi,next],[w/2,lo,z]], j%3 === 1 ? 0x99a6a3 : 0x758c8f);
        }
      }
      return;
    }
    if (kind === "station" || kind === "arches") {
      const stone = kind === "station" ? limestone : brick, front = d/2 + 0.06;
      box(w,d,0,h,stone,roof);
      const count = kind === "station" ? 5 : 8, pitch = w/count;
      for (let i = 0; i < count; i++) {
        const u = (i + 0.5)*pitch - w/2, r = pitch*0.38, sill = 0.35, spring = h*0.52;
        const opening = [[u-r,sill,front],[u+r,sill,front]];
        for (let j = 0; j <= 10; j++) {
          const t = Math.PI*j/10, c = Math.cos(t), s = Math.sin(t);
          opening.push([u+r*c,spring+r*s,front]);
          if (j === 10) continue;
          const t1 = Math.PI*(j+1)/10, c1 = Math.cos(t1), s1 = Math.sin(t1);
          face([[u+r*c,spring+r*s,front],[u+(r+.7)*c,spring+(r+.7)*s,front],
            [u+(r+.7)*c1,spring+(r+.7)*s1,front],[u+r*c1,spring+r*s1,front]], j%2 ? 0xbbab92 : 0xcebea5);
        }
        face(opening, glazing);
        if (kind === "station") {
          box(.33, .36, sill, spring+r-.1, limestone, limestone, u, front);
          box(pitch*.78, .36, spring-.24, spring+.24, limestone, limestone, u, front);
        }
      }
      box(w+.4,d+.4,h-.8,h+.2,0xaaa08d);
      if (kind === "station") {
        box(w*.27,d*.85,h,h+2.2,limestone);
        face([[-w*.135,h+2.2,d*.425],[w*.135,h+2.2,d*.425],[0,h+6,d*.425]], limestone);
      }
      return;
    }
    const glass = kind === "glass" || kind === "slate";
    const body = {brick,stone:limestone,glass:0x759299,slate:0x687e86}[kind];
    box(w,d,0,h,body,roof);
    box(w+.4,d+.4,h-.7,h+.35,glass ? 0xa6aaa5 : 0xc3b6a0);
    box(w*.68,d*.72,h+.35,h+2.4,roof);
    const floors = Math.max(2,Math.floor((h-2)/3.7)), bay = glass ? 6 : 4.4;
    // Both long walls face the ride as it leaves one bank and approaches the other.
    for (const sign of [-1,1]) {
      const front = sign*(d/2+.08);
      function panel(left, right, lo, hi, color) {
        const points = [[left,lo,front],[right,lo,front],[right,hi,front],[left,hi,front]];
        face(sign < 0 ? points.reverse() : points,color);
      }
      const bays = Math.max(2,Math.floor(w/bay)), step = w/bays;
      if (glass) {
        for (let floor = 1; floor < floors; floor++) panel(-w/2,w/2,floor*h/floors,floor*h/floors+.40,0xb1b4ab);
        for (let i = 1; i < bays; i++) box(.38,.35,0,h-.7,0x88969a,0x88969a,-w/2+i*step,front);
      } else {
        for (let i = 0; i < bays; i++) {
          const u = -w/2+(i+.5)*step;
          for (let floor = 0; floor < floors; floor++) {
            const base = floor*h/floors;
            panel(u-step*.26,u+step*.26,base+.65,base+h/floors-.67,(i+floor)%7 ? glazing : 0x84908c);
          }
        }
      }
    }
  }

  function build(B, scene, layout, api) {
    const candidates = projectSites(layout, api);
    if (!candidates) return null;
    const data = geometry();
    river(data, layout.geo, api.geoToWorld);
    for (const site of clearSites(candidates, layout, api.laneSamples)) building(data, site);
    const mesh = new B.Mesh("waterloo-bank-scenery", scene), vertices = new B.VertexData();
    vertices.positions = data.positions; vertices.normals = data.normals;
    vertices.colors = data.colors; vertices.indices = data.indices;
    vertices.applyToMesh(mesh);
    const material = new B.StandardMaterial("waterloo-bank-stone-water-glass", scene);
    material.diffuseColor = new B.Color3(1,1,1);
    material.specularColor = new B.Color3(.06,.07,.07);
    mesh.material = material;
    mesh.isPickable = false;
    mesh.freezeWorldMatrix();
    return mesh;
  }

  const api = {build};
  if (typeof module !== "undefined" && module.exports) module.exports = api;
  root.PodsimRideCorridor = api;
})(typeof window !== "undefined" ? window : globalThis);
