package poker

type Suit int

const (
	Hearts Suit = iota
	Diamonds
	Spades
	Clubs
)

type Rank int

const (
	Two   Rank = 2
	Three Rank = 3
	Four  Rank = 4
	Five  Rank = 5
	Six   Rank = 6
	Seven Rank = 7
	Eight Rank = 8
	Nine  Rank = 9
	Ten   Rank = 10
	Jack  Rank = 11
	Queen Rank = 12
	King  Rank = 13
	Ace   Rank = 14
)

type Card struct {
	Suit Suit
	Rank Rank
}

func NewCard(s Suit, r Rank) Card {
	return Card{Suit: s, Rank: r}
}
