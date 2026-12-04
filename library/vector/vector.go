package vector

import (
	"encoding/binary"
	stderrors "errors"
	"math"
)

const ProfileDecay float32 = 0.9

var ErrInvalidLength = stderrors.New("invalid vector byte length")

func norm(v []float32) float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	return float32(math.Sqrt(sum))
}

func Normalize(v []float32) []float32 {
	n := norm(v)
	out := make([]float32, len(v))
	if n == 0 {
		return out
	}
	for i, x := range v {
		out[i] = x / n
	}
	return out
}

func Dot(a, b []float32) float32 {
	var sum float32
	for i := range min(len(a), len(b)) {
		sum += a[i] * b[i]
	}
	return sum
}

func Cosine(a, b []float32) float32 {
	na, nb := norm(a), norm(b)
	if na == 0 || nb == 0 {
		return 0
	}
	return Dot(a, b) / (na * nb)
}

func Blend(profile, item []float32, weight float32) []float32 {
	if len(item) == 0 || (len(profile) > 0 && len(profile) != len(item)) {
		return profile
	}
	if len(profile) == 0 {
		if weight <= 0 {
			return nil
		}
		profile = make([]float32, len(item))
	}
	mixed := make([]float32, len(item))
	for i := range mixed {
		mixed[i] = ProfileDecay*profile[i] + weight*item[i]
	}
	if norm(mixed) == 0 {
		return profile
	}
	return Normalize(mixed)
}

func MMR(query []float32, vectors [][]float32, k int, lambda float32) []int {
	n := len(vectors)
	if k > n {
		k = n
	}
	selected := make([]int, 0, k)
	used := make([]bool, n)
	for len(selected) < k {
		best, bestScore := -1, float32(math.Inf(-1))
		for i := range n {
			if used[i] {
				continue
			}
			var redundancy float32
			for _, j := range selected {
				redundancy = max(redundancy, Dot(vectors[i], vectors[j]))
			}
			score := lambda*Dot(query, vectors[i]) - (1-lambda)*redundancy
			if score > bestScore {
				best, bestScore = i, score
			}
		}
		used[best] = true
		selected = append(selected, best)
	}
	return selected
}

func Encode(v []float32) []byte {
	buf := make([]byte, len(v)*4)
	for i, x := range v {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(x))
	}
	return buf
}

func Decode(b []byte) ([]float32, error) {
	if len(b)%4 != 0 {
		return nil, ErrInvalidLength
	}
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:]))
	}
	return v, nil
}
