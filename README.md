# bouguer-g

`bouguer-g` reduces an observed gravity reading to a **Bouguer gravity anomaly**.
Given an observed gravity `gobs`, station elevation `h`, latitude `φ` and
intermediate-layer density `ρ`, it computes the normal gravity `γ`, the
free-air correction, the Bouguer plate correction and the final Bouguer anomaly.

The reduction follows the standard convention

```
Δg_Bouguer = gobs − γ + Δg_FA − Δg_B
```

where

```
γ       = GRS80 normal gravity γ(φ)              (m/s², converted to mGal)
Δg_FA   = 0.3086 · h          (mGal, h in m)    free-air, positive above sea level
Δg_B    = 0.04193 · ρ · h     (mGal, ρ in g/cm³) Bouguer plate, subtracted
```

All gravity quantities are expressed in **mGal** (1 m/s² = 10⁵ mGal). The two
elevation corrections have opposite signs and are both required: the free-air
term compensates for the thinner air column aloft, while the plate term removes
the extra mass of the slab between the station and the reference level.

## What it is not

This is a gravity-reduction kernel, not a navigation or surveying dispatch
product. It does not compute GNSS geometry, geoid heights or WGS84 inverse
problems.

## Install / build

```text
go build ./...
go test ./...
```

## Run (web console)

```text
go run . -http :8080
```

Then open http://localhost:8080 , click **Load example** (loads
`example/hill-800m.json`, a mid-latitude 800 m hill) and press **Compute** to
see `γ`, the free-air and plate corrections and the Bouguer anomaly. The
**Scan h** button sweeps elevation 0→h_to and draws the anomaly profile as an
SVG built from the values returned by `/api/scan` — nothing is hard-coded in
the page.

## Run (batch, reproducible from the example)

```text
go run . compute example/hill-800m.json
```

prints, for the bundled hill:

```text
gamma    : 980620.000 mGal
free-air : 246.880 mGal
plate    : 89.502 mGal
bouguer  : -462.622 mGal
```

A height scan is available with `-scan`:

```text
go run . scan example/hill-800m.json -to 2000 -steps 20
```

## HTTP API

- `POST /api/anom` with `{"gobs", "h", "phi", "rho"}` →
  `{"gamma", "free_air", "plate", "bouguer", "unit"}`.
- `POST /api/scan` with `{"gobs", "phi", "rho", "h_from", "h_to", "steps"}` →
  `{"unit", "points":[{"h","bouguer","free_air","plate"}, ...]}`.

Invalid input (latitude outside ±90°, non-positive density, negative elevation
treated as sea depth, or a missing field) returns HTTP 400 with
`{"error":"<message>"}` so the failure is visible rather than silently wrong.

## Boundary behaviour

- At `h = 0` both corrections vanish and the anomaly equals `gobs − γ`.
- Doubling only `h` doubles both the free-air and plate corrections.
- Doubling only `ρ` doubles the plate correction and leaves the free-air
  correction unchanged.
- Changing only `φ` changes `γ` but not the elevation corrections.

## Terrain correction

The `internal/terrain` package computes a ring-sector terrain correction from a
digital elevation grid. It bilinearly interpolates cell heights, integrates
each angular sector as a finite prism over logarithmic radial rings, and
reports the correction in mGal for a station density in g/cm³. The package also
provides grid coarsening, regional-plane removal, residual relief, radial and
azimuth height profiles, and density estimation from a target correction.

## Project layout

```text
bouguer-g/
  main.go                 # CLI + web wiring
  internal/normal/        # GRS80 normal gravity γ(φ)
  internal/corrections/   # free-air & Bouguer plate corrections
  internal/bouguer/       # anomaly assembly, validation, height scan
  internal/terrain/       # DEM terrain correction and grid analysis
  internal/server/        # HTTP API + web console
  example/                # bundled input files
  web/                    # static console served by Go
```
