package bible_lib

type WhoSaidQuestion struct {
	ID         string
	Difficulty Difficulty
	Line       string
	Choices    []string
	Answer     int
	Reference  string
}

var WhoSaidQuestions = []WhoSaidQuestion{
	{
		ID:         "let-there-be-light",
		Difficulty: Easy,
		Line:       "Let there be light.",
		Choices:    []string{"Moses", "Noah", "God", "No one in the Bible said this"},
		Answer:     2,
		Reference:  "Genesis 1:3",
	},
	{
		ID:         "brothers-keeper",
		Difficulty: Easy,
		Line:       "Am I my brother's keeper?",
		Choices:    []string{"Cain", "Esau", "Abel", "No one in the Bible said this"},
		Answer:     0,
		Reference:  "Genesis 4:9",
	},
	{
		ID:         "here-i-am-send-me",
		Difficulty: Easy,
		Line:       "Here am I; send me.",
		Choices:    []string{"Jeremiah", "Isaiah", "Samuel", "No one in the Bible said this"},
		Answer:     1,
		Reference:  "Isaiah 6:8",
	},
	{
		ID:         "me-and-my-house",
		Difficulty: Easy,
		Line:       "As for me and my house, we will serve the LORD.",
		Choices:    []string{"David", "Joshua", "Moses", "No one in the Bible said this"},
		Answer:     1,
		Reference:  "Joshua 24:15",
	},
	{
		ID:         "lord-gave-taken",
		Difficulty: Easy,
		Line:       "The LORD gave, and the LORD hath taken away; blessed be the name of the LORD.",
		Choices:    []string{"Solomon", "Abraham", "Job", "No one in the Bible said this"},
		Answer:     2,
		Reference:  "Job 1:21",
	},
	{
		ID:         "father-forgive-them",
		Difficulty: Easy,
		Line:       "Father, forgive them; for they know not what they do.",
		Choices:    []string{"Stephen", "Jesus", "Peter", "No one in the Bible said this"},
		Answer:     1,
		Reference:  "Luke 23:34",
	},
	{
		ID:         "why-forsaken-me",
		Difficulty: Medium,
		Line:       "My God, my God, why hast thou forsaken me?",
		Choices:    []string{"David", "Elijah", "Jesus", "No one in the Bible said this"},
		Answer:     2,
		Reference:  "Matthew 27:46",
	},
	{
		ID:         "sinned-against-lord",
		Difficulty: Medium,
		Line:       "I have sinned against the LORD.",
		Choices:    []string{"Saul", "David", "Judas", "No one in the Bible said this"},
		Answer:     1,
		Reference:  "2 Samuel 12:13",
	},
	{
		ID:         "speak-lord-heareth",
		Difficulty: Medium,
		Line:       "Speak, LORD; for thy servant heareth.",
		Choices:    []string{"Eli", "Moses", "Samuel", "No one in the Bible said this"},
		Answer:     2,
		Reference:  "1 Samuel 3:9",
	},
	{
		ID:         "you-shall-not-surely-die",
		Difficulty: Medium,
		Line:       "Ye shall not surely die.",
		Choices:    []string{"Eve", "The serpent", "Cain", "No one in the Bible said this"},
		Answer:     1,
		Reference:  "Genesis 3:4",
	},
	{
		ID:         "follow-your-heart",
		Difficulty: Medium,
		Line:       "Follow your heart and do whatever makes you happy.",
		Choices:    []string{"Solomon", "David", "Paul", "No one in the Bible said this"},
		Answer:     3,
		Reference:  "Not in the Bible",
	},
	{
		ID:         "who-told-me-all",
		Difficulty: Medium,
		Line:       "Come, see a man, which told me all things that ever I did.",
		Choices:    []string{"Mary Magdalene", "The Samaritan woman", "Martha", "No one in the Bible said this"},
		Answer:     1,
		Reference:  "John 4:29",
	},
	{
		ID:         "what-is-truth",
		Difficulty: Hard,
		Line:       "What is truth?",
		Choices:    []string{"Thomas", "Herod", "Pontius Pilate", "No one in the Bible said this"},
		Answer:     2,
		Reference:  "John 18:38",
	},
	{
		ID:         "great-work-cannot-come-down",
		Difficulty: Hard,
		Line:       "I am doing a great work, so that I cannot come down.",
		Choices:    []string{"Ezra", "Nehemiah", "Zerubbabel", "No one in the Bible said this"},
		Answer:     1,
		Reference:  "Nehemiah 6:3",
	},
	{
		ID:         "god-helps-those",
		Difficulty: Hard,
		Line:       "God helps those who help themselves.",
		Choices:    []string{"Paul", "Solomon", "Moses", "No one in the Bible said this"},
		Answer:     3,
		Reference:  "Not in the Bible",
	},
	{
		ID:         "almost-persuadest-me",
		Difficulty: Hard,
		Line:       "Almost thou persuadest me to be a Christian.",
		Choices:    []string{"Felix", "Festus", "King Agrippa", "No one in the Bible said this"},
		Answer:     2,
		Reference:  "Acts 26:28",
	},
	{
		ID:         "let-us-build-a-tower",
		Difficulty: Hard,
		Line:       "Go to, let us build us a city and a tower.",
		Choices:    []string{"Nimrod", "The people of Babel", "Cain", "No one in the Bible said this"},
		Answer:     1,
		Reference:  "Genesis 11:4",
	},
	{
		ID:         "i-have-fought-a-good-fight",
		Difficulty: Hard,
		Line:       "I have fought a good fight, I have finished my course, I have kept the faith.",
		Choices:    []string{"Peter", "Paul", "John", "No one in the Bible said this"},
		Answer:     1,
		Reference:  "2 Timothy 4:7",
	},
}
