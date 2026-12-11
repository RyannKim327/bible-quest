package bible_lib

// WordHuntSize is the square grid size used for each difficulty.
var WordHuntSize = map[Difficulty]int{
	Easy:   8,
	Medium: 10,
	Hard:   12,
}

// WordHuntWord links a hidden answer in the grid to the clue shown to the player.
//
// Answers use uppercase letters only. Spaces are written as underscores in the
// data (for example "BURNING_BUSH") but are matched as letters in the grid.
type WordHuntWord struct {
	Answer    string
	Clue      string
	Reference string
}

// WordHuntPuzzle describes one word-search round. Grid cells are single
// uppercase letters. Some letter sequences spell the answers; the rest are
// filler letters.
type WordHuntPuzzle struct {
	ID         string
	Difficulty Difficulty
	Size       int
	Title      string
	Grid       [][]string
	Words      []WordHuntWord
}

var WordHuntPuzzles = []WordHuntPuzzle{
	{
		ID:         "faithful-names",
		Difficulty: Easy,
		Size:       WordHuntSize[Easy],
		Title:      "Faithful Names",
		Grid: [][]string{
			{"C", "R", "O", "S", "S", "A", "M", "E"},
			{"H", "E", "D", "E", "N", "O", "R", "A"},
			{"U", "D", "A", "V", "I", "D", "K", "S"},
			{"R", "A", "V", "B", "N", "O", "T", "H"},
			{"C", "H", "A", "O", "N", "P", "E", "I"},
			{"H", "O", "I", "L", "M", "A", "W", "N"},
			{"G", "E", "L", "R", "E", "T", "E", "P"},
			{"S", "T", "O", "N", "E", "B", "R", "Y"},
		},
		Words: []WordHuntWord{
			{Answer: "PETER", Clue: "Walked on water toward Jesus.", Reference: "Matthew 14:29"},
			{Answer: "NOAH", Clue: "Built the ark.", Reference: "Genesis 6:14"},
			{Answer: "CROSS", Clue: "Where Jesus gave His life.", Reference: "Luke 23:33"},
			{Answer: "EDEN", Clue: "The garden where Adam and Eve lived.", Reference: "Genesis 2:8"},
			{Answer: "DAVID", Clue: "Shepherd boy who became king.", Reference: "1 Samuel 16:13"},
		},
	},
	{
		ID:         "books-and-signs",
		Difficulty: Medium,
		Size:       WordHuntSize[Medium],
		Title:      "Books and Signs",
		Grid: [][]string{
			{"G", "E", "N", "E", "S", "I", "S", "M", "A", "P"},
			{"R", "A", "B", "R", "A", "H", "A", "M", "R", "S"},
			{"A", "L", "T", "A", "R", "K", "T", "O", "K", "A"},
			{"C", "H", "U", "R", "C", "H", "B", "S", "E", "L"},
			{"E", "X", "O", "D", "U", "S", "N", "E", "D", "M"},
			{"J", "O", "R", "D", "A", "N", "A", "S", "O", "S"},
			{"B", "A", "P", "T", "I", "S", "M", "Q", "V", "T"},
			{"C", "O", "V", "E", "N", "A", "N", "T", "E", "O"},
			{"L", "A", "M", "B", "R", "U", "T", "H", "J", "N"},
			{"Z", "I", "O", "N", "P", "R", "A", "Y", "E", "E"},
		},
		Words: []WordHuntWord{
			{Answer: "GENESIS", Clue: "The first book of the Bible.", Reference: "Genesis 1:1"},
			{Answer: "ABRAHAM", Clue: "Father of many nations.", Reference: "Genesis 17:5"},
			{Answer: "ALTAR", Clue: "A place where sacrifices were offered.", Reference: "Genesis 8:20"},
			{Answer: "EXODUS", Clue: "The book about Israel leaving Egypt.", Reference: "Exodus 12:51"},
			{Answer: "JORDAN", Clue: "The river where Jesus was baptized.", Reference: "Matthew 3:13"},
			{Answer: "BAPTISM", Clue: "A sign of repentance and new life.", Reference: "Matthew 3:16"},
			{Answer: "COVENANT", Clue: "God's solemn promise to His people.", Reference: "Genesis 9:13"},
		},
	},
	{
		ID:         "kingdom-signs",
		Difficulty: Hard,
		Size:       WordHuntSize[Hard],
		Title:      "Kingdom Signs",
		Grid: [][]string{
			{"R", "E", "S", "U", "R", "R", "E", "C", "T", "I", "O", "N"},
			{"E", "M", "M", "A", "U", "S", "T", "O", "N", "E", "L", "A"},
			{"V", "P", "R", "O", "P", "H", "E", "T", "A", "M", "I", "Z"},
			{"E", "C", "O", "M", "M", "A", "N", "D", "M", "E", "N", "T"},
			{"L", "G", "E", "T", "H", "S", "E", "M", "A", "N", "E", "A"},
			{"A", "A", "P", "O", "S", "T", "L", "E", "S", "H", "I", "R"},
			{"T", "L", "T", "A", "B", "E", "R", "N", "A", "C", "L", "E"},
			{"I", "I", "S", "A", "I", "A", "H", "B", "E", "T", "H", "T"},
			{"N", "A", "Z", "A", "R", "E", "T", "H", "C", "R", "U", "X"},
			{"N", "E", "P", "H", "A", "R", "A", "O", "H", "K", "P", "M"},
			{"M", "E", "S", "S", "I", "A", "H", "O", "P", "E", "E", "S"},
			{"J", "E", "R", "U", "S", "A", "L", "E", "M", "F", "A", "D"},
		},
		Words: []WordHuntWord{
			{Answer: "RESURRECTION", Clue: "Christ rose on the third day.", Reference: "Matthew 28:6"},
			{Answer: "EMMAUS", Clue: "Village where the risen Jesus walked with two disciples.", Reference: "Luke 24:13"},
			{Answer: "PROPHET", Clue: "A person who speaks God's message.", Reference: "Deuteronomy 18:18"},
			{Answer: "COMMANDMENT", Clue: "Jesus called love the greatest one.", Reference: "Matthew 22:37-39"},
			{Answer: "GETHSEMANE", Clue: "Garden where Jesus prayed before the cross.", Reference: "Matthew 26:36"},
			{Answer: "APOSTLE", Clue: "One of the twelve sent by Jesus.", Reference: "Mark 3:14"},
			{Answer: "TABERNACLE", Clue: "The tent where God's presence dwelt in the wilderness.", Reference: "Exodus 25:8"},
			{Answer: "MESSIAH", Clue: "The promised Anointed One.", Reference: "John 1:41"},
			{Answer: "JERUSALEM", Clue: "The holy city of David.", Reference: "2 Samuel 5:7"},
			{Answer: "NAZARETH", Clue: "The hometown of Jesus.", Reference: "Luke 1:26"},
		},
	},
}
