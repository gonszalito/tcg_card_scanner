package main

import (
	"image"
	"image/draw"
)

// normalizeImage performs a simple aspect-ratio preserving center-crop and resize
// to a canonical 2.5:3.5 aspect ratio (scaled to 250x350). This provides a stable
// input for perceptual hashing and can later be replaced with a full OpenCV-based
// edge-detection and perspective transform pipeline.
func normalizeImage(src image.Image) image.Image {
	const targetW = 250
	const targetH = 350
	srcBounds := src.Bounds()
	srcW := srcBounds.Dx()
	srcH := srcBounds.Dy()

	if srcW == 0 || srcH == 0 {
		dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
		return dst
	}

	targetRatio := float64(targetW) / float64(targetH)
	srcRatio := float64(srcW) / float64(srcH)

	cropW, cropH := srcW, srcH
	if srcRatio > targetRatio {
		cropW = int(float64(srcH) * targetRatio)
	} else {
		cropH = int(float64(srcW) / targetRatio)
	}

	offsetX := (srcW - cropW) / 2
	offsetY := (srcH - cropH) / 2

	cropRect := image.Rect(
		srcBounds.Min.X+offsetX,
		srcBounds.Min.Y+offsetY,
		srcBounds.Min.X+offsetX+cropW,
		srcBounds.Min.Y+offsetY+cropH,
	)

	cropped := src.(interface {
		SubImage(r image.Rectangle) image.Image
	}).SubImage(cropRect)

	dst := image.NewRGBA(image.Rect(0, 0, targetW, targetH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), cropped, cropped.Bounds(), draw.Over, nil)

	return dst
}

