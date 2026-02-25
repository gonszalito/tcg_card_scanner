package main

import (
	"image"
	"image/color"
	"math"
	"math/bits"
)

// computePHash generates a 64-bit perceptual hash for the given image using
// a DCT-based algorithm similar to the classic pHash approach.
func computePHash(img image.Image) uint64 {
	const size = 32
	const block = 8

	gray := resizeToGray(img, size, size)

	values := make([][]float64, size)
	for y := 0; y < size; y++ {
		values[y] = make([]float64, size)
		for x := 0; x < size; x++ {
			r, g, b, _ := gray.At(x, y).RGBA()
			values[y][x] = float64((r + g + b) / 3 >> 8)
		}
	}

	for y := 0; y < size; y++ {
		values[y] = dct1D(values[y])
	}

	for x := 0; x < size; x++ {
		col := make([]float64, size)
		for y := 0; y < size; y++ {
			col[y] = values[y][x]
		}
		col = dct1D(col)
		for y := 0; y < size; y++ {
			values[y][x] = col[y]
		}
	}

	var coeffs []float64
	for y := 0; y < block; y++ {
		for x := 0; x < block; x++ {
			if x == 0 && y == 0 {
				continue
			}
			coeffs = append(coeffs, values[y][x])
		}
	}

	median := median(coeffs)

	var hash uint64
	for i, v := range coeffs {
		if v > median {
			hash |= 1 << uint(63-i)
		}
	}

	return hash
}

func resizeToGray(src image.Image, w, h int) *image.Gray {
	dst := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx := x * src.Bounds().Dx() / w
			sy := y * src.Bounds().Dy() / h
			dst.SetGray(x, y, color.GrayModel.Convert(src.At(sx, sy)).(color.Gray))
		}
	}
	return dst
}

func dct1D(input []float64) []float64 {
	n := len(input)
	output := make([]float64, n)
	for k := 0; k < n; k++ {
		var sum float64
		for i := 0; i < n; i++ {
			sum += input[i] * math.Cos(math.Pi*float64(2*i+1)*float64(k)/(2*float64(n)))
		}
		coef := math.Sqrt(2.0 / float64(n))
		if k == 0 {
			coef = math.Sqrt(1.0 / float64(n))
		}
		output[k] = coef * sum
	}
	return output
}

func median(vals []float64) float64 {
	n := len(vals)
	if n == 0 {
		return 0
	}
	cp := make([]float64, n)
	copy(cp, vals)
	quickSelect(cp, n/2)
	if n%2 == 1 {
		return cp[n/2]
	}
	quickSelect(cp, n/2-1)
	return (cp[n/2] + cp[n/2-1]) / 2
}

func quickSelect(a []float64, k int) {
	lo, hi := 0, len(a)-1
	for lo < hi {
		p := partition(a, lo, hi)
		if p == k {
			return
		} else if k < p {
			hi = p - 1
		} else {
			lo = p + 1
		}
	}
}

func partition(a []float64, lo, hi int) int {
	pivot := a[hi]
	i := lo
	for j := lo; j < hi; j++ {
		if a[j] < pivot {
			a[i], a[j] = a[j], a[i]
			i++
		}
	}
	a[i], a[hi] = a[hi], a[i]
	return i
}

// hammingDistance returns the Hamming distance between two 64-bit hashes.
func hammingDistance(a, b uint64) int {
	return bits.OnesCount64(a ^ b)
}

