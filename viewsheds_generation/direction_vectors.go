package viewsheds_generation

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"

	"github.com/jackc/pgx/v5/pgtype"
)

type vector3 struct {
	x, y, z float64
}

// sphericalToVector3 converts spherical angles into a Cartesian vector.
// Both angles are measured in radians.
func sphericalToVector3(azimuth, zenithAngle float64) vector3 {
	return vector3{
		x: math.Sin(zenithAngle) * math.Cos(azimuth),
		y: math.Sin(zenithAngle) * math.Sin(azimuth),
		z: math.Cos(zenithAngle),
	}
}

// writeDirections prints list of coma separated triples.
func writeDirections(w io.Writer, directions []vector3) error {
	writer := bufio.NewWriter(w)
	print('[')
	for _, v := range directions {
		if _, err := fmt.Fprintf(
			writer, "(%.17g,%.17g,%.17g),", v.x, v.y, v.z,
		); err != nil {
			return err
		}
	}
	print(']')

	return writer.Flush()
}

func VisualizeViewshed(
	filename string,
	bits pgtype.Bits,
	size int,
	method PackingMethod,
	useMask bool,
	sunAzimuth float64,
	sunZenith float64,
	showSun bool,
) error {
	// Validate input.
	if !bits.Valid {
		return fmt.Errorf("viewshed bit string is NULL")
	}

	if bits.Len <= 0 {
		return fmt.Errorf("viewshed bit string must contain at least one bit")
	}

	if size == 0 {
		return fmt.Errorf("image size must be greater than zero")
	}

	if len(method.Directions()) != int(bits.Len) {
		return fmt.Errorf(
			"direction count mismatch: expected %d, got %d",
			bits.Len,
			len(method.Directions()),
		)
	}

	// Create a square image. The viewshed itself is grayscale; the sun, when
	// requested, is drawn in colour.
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	center := float64(size-1) / 2
	radius := float64(size) / 2

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {

			// Map the pixel onto the projected hemisphere.
			// Image Y increases downwards, hence the inverted Y coordinate.
			px := (float64(x) - center) / radius
			py := (center - float64(y)) / radius

			// Pixels outside the hemisphere remain black.
			radiusSquared := px*px + py*py
			if radiusSquared > 1 {
				img.Set(x, y, color.Black)
				continue
			}

			// Orthographic projection onto the upper unit hemisphere.
			pz := math.Sqrt(1 - radiusSquared)

			// Spherical coordinates of the pixel. The packing method's
			// "zenith" coordinate is the angle above the horizon (as used
			// by its direction generators), hence asin rather than acos.
			azimuth := math.Atan2(py, px)
			zenith := math.Asin(pz)

			var obstruction float64
			if useMask {
				obstruction = maskObstruction(bits, method, azimuth, zenith)
			} else {
				obstruction = method.Interpolate(bits, azimuth, zenith)
				if math.IsNaN(obstruction) || math.IsInf(obstruction, 0) {
					continue
				}
				obstruction = math.Max(0, math.Min(1, obstruction))
			}

			// Keep the original colour scale: 240 for unobstructed, 128
			// for fully obstructed, smoothly blended in between.
			gray := uint8(math.Round(240 - 112*obstruction))
			img.Set(x, y, color.Gray{Y: gray})
		}
	}

	if showSun {
		drawSun(img, center, radius, sunAzimuth, sunZenith, size)
	}

	// Encode and save as PNG.
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("create image file: %w", err)
	}

	if err := png.Encode(file, img); err != nil {
		_ = file.Close()
		return fmt.Errorf("encode PNG: %w", err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close image file: %w", err)
	}

	return nil
}

// maskObstruction reads the single bit selected by method.Mask at the given
// spherical coordinates, returning the raw (uninterpolated) obstruction value.
func maskObstruction(bits pgtype.Bits, method PackingMethod, azimuth, zenith float64) float64 {
	mask := method.Mask(azimuth, zenith)
	for i, b := range mask.Bytes {
		if i >= len(bits.Bytes) {
			break
		}
		if b&bits.Bytes[i] != 0 {
			return 1
		}
	}
	return 0
}

// drawSun projects the sun onto the hemisphere and paints a yellow marker.
// The zenith coordinate is measured above the horizon, as in the packing
// method, so the zenith angle passed to sphericalToVector3 is complementary.
func drawSun(img *image.RGBA, center, radius, azimuth, zenith float64, size int) {
	if zenith < 0 {
		return // Sun below the horizon.
	}

	direction := sphericalToVector3(azimuth, math.Pi/2-zenith)
	sx := center + direction.x*radius
	sy := center - direction.y*radius

	markerRadius := math.Max(3, float64(size)/80)
	for y := max(0, int(sy-markerRadius)); y <= min(size-1, int(sy+markerRadius)); y++ {
		for x := max(0, int(sx-markerRadius)); x <= min(size-1, int(sx+markerRadius)); x++ {
			dx := float64(x) - sx
			dy := float64(y) - sy
			if dx*dx+dy*dy <= markerRadius*markerRadius {
				img.SetRGBA(x, y, color.RGBA{R: 255, G: 224, B: 64, A: 255})
			}
		}
	}
}
