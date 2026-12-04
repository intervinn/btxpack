package layout

import (
	"math"
	"slices"
)

const AtlasMaxSize = 4096

type shelfItem struct {
	index int
	img   Img
}

type shelfFreeRect struct {
	X, Y int
	W, H int
}

func Shelf(imgs []Img) (*Atlas, int, int) {
	if len(imgs) == 0 {
		return &Atlas{Recs: []Rec{}}, 0, 0
	}

	var totalArea int64
	maxDim := 0

	for _, img := range imgs {
		if img.Width <= 0 || img.Height <= 0 ||
			img.Width > AtlasMaxSize || img.Height > AtlasMaxSize {
			return nil, 0, 0
		}

		totalArea += int64(img.Width) * int64(img.Height)
		maxDim = max(maxDim, img.Width, img.Height)
	}

	minSide := max(
		maxDim,
		int(math.Ceil(math.Sqrt(float64(totalArea)))),
	)

	side := 1
	for side < minSide && side < AtlasMaxSize {
		side *= 2
	}

	if side < minSide {
		return nil, 0, 0
	}

	for {
		if recs, ok := packMaxRects(imgs, side); ok {
			return &Atlas{Recs: recs}, side, side
		}

		if side == AtlasMaxSize {
			break
		}

		side *= 2
	}

	return nil, 0, 0
}

func packMaxRects(imgs []Img, side int) ([]Rec, bool) {
	items := make([]shelfItem, len(imgs))

	for i, img := range imgs {
		items[i] = shelfItem{
			index: i,
			img:   img,
		}
	}

	slices.SortStableFunc(items, func(a, b shelfItem) int {
		areaA := a.img.Width * a.img.Height
		areaB := b.img.Width * b.img.Height

		if areaA > areaB {
			return -1
		}
		if areaA < areaB {
			return 1
		}

		maxA := max(a.img.Width, a.img.Height)
		maxB := max(b.img.Width, b.img.Height)

		if maxA > maxB {
			return -1
		}
		if maxA < maxB {
			return 1
		}

		return 0
	})

	recs := make([]Rec, len(imgs))

	free := []shelfFreeRect{
		{X: 0, Y: 0, W: side, H: side},
	}

	for _, item := range items {
		img := item.img

		best := -1
		bestShort := 0
		bestLong := 0
		bestWaste := 0

		for i, fr := range free {
			if img.Width > fr.W || img.Height > fr.H {
				continue
			}

			leftoverW := fr.W - img.Width
			leftoverH := fr.H - img.Height

			shortSide := min(leftoverW, leftoverH)
			longSide := max(leftoverW, leftoverH)
			waste := fr.W*fr.H - img.Width*img.Height

			better := best == -1 ||
				shortSide < bestShort ||
				(shortSide == bestShort && longSide < bestLong) ||
				(shortSide == bestShort && longSide == bestLong &&
					waste < bestWaste)

			if !better && best != -1 &&
				shortSide == bestShort &&
				longSide == bestLong &&
				waste == bestWaste {
				old := free[best]
				better = fr.Y < old.Y ||
					(fr.Y == old.Y && fr.X < old.X)
			}

			if better {
				best = i
				bestShort = shortSide
				bestLong = longSide
				bestWaste = waste
			}
		}

		if best == -1 {
			return nil, false
		}

		fr := free[best]

		used := shelfFreeRect{
			X: fr.X,
			Y: fr.Y,
			W: img.Width,
			H: img.Height,
		}

		recs[item.index] = Rec{
			Name: img.Name,
			W:    img.Width,
			H:    img.Height,
			X:    used.X,
			Y:    used.Y,
		}

		free = splitFreeRects(free, used)
	}

	return recs, true
}

func splitFreeRects(
	free []shelfFreeRect,
	used shelfFreeRect,
) []shelfFreeRect {
	result := make([]shelfFreeRect, 0, len(free)*2)

	for _, fr := range free {
		if used.X >= fr.X+fr.W ||
			used.X+used.W <= fr.X ||
			used.Y >= fr.Y+fr.H ||
			used.Y+used.H <= fr.Y {
			result = append(result, fr)
			continue
		}

		if used.Y > fr.Y && used.Y < fr.Y+fr.H {
			result = append(result, shelfFreeRect{
				X: fr.X,
				Y: fr.Y,
				W: fr.W,
				H: used.Y - fr.Y,
			})
		}

		if used.Y+used.H < fr.Y+fr.H {
			result = append(result, shelfFreeRect{
				X: fr.X,
				Y: used.Y + used.H,
				W: fr.W,
				H: fr.Y + fr.H - (used.Y + used.H),
			})
		}

		if used.X > fr.X && used.X < fr.X+fr.W {
			result = append(result, shelfFreeRect{
				X: fr.X,
				Y: fr.Y,
				W: used.X - fr.X,
				H: fr.H,
			})
		}

		if used.X+used.W < fr.X+fr.W {
			result = append(result, shelfFreeRect{
				X: used.X + used.W,
				Y: fr.Y,
				W: fr.X + fr.W - (used.X + used.W),
				H: fr.H,
			})
		}
	}

	return pruneFreeRects(result)
}

func pruneFreeRects(free []shelfFreeRect) []shelfFreeRect {
	for i := 0; i < len(free); i++ {
		for j := i + 1; j < len(free); {
			if containsFreeRect(free[i], free[j]) {
				free = slices.Delete(free, j, j+1)
				continue
			}

			if containsFreeRect(free[j], free[i]) {
				free = slices.Delete(free, i, i+1)
				i--
				break
			}

			j++
		}
	}

	return free
}

func containsFreeRect(a, b shelfFreeRect) bool {
	return a.X <= b.X &&
		a.Y <= b.Y &&
		a.X+a.W >= b.X+b.W &&
		a.Y+a.H >= b.Y+b.H
}
