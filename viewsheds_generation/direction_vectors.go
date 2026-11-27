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

	// Create a square grayscale image.
	img := image.NewGray(image.Rect(0, 0, int(size), int(size)))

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
				continue
			}

			// Orthographic projection onto the upper unit hemisphere.
			pz := math.Sqrt(1 - radiusSquared)

			// Spherical coordinates of the pixel. The packing method's
			// "zenith" coordinate is the angle above the horizon (as used
			// by its direction generators), hence asin rather than acos.
			azimuth := math.Atan2(py, px)
			zenith := math.Asin(pz)

			obstruction := method.Interpolate(bits, azimuth, zenith)
			if math.IsNaN(obstruction) || math.IsInf(obstruction, 0) {
				continue
			}
			obstruction = math.Max(0, math.Min(1, obstruction))

			// Keep the original colour scale: 240 for unobstructed, 128
			// for fully obstructed, smoothly blended in between.
			gray := uint8(math.Round(240 - 112*obstruction))
			img.SetGray(x, y, color.Gray{Y: gray})
		}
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
