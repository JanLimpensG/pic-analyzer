// Package metadata reads photographic metadata without changing image files.
package metadata

// Observation represents one readable image. Nil numeric values and an
// empty capture month indicate missing or unusable metadata.
type Observation struct {
	Path             string   // Absolute path to the image.
	Format           string   // Supported RAW type or JPEG.
	Manufacturer     string   // Camera manufacturer, if recorded.
	Camera           string   // Camera model, if recorded.
	LensManufacturer string   // Lens manufacturer, if recorded independently of the camera.
	Lens             string   // Lens model, if recorded.
	Aperture         *float64 // Recorded f-number.
	FocalLength      *float64 // Recorded focal length in millimeters.
	ISO              *float64 // Recorded ISO sensitivity.
	ShutterSpeed     *float64 // Recorded exposure time in seconds.
	CaptureMonth     string   // Recorded calendar month in YYYY-MM form.
}
