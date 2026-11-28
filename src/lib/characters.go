package bible_lib

type BibleCharacter struct {
	Key   string
	Name  string
	Role  string
	Verse string
}

var Characters = []BibleCharacter{
	{"jesus", "Jesus", "The Savior", "John 3:16"},
	{"abraham", "Abraham", "Father of faith", "Genesis 15:6"},
	{"moses", "Moses", "The lawgiver", "Exodus 3:10"},
	{"david", "David", "The shepherd king", "Psalm 23:1"},
	{"peter", "Peter", "The rock", "1 Peter 5:7"},
	{"paul", "Paul", "The missionary", "Philippians 4:13"},
	{"mary", "Mary", "The mother", "Luke 1:46"},
	{"daniel", "Daniel", "The faithful one", "Daniel 6:23"},
	{"esther", "Esther", "The brave queen", "Esther 4:14"},
	{"ruth", "Ruth", "The loyal gleaner", "Ruth 1:16"},
	{"john-baptist", "John the Baptist", "The voice in the wilderness", "Mark 1:6"},
	{"matthew", "Matthew", "The gospel writer", "Matthew 9:9"},
	{"solomon", "Solomon", "The wise king", "1 Kings 3:12"},
	{"noah", "Noah", "The ark builder", "Genesis 6:22"},
	{"joseph", "Joseph", "The faithful dreamer", "Genesis 45:5"},
	{"jonah", "Jonah", "The reluctant prophet", "Jonah 2:9"},
	{"elijah", "Elijah", "The fiery prophet", "1 Kings 18:37"},
	{"deborah", "Deborah", "The judge and prophetess", "Judges 4:4"},
	{"samuel", "Samuel", "The listening prophet", "1 Samuel 3:10"},
	{"mary-magdalene", "Mary Magdalene", "The first witness", "John 20:18"},
}

var CharacterPools = map[Difficulty][]BibleCharacter{
	Easy:   charactersByKeys("jesus", "abraham", "moses", "david", "mary", "daniel", "esther", "ruth", "noah", "joseph", "solomon", "matthew"),
	Medium: charactersByKeys("moses", "david", "peter", "paul", "mary", "daniel", "esther", "ruth", "john-baptist", "matthew", "solomon", "jonah", "deborah", "samuel"),
	Hard:   charactersByKeys("peter", "paul", "daniel", "jesus", "moses", "abraham", "john-baptist", "matthew", "solomon", "noah", "joseph", "jonah", "elijah", "deborah", "samuel", "mary-magdalene"),
}

func charactersByKeys(keys ...string) []BibleCharacter {
	byKey := make(map[string]BibleCharacter, len(Characters))
	for _, character := range Characters {
		byKey[character.Key] = character
	}

	characters := make([]BibleCharacter, 0, len(keys))
	for _, key := range keys {
		if character, ok := byKey[key]; ok {
			characters = append(characters, character)
		}
	}
	return characters
}
