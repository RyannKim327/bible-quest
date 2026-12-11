package bible_lib

// CrosswordSize is the square grid size used for each difficulty.
var CrosswordSize = map[Difficulty]int{
	Easy:   9,
	Medium: 11,
	Hard:   15,
}

// CrosswordClue links the answer in the grid to the clue shown to the player.
//
// Answers are written the way they read in the grid: uppercase letters only,
// with an underscore marking a space between words (for example "I_AM").
type CrosswordClue struct {
	Answer    string
	Clue      string
	Reference string
}

// CrosswordPuzzle describes one crossword. Grid cells are either:
//
//	""  a blocked square that is never editable
//	"_" a space divider inside a multi-word answer (shown, but not typed)
//	"A" a single answer letter that the player must type
//
// Grids are square and their size is chosen by difficulty.
type CrosswordPuzzle struct {
	ID         string
	Difficulty Difficulty
	Size       int
	Title      string
	Reference  string
	Grid       [][]string
	Clues      []CrosswordClue
}

var CrosswordPuzzles = []CrosswordPuzzle{
	{
		ID:         "in-the-beginning",
		Difficulty: Easy,
		Size:       CrosswordSize[Easy],
		Title:      "In the Beginning",
		Reference:  "Genesis 1:1",
		Grid: [][]string{
			{"", "", "", "", "B", "R", "E", "A", "D"},
			{"", "D", "O", "V", "E", "", "", "", ""},
			{"", "", "", "", "G", "O", "D", "", ""},
			{"", "", "E", "L", "I", "", "", "", ""},
			{"", "", "", "", "N", "O", "A", "H", ""},
			{"", "", "S", "I", "N", "", "", "", ""},
			{"", "", "", "", "I", "S", "A", "A", "C"},
			{"", "Z", "I", "O", "N", "", "", "", ""},
			{"", "", "", "", "G", "R", "A", "C", "E"},
		},
		Clues: []CrosswordClue{
			{Answer: "BREAD", Clue: "Jesus called Himself the ___ of life.", Reference: "John 6:35"},
			{Answer: "DOVE", Clue: "Bird that returned to Noah with an olive leaf.", Reference: "Genesis 8:11"},
			{Answer: "GOD", Clue: "The Creator who spoke the world into being.", Reference: "Genesis 1:1"},
			{Answer: "ELI", Clue: "Priest who raised the boy Samuel.", Reference: "1 Samuel 3:1"},
			{Answer: "NOAH", Clue: "Builder of the ark.", Reference: "Genesis 6:14"},
			{Answer: "SIN", Clue: "Missing the mark; what separates us from God.", Reference: "Romans 3:23"},
			{Answer: "ISAAC", Clue: "Son promised to Abraham and Sarah.", Reference: "Genesis 21:3"},
			{Answer: "ZION", Clue: "God's holy hill; another name for Jerusalem.", Reference: "Psalm 2:6"},
			{Answer: "GRACE", Clue: "Unearned favor from God.", Reference: "Ephesians 2:8"},
			{Answer: "BEGINNING", Clue: "First word of the Bible: \"In the ___, God created...\"", Reference: "Genesis 1:1"},
		},
	},
	{
		ID:         "twelve-followers",
		Difficulty: Easy,
		Size:       CrosswordSize[Easy],
		Title:      "The Twelve Followers",
		Reference:  "Matthew 10:1",
		Grid: [][]string{
			{"", "", "", "", "D", "A", "V", "I", "D"},
			{"", "", "E", "L", "I", "", "", "", ""},
			{"", "", "", "", "S", "I", "N", "", ""},
			{"I", "S", "A", "A", "C", "", "", "", ""},
			{"", "", "", "", "I", "N", "N", "", ""},
			{"", "S", "H", "I", "P", "", "", "", ""},
			{"", "", "", "", "L", "A", "M", "B", ""},
			{"", "D", "O", "V", "E", "", "", "", ""},
			{"", "", "", "", "S", "O", "N", "G", ""},
		},
		Clues: []CrosswordClue{
			{Answer: "DAVID", Clue: "Shepherd boy who became king.", Reference: "1 Samuel 16:13"},
			{Answer: "ELI", Clue: "Priest who raised the boy Samuel.", Reference: "1 Samuel 3:1"},
			{Answer: "SIN", Clue: "Missing the mark; what separates us from God.", Reference: "Romans 3:23"},
			{Answer: "ISAAC", Clue: "Son promised to Abraham and Sarah.", Reference: "Genesis 21:3"},
			{Answer: "INN", Clue: "There was no room for Mary and Joseph at the ___.", Reference: "Luke 2:7"},
			{Answer: "SHIP", Clue: "Paul sailed on one toward Rome.", Reference: "Acts 27:1"},
			{Answer: "LAMB", Clue: "Jesus is called the ___ of God.", Reference: "John 1:29"},
			{Answer: "DOVE", Clue: "Bird that returned to Noah with an olive leaf.", Reference: "Genesis 8:11"},
			{Answer: "SONG", Clue: "The book of Psalms is a collection of ___.", Reference: "Psalm 1:1"},
			{Answer: "DISCIPLES", Clue: "Followers of Jesus; He chose twelve of them.", Reference: "Matthew 10:1"},
		},
	},
	{
		ID:         "greatest-commandment",
		Difficulty: Medium,
		Size:       CrosswordSize[Medium],
		Title:      "The Greatest Commandment",
		Reference:  "Matthew 22:37-39",
		Grid: [][]string{
			{"", "", "", "", "", "C", "R", "O", "S", "S", ""},
			{"", "", "", "T", "W", "O", "", "", "", "", ""},
			{"", "", "", "", "", "M", "O", "S", "E", "S", ""},
			{"", "", "A", "D", "A", "M", "", "", "", "", ""},
			{"", "", "", "", "", "A", "R", "K", "", "", ""},
			{"", "", "Z", "I", "O", "N", "", "", "", "", ""},
			{"", "", "", "", "", "D", "A", "V", "I", "D", ""},
			{"", "S", "O", "D", "O", "M", "", "", "", "", ""},
			{"", "", "", "", "", "E", "L", "I", "J", "A", "H"},
			{"C", "A", "N", "A", "A", "N", "", "", "", "", ""},
			{"", "", "", "", "", "T", "R", "U", "T", "H", ""},
		},
		Clues: []CrosswordClue{
			{Answer: "CROSS", Clue: "Where Jesus gave His life for us.", Reference: "Luke 23:33"},
			{Answer: "TWO", Clue: "How many of each animal entered the ark?", Reference: "Genesis 6:19"},
			{Answer: "MOSES", Clue: "Leader who parted the Red Sea.", Reference: "Exodus 14:21"},
			{Answer: "ADAM", Clue: "The first man.", Reference: "Genesis 2:7"},
			{Answer: "ARK", Clue: "Noah's floating rescue vessel.", Reference: "Genesis 6:14"},
			{Answer: "ZION", Clue: "God's holy hill; another name for Jerusalem.", Reference: "Psalm 2:6"},
			{Answer: "DAVID", Clue: "Shepherd boy who became king.", Reference: "1 Samuel 16:13"},
			{Answer: "SODOM", Clue: "City destroyed with Gomorrah.", Reference: "Genesis 19:24"},
			{Answer: "ELIJAH", Clue: "Prophet taken to heaven in a whirlwind.", Reference: "2 Kings 2:11"},
			{Answer: "CANAAN", Clue: "Land promised to Abraham's descendants.", Reference: "Genesis 12:7"},
			{Answer: "TRUTH", Clue: "Jesus said, \"I am the way, the ___ and the life.\"", Reference: "John 14:6"},
			{Answer: "COMMANDMENT", Clue: "Jesus called love the greatest ___.", Reference: "Matthew 22:37-39"},
		},
	},
	{
		ID:         "day-of-pentecost",
		Difficulty: Medium,
		Size:       CrosswordSize[Medium],
		Title:      "The Day of Pentecost",
		Reference:  "Acts 2:1-4",
		Grid: [][]string{
			{"", "", "", "", "", "P", "S", "A", "L", "M", ""},
			{"", "", "D", "O", "V", "E", "", "", "", "", ""},
			{"", "", "", "", "", "N", "O", "A", "H", "", ""},
			{"", "L", "I", "G", "H", "T", "", "", "", "", ""},
			{"", "", "", "", "", "E", "L", "I", "J", "A", "H"},
			{"", "I", "S", "A", "A", "C", "", "", "", "", ""},
			{"", "", "", "", "", "O", "M", "E", "G", "A", ""},
			{"", "J", "E", "S", "U", "S", "", "", "", "", ""},
			{"", "", "", "", "", "T", "R", "U", "T", "H", ""},
			{"", "", "", "", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "", "", "", ""},
		},
		Clues: []CrosswordClue{
			{Answer: "PSALM", Clue: "The book of ___ is a collection of songs.", Reference: "Psalm 1:1"},
			{Answer: "DOVE", Clue: "Bird that returned to Noah with an olive leaf.", Reference: "Genesis 8:11"},
			{Answer: "NOAH", Clue: "Builder of the ark.", Reference: "Genesis 6:14"},
			{Answer: "LIGHT", Clue: "Jesus said, \"I am the ___ of the world.\"", Reference: "John 8:12"},
			{Answer: "ELIJAH", Clue: "Prophet taken to heaven in a whirlwind.", Reference: "2 Kings 2:11"},
			{Answer: "ISAAC", Clue: "Son promised to Abraham and Sarah.", Reference: "Genesis 21:3"},
			{Answer: "OMEGA", Clue: "Jesus is the Alpha and the ___.", Reference: "Revelation 22:13"},
			{Answer: "JESUS", Clue: "The Son of God and Savior.", Reference: "Philippians 2:9"},
			{Answer: "TRUTH", Clue: "Jesus said, \"I am the way, the ___ and the life.\"", Reference: "John 14:6"},
			{Answer: "PENTECOST", Clue: "The day the Holy Spirit filled the disciples.", Reference: "Acts 2:1-4"},
		},
	},
	{
		ID:         "on-the-mountain",
		Difficulty: Hard,
		Size:       CrosswordSize[Hard],
		Title:      "The Transfiguration",
		Reference:  "Matthew 17:1-2",
		Grid: [][]string{
			{"", "", "", "", "", "", "", "T", "E", "M", "P", "L", "E", "", ""},
			{"", "", "", "A", "L", "T", "A", "R", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "A", "P", "O", "S", "T", "L", "E", ""},
			{"", "", "J", "O", "R", "D", "A", "N", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "S", "A", "M", "S", "O", "N", "", ""},
			{"", "", "", "", "L", "E", "A", "F", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "I", "S", "A", "I", "A", "H", "", ""},
			{"", "", "", "", "S", "O", "N", "G", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "U", "R", "I", "A", "H", "", "", ""},
			{"", "", "", "P", "E", "T", "E", "R", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "A", "B", "R", "A", "H", "A", "M", ""},
			{"", "P", "R", "O", "P", "H", "E", "T", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "I", "_", "A", "M", "", "", "", ""},
			{"", "J", "E", "R", "I", "C", "H", "O", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "N", "A", "Z", "A", "R", "E", "T", "H"},
		},
		Clues: []CrosswordClue{
			{Answer: "TEMPLE", Clue: "Solomon built the first one in Jerusalem.", Reference: "1 Kings 6:1"},
			{Answer: "ALTAR", Clue: "Place where sacrifices were offered.", Reference: "Genesis 8:20"},
			{Answer: "APOSTLE", Clue: "One of the twelve chosen by Jesus.", Reference: "Mark 3:14"},
			{Answer: "JORDAN", Clue: "River where Jesus was baptized.", Reference: "Matthew 3:13"},
			{Answer: "SAMSON", Clue: "Judge whose strength was in his hair.", Reference: "Judges 16:17"},
			{Answer: "LEAF", Clue: "The dove returned with an olive ___.", Reference: "Genesis 8:11"},
			{Answer: "ISAIAH", Clue: "Prophet who saw the Lord seated on a throne.", Reference: "Isaiah 6:1"},
			{Answer: "SONG", Clue: "The book of Psalms is a collection of ___.", Reference: "Psalm 1:1"},
			{Answer: "URIAH", Clue: "Bathsheba's husband, sent to the front lines.", Reference: "2 Samuel 11:15"},
			{Answer: "PETER", Clue: "Disciple who walked on water toward Jesus.", Reference: "Matthew 14:29"},
			{Answer: "ABRAHAM", Clue: "Father of many nations.", Reference: "Genesis 17:5"},
			{Answer: "PROPHET", Clue: "A person who speaks God's message.", Reference: "Deuteronomy 18:18"},
			{Answer: "IAM", Clue: "God's name to Moses: \"___ that I am.\" (Reads as I AM.)", Reference: "Exodus 3:14"},
			{Answer: "JERICHO", Clue: "City whose walls fell after Israel marched around it.", Reference: "Joshua 6:20"},
			{Answer: "NAZARETH", Clue: "Hometown of Jesus.", Reference: "Luke 1:26"},
			{Answer: "TRANSFIGURATION", Clue: "The moment Jesus' face shone like the sun on the mountain.", Reference: "Matthew 17:1-2"},
		},
	},
	{
		ID:         "the-resurrection",
		Difficulty: Hard,
		Size:       CrosswordSize[Hard],
		Title:      "The Resurrection",
		Reference:  "Matthew 28:5-6",
		Grid: [][]string{
			{"", "", "", "P", "E", "T", "E", "R", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "E", "M", "M", "A", "U", "S", "", ""},
			{"", "", "", "J", "E", "S", "U", "S", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "U", "R", "I", "A", "H", "", "", ""},
			{"", "", "E", "S", "T", "H", "E", "R", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "R", "E", "B", "E", "K", "A", "H", ""},
			{"", "", "", "G", "R", "A", "C", "E", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "C", "A", "N", "A", "A", "N", "", ""},
			{"", "P", "R", "O", "P", "H", "E", "T", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "I", "S", "A", "I", "A", "H", "", ""},
			{"", "J", "E", "R", "I", "C", "H", "O", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "N", "A", "Z", "A", "R", "E", "T", "H"},
			{"", "", "", "", "", "", "", "", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "", "", "", "", "", "", "", ""},
			{"", "", "", "", "", "", "", "", "", "", "", "", "", "", ""},
		},
		Clues: []CrosswordClue{
			{Answer: "PETER", Clue: "Disciple who walked on water toward Jesus.", Reference: "Matthew 14:29"},
			{Answer: "EMMAUS", Clue: "Village where the risen Jesus walked with two disciples.", Reference: "Luke 24:13"},
			{Answer: "JESUS", Clue: "The Son of God, risen from the dead.", Reference: "1 Corinthians 15:3-4"},
			{Answer: "URIAH", Clue: "Bathsheba's husband, sent to the front lines.", Reference: "2 Samuel 11:15"},
			{Answer: "ESTHER", Clue: "Queen who saved the Jews in Persia.", Reference: "Esther 4:14"},
			{Answer: "REBEKAH", Clue: "Isaac's wife, who watered the camels.", Reference: "Genesis 24:67"},
			{Answer: "GRACE", Clue: "Unearned favor from God.", Reference: "Ephesians 2:8"},
			{Answer: "CANAAN", Clue: "Land promised to Abraham's descendants.", Reference: "Genesis 12:7"},
			{Answer: "PROPHET", Clue: "A person who speaks God's message.", Reference: "Deuteronomy 18:18"},
			{Answer: "ISAIAH", Clue: "Prophet who saw the Lord seated on a throne.", Reference: "Isaiah 6:1"},
			{Answer: "JERICHO", Clue: "City whose walls fell after Israel marched around it.", Reference: "Joshua 6:20"},
			{Answer: "NAZARETH", Clue: "Hometown of Jesus.", Reference: "Luke 1:26"},
			{Answer: "RESURRECTION", Clue: "Christ rose on the third day.", Reference: "Matthew 28:5-6"},
		},
	},
}
