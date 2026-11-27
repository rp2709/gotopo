package utils

// ToWGS84 converts a point from Swiss LV95 (EPSG:2056)
// to WGS84 longitude/latitude (EPSG:4326).
func ToWGS84(e, n float64) (lat, lon float64) {
	// Convert to the auxiliary Swiss coordinate system.
	y := (e - 2600000.0) / 1000000.0
	x := (n - 1200000.0) / 1000000.0

	// Longitude in units of 10,000 arc-seconds.
	lon = 2.6779094 +
		4.728982*y +
		0.791484*y*x +
		0.1306*y*x*x -
		0.0436*y*y*y

	// Latitude in units of 10,000 arc-seconds.
	lat = 16.9023892 +
		3.238272*x -
		0.270978*y*y -
		0.002528*x*x -
		0.0447*y*y*x -
		0.0140*x*x*x

	// Convert to decimal degrees.
	lon *= 100.0 / 36.0
	lat *= 100.0 / 36.0
	return lat, lon
}
