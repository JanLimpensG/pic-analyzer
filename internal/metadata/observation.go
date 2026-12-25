// Package metadata reads photographic metadata without changing image files.
package metadata

// RatingState distinguishes a known rating from absent or unusable metadata.
type RatingState string

const (
	// RatingUnrated is the zero value and means missing or verified zero metadata.
	RatingUnrated RatingState = ""
	// RatingRated means Stars contains a verified whole-star rating.
	RatingRated RatingState = "rated"
	// RatingInvalid means a rating was present but could not be interpreted reliably.
	RatingInvalid RatingState = "invalid"
)

// Rating records either one through five stars, an unrated image, or invalid metadata.
type Rating struct {
	State RatingState
	Stars int
}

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
	Rating           Rating   // Embedded rating state and, when rated, exact star count.
}
