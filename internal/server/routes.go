package server

// routes.go documents, in one place, the wire contract of the Bouguer API so
// that the web console and any other client share the exact field names.
//
// POST /api/anom
//
//	request:  {"gobs": <mGal>, "h": <m>, "phi": <deg>, "rho": <g/cm^3>}
//	response: {"gamma": <mGal>, "free_air": <mGal>, "plate": <mGal>,
//	           "bouguer": <mGal>, "unit": "mGal"}
//
// POST /api/scan
//
//	request:  {"gobs": <mGal>, "phi": <deg>, "rho": <g/cm^3>,
//	           "h_from": <m>, "h_to": <m>, "steps": <int>}
//	response: {"unit": "mGal", "points": [{"h": <m>, "bouguer": <mGal>,
//	           "free_air": <mGal>, "plate": <mGal>}, ...]}
//
// On any validation failure either endpoint returns 400 with
// {"error": "<human-readable message>"}.
//
// The route path constants themselves live in server.go (RouteAnom, RouteScan,
// RouteExample, RouteRoot) so the mux registration and these docs stay aligned.
