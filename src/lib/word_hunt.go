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
// uppercase letters, or a space for a cell that does not belong to an answer.
// Blank cells are filled with random letters when the puzzle is built. Answers
// run across, down, or diagonally, and may appear forward or backward.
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
			{" ", " ", " ", " ", "H", " ", " ", " "},
			{" ", " ", " ", " ", "A", " ", " ", " "},
			{" ", " ", "C", "R", "O", "S", "S", " "},
			{" ", " ", " ", " ", "N", " ", " ", " "},
			{" ", "N", " ", " ", " ", " ", " ", " "},
			{"R", "E", "T", "E", "P", " ", " ", " "},
			{" ", "D", "A", "V", "I", "D", " ", " "},
			{" ", "E", " ", " ", " ", " ", " ", " "},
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
			{" ", "G", "E", "N", "E", "S", "I", "S", " ", " "},
			{" ", " ", " ", " ", " ", " ", " ", " ", " ", "C"},
			{" ", "B", " ", " ", " ", " ", " ", " ", "O", " "},
			{"S", "A", "A", " ", " ", " ", " ", "V", "A", " "},
			{" ", "U", "L", "P", " ", " ", "E", " ", "B", "N"},
			{" ", " ", "D", "T", "T", "N", " ", " ", "R", "A"},
			{" ", " ", " ", "O", "A", "I", " ", " ", "A", "D"},
			{" ", " ", " ", "N", "X", "R", "S", " ", "H", "R"},
			{" ", " ", "T", " ", " ", "E", " ", "M", "A", "O"},
			{" ", " ", " ", " ", " ", " ", " ", " ", "M", "J"},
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
			{"H", "G", " ", "M", " ", " ", " ", " ", "E", " ", "T", " "},
			{"T", " ", "E", " ", "E", " ", " ", "L", " ", "A", " ", "C"},
			{"E", "E", " ", "T", " ", "S", "T", " ", "B", " ", " ", "O"},
			{"R", " ", "M", " ", "H", "S", "S", "E", " ", " ", " ", "M"},
			{"A", "G", " ", "M", "O", "S", "R", "I", " ", " ", " ", "M"},
			{"Z", "A", " ", "P", "A", "N", "E", " ", "A", " ", " ", "A"},
			{"A", "L", "A", " ", "A", "U", " ", "M", " ", "H", " ", "N"},
			{"N", "I", " ", "C", " ", " ", "S", " ", "A", " ", " ", "D"},
			{" ", "L", "L", " ", " ", " ", " ", " ", " ", "N", " ", "M"},
			{" ", "E", " ", " ", " ", " ", " ", " ", " ", " ", "E", "E"},
			{"R", "E", "S", "U", "R", "R", "E", "C", "T", "I", "O", "N"},
			{"T", "E", "H", "P", "O", "R", "P", " ", " ", " ", " ", "T"},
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
			{Answer: "NAZARETH", Clue: "The hometown of Jesus.", Reference: "Luke 1:26"},
			{Answer: "GALILEE", Clue: "Region where Jesus began much of His ministry.", Reference: "Matthew 4:23"},
		},
	},
}
