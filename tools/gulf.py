# Rasterise Natural Earth land (10m land + minor islands, public domain) over the
# Hauraki Gulf. Inputs: ne_10m_land.geojson and ne_10m_minor_islands.geojson from
# github.com/nvkelso/natural-earth-vector (geojson/).
# usage: python3 -I gulf.py <land.geojson> <minor.geojson>  -> Go source on stdout
import json, sys
W0, E0, S0, N0 = 174.40, 175.75, -37.25, -36.05
DLON, DLAT = 0.01125, 0.009   # ~1 km square cells at 36.6 S
polys = []
for path in sys.argv[1:3]:
    for f in json.load(open(path))["features"]:
        g = f["geometry"]
        parts = g["coordinates"] if g["type"] == "MultiPolygon" else [g["coordinates"]]
        for p in parts:
            ring = p[0]
            xs = [c[0] for c in ring]; ys = [c[1] for c in ring]
            if max(xs) < W0 or min(xs) > E0 or max(ys) < S0 or min(ys) > N0:
                continue
            polys.append(p)
def inside(x, y, ring):
    c = False
    j = len(ring) - 1
    for i in range(len(ring)):
        xi, yi = ring[i]; xj, yj = ring[j]
        if (yi > y) != (yj > y) and x < (xj - xi) * (y - yi) / (yj - yi) + xi:
            c = not c
        j = i
    return c
cols = int(round((E0 - W0) / DLON)); rows = int(round((N0 - S0) / DLAT))
out = []
for r in range(rows):
    lat = N0 - (r + 0.5) * DLAT
    line = ""
    for c in range(cols):
        lon = W0 + (c + 0.5) * DLON
        land = any(inside(lon, lat, p[0]) and not any(inside(lon, lat, h) for h in p[1:]) for p in polys)
        line += "#" if land else "."
    out.append(line)
print("// Code generated from Natural Earth 10m land + minor islands (public domain). DO NOT EDIT.")
print("package main\n")
print(f"// gulfMap covers {W0}E to {E0}E, {N0} to {S0}, one cell = {DLON} deg lon x {DLAT} deg lat.")
print(f"const gulfW0, gulfN0, gulfDLon, gulfDLat = {W0}, {N0}, {DLON}, {DLAT}\n")
print("var gulfMap = []string{")
for l in out:
    print(f'\t"{l}",')
print("}")
