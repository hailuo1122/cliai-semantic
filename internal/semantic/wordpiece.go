package semantic

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

// WordPieceTokenizer implements a pure-Go BERT WordPiece tokenizer compatible
// with BAAI/bge-small-zh-v1.5 and standard HuggingFace BERT vocab.txt files.
type WordPieceTokenizer struct {
	vocab   map[string]int64
	unkID   int64
	clsID   int64
	sepID   int64
	padID   int64
	maxLen  int
	maxWord int
}

// LoadWordPieceVocab loads a standard line-delimited vocab.txt file.
func LoadWordPieceVocab(path string, maxLen int) (*WordPieceTokenizer, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if maxLen <= 0 {
		maxLen = 128
	}
	vocab := make(map[string]int64, 32000)
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var id int64
	for scanner.Scan() {
		tok := strings.TrimRight(scanner.Text(), "\r\n")
		if tok != "" {
			vocab[tok] = id
		}
		id++
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read vocab: %w", err)
	}
	if len(vocab) == 0 {
		return nil, fmt.Errorf("vocab file is empty: %s", path)
	}

	tok := &WordPieceTokenizer{
		vocab:   vocab,
		unkID:   lookupOrDefault(vocab, "[UNK]", 100),
		clsID:   lookupOrDefault(vocab, "[CLS]", 101),
		sepID:   lookupOrDefault(vocab, "[SEP]", 102),
		padID:   lookupOrDefault(vocab, "[PAD]", 0),
		maxLen:  maxLen,
		maxWord: 100,
	}
	return tok, nil
}

func lookupOrDefault(vocab map[string]int64, key string, fallback int64) int64 {
	if v, ok := vocab[key]; ok {
		return v
	}
	return fallback
}

// Encode converts text into input_ids, attention_mask, and token_type_ids
// suitable for BERT/BGE ONNX inference.
func (t *WordPieceTokenizer) Encode(text string) (inputIDs []int64, attentionMask []int64, tokenTypeIDs []int64) {
	basicTokens := basicTokenize(text)
	ids := make([]int64, 0, min(t.maxLen, len(basicTokens)+2))
	ids = append(ids, t.clsID)

	for _, word := range basicTokens {
		if len(ids) >= t.maxLen-1 {
			break
		}
		subIDs := t.wordPiece(word)
		for _, id := range subIDs {
			if len(ids) >= t.maxLen-1 {
				break
			}
			ids = append(ids, id)
		}
	}
	ids = append(ids, t.sepID)

	n := len(ids)
	mask := make([]int64, n)
	types := make([]int64, n)
	for i := 0; i < n; i++ {
		mask[i] = 1
	}
	return ids, mask, types
}

func (t *WordPieceTokenizer) wordPiece(word string) []int64 {
	runes := []rune(word)
	if len(runes) == 0 {
		return nil
	}
	if len(runes) > t.maxWord {
		return []int64{t.unkID}
	}

	var result []int64
	start := 0
	for start < len(runes) {
		end := len(runes)
		var matchedID int64
		matched := false
		for start < end {
			sub := string(runes[start:end])
			if start > 0 {
				sub = "##" + sub
			}
			if id, ok := t.vocab[sub]; ok {
				matchedID = id
				matched = true
				break
			}
			end--
		}
		if !matched {
			return []int64{t.unkID}
		}
		result = append(result, matchedID)
		start = end
	}
	return result
}

func basicTokenize(text string) []string {
	var b strings.Builder
	b.Grow(len(text) * 2)
	for _, r := range strings.ToLower(strings.TrimSpace(text)) {
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			continue
		}
		if isCJKChar(r) || unicode.IsPunct(r) || unicode.IsSymbol(r) {
			b.WriteByte(' ')
			b.WriteRune(r)
			b.WriteByte(' ')
		} else if unicode.IsSpace(r) {
			b.WriteByte(' ')
		} else {
			b.WriteRune(r)
		}
	}
	return strings.Fields(b.String())
}

func isCJKChar(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) ||
		(r >= 0x3400 && r <= 0x4DBF) ||
		(r >= 0x20000 && r <= 0x2A6DF) ||
		(r >= 0xF900 && r <= 0xFAFF)
}
