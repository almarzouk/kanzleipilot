package domain

import (
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// EmbedderHashingV1 identifies the deterministic feature-hashing embedder.
// The Python AI service implements the same algorithm (ai/app/embedding.py);
// a shared test vector in both test suites keeps them identical.
const (
	EmbedderHashingV1 = "hashing-v1"
	EmbeddingDims     = 384
)

var umlauts = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss")

// Tokenize lowercases, folds umlauts and splits on anything that is not a letter or digit.
func Tokenize(s string) []string {
	s = umlauts.Replace(strings.ToLower(s))
	f := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	out := f[:0]
	for _, t := range f {
		if len(t) >= 2 {
			out = append(out, t)
		}
	}
	return out
}

func fnv32(s string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}

// HashEmbed maps text to a unit vector: token features (weight 1), 5-char prefixes as a
// light stemmer (weight 0.5) and adjacent token pairs (weight 0.5), signed feature hashing.
func HashEmbed(text string) []float32 {
	v := make([]float64, EmbeddingDims)
	add := func(feature string, w float64) {
		h := fnv32(feature)
		idx := h % EmbeddingDims
		if h>>31 == 1 {
			w = -w
		}
		v[idx] += w
	}
	toks := Tokenize(text)
	for i, t := range toks {
		add("t:"+t, 1)
		if len(t) > 5 {
			add("p:"+t[:5], 0.5)
		}
		if i > 0 {
			add("b:"+toks[i-1]+"_"+t, 0.5)
		}
	}
	var norm float64
	for _, x := range v {
		norm += x * x
	}
	out := make([]float32, EmbeddingDims)
	if norm == 0 {
		return out
	}
	norm = math.Sqrt(norm)
	for i, x := range v {
		out[i] = float32(x / norm)
	}
	return out
}

// ChunkText splits text into chunks of about maxWords words with overlap.
func ChunkText(text string, maxWords, overlap int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	if maxWords <= overlap {
		overlap = 0
	}
	var chunks []string
	for start := 0; start < len(words); start += maxWords - overlap {
		end := min(start+maxWords, len(words))
		chunks = append(chunks, strings.Join(words[start:end], " "))
		if end == len(words) {
			break
		}
	}
	return chunks
}
