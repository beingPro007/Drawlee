package words

import "math/rand"

var wordList = []string{
	"cat", "dog", "house", "tree", "car",
	"sun", "moon", "fish", "bird", "boat",
	"chair", "table", "phone", "clock", "bread",
	"apple", "guitar", "umbrella", "mountain", "river",
}

func Pick() string {
	return wordList[rand.Intn(len(wordList))]
}

func PickMultiple(n int) []string {
	pool := make([]string, len(wordList))
	copy(pool, wordList)

	rand.Shuffle(len(pool), func(i, j int) {
		pool[i], pool[j] = pool[j], pool[i]
	})

	return pool[:n]
}

func GenerateHint(word string, revealed int) string {
	hint := make([]rune, len(word))
	for i := range hint {
		if word[i] == ' ' {
			hint[i] = ' '
		} else if i < revealed {
			hint[i] = rune(word[i])
		} else {
			hint[i] = '_'
		}
	}
	return string(hint)
}