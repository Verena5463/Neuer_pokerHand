package poker

import "sort"

type HandVal int

const (
	HighCard HandVal = iota + 1
	OnePair
	TwoPairs
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
	RoyalFlush
)

type Hand struct {
	Cards    []Card
	Value    HandVal
	Tiebreak []Rank
}

func NewHand(cards []Card) *Hand {
	h := &Hand{Cards: cards}
	h.Evaluate()
	return h
}

func (h *Hand) Evaluate() {
	sort.Slice(h.Cards, func(i, j int) bool {
		return h.Cards[i].Rank > h.Cards[j].Rank
	})

	counts := h.rankCounts()

	pairs := []Rank{}
	three := Rank(0)
	four := Rank(0)

	for r, c := range counts {
		switch c {
		case 4:
			four = r
		case 3:
			three = r
		case 2:
			pairs = append(pairs, r)
		}
	}

	sort.Slice(pairs, func(i, j int) bool { return pairs[i] > pairs[j] })

	straightRank, straight := h.hasStraight()
	flush := h.isFlush()

	if flush && straight && straightRank == Ace {
		h.Value = RoyalFlush
		h.Tiebreak = []Rank{Ace}
		return
	}

	if flush && straight {
		h.Value = StraightFlush
		h.Tiebreak = []Rank{straightRank}
		return
	}

	if four != 0 {
		h.Value = FourOfAKind
		kicker := Rank(0)
		for _, c := range h.Cards {
			if c.Rank != four {
				kicker = c.Rank
				break
			}
		}
		h.Tiebreak = []Rank{four, kicker}
		return
	}

	if three != 0 && len(pairs) > 0 {
		h.Value = FullHouse
		h.Tiebreak = []Rank{three, pairs[0]}
		return
	}

	if flush {
		h.Value = Flush
		h.Tiebreak = h.sortedRanksDesc()
		return
	}

	if straight {
		h.Value = Straight
		h.Tiebreak = []Rank{straightRank}
		return
	}

	if three != 0 {
		h.Value = ThreeOfAKind
		kickers := []Rank{}
		for _, c := range h.Cards {
			if c.Rank != three {
				kickers = append(kickers, c.Rank)
				if len(kickers) == 2 {
					break
				}
			}
		}
		h.Tiebreak = append([]Rank{three}, kickers...)
		return
	}

	if len(pairs) >= 2 {
		h.Value = TwoPairs
		kicker := Rank(0)
		for _, c := range h.Cards {
			if c.Rank != pairs[0] && c.Rank != pairs[1] {
				kicker = c.Rank
				break
			}
		}
		h.Tiebreak = []Rank{pairs[0], pairs[1], kicker}
		return
	}

	if len(pairs) == 1 {
		h.Value = OnePair
		kickers := []Rank{}
		for _, c := range h.Cards {
			if c.Rank != pairs[0] {
				kickers = append(kickers, c.Rank)
				if len(kickers) == 3 {
					break
				}
			}
		}
		h.Tiebreak = append([]Rank{pairs[0]}, kickers...)
		return
	}

	h.Value = HighCard
	h.Tiebreak = h.sortedRanksDesc()
}

func (h *Hand) hasStraight() (Rank, bool) {
	seen := map[Rank]bool{}
	for _, c := range h.Cards {
		seen[c.Rank] = true
	}

	ranks := []int{}
	for r := range seen {
		ranks = append(ranks, int(r))
	}
	sort.Ints(ranks)

	for i := len(ranks) - 5; i >= 0; i-- {
		if ranks[i]+1 == ranks[i+1] &&
			ranks[i]+2 == ranks[i+2] &&
			ranks[i]+3 == ranks[i+3] &&
			ranks[i]+4 == ranks[i+4] {
			return Rank(ranks[i+4]), true
		}
	}

	// SPezialfall
	if contains(ranks, 14) && contains(ranks, 2) && contains(ranks, 3) &&
		contains(ranks, 4) && contains(ranks, 5) {
		return Five, true
	}

	return 0, false
}

func contains(arr []int, val int) bool {
	for _, v := range arr {
		if v == val {
			return true
		}
	}
	return false
}

func (h *Hand) isFlush() bool {
	if len(h.Cards) < 5 {
		return false
	}
	suit := h.Cards[0].Suit
	for _, c := range h.Cards {
		if c.Suit != suit {
			return false
		}
	}
	return true
}

func (h *Hand) Compare(other *Hand) int {
	if h.Value > other.Value {
		return 1
	}
	if h.Value < other.Value {
		return -1
	}
	return compareRanks(h.Tiebreak, other.Tiebreak)
}

func compareRanks(a, b []Rank) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] > b[i] {
			return 1
		}
		if a[i] < b[i] {
			return -1
		}
	}
	return 0
}

func (h *Hand) rankCounts() map[Rank]int {
	m := make(map[Rank]int)
	for _, c := range h.Cards {
		m[c.Rank]++
	}
	return m
}

func (h *Hand) sortedRanksDesc() []Rank {
	r := make([]Rank, len(h.Cards))
	for i, c := range h.Cards {
		r[i] = c.Rank
	}
	sort.Slice(r, func(i, j int) bool { return r[i] > r[j] })
	return r
}

func combinations(cards []Card, choose int) [][]Card {
	var res [][]Card
	var comb []Card
	var helper func(int, int)
	helper = func(start, left int) {
		if left == 0 {
			tmp := make([]Card, choose)
			copy(tmp, comb)
			res = append(res, tmp)
			return
		}
		for i := start; i <= len(cards)-left; i++ {
			comb = append(comb, cards[i])
			helper(i+1, left-1)
			comb = comb[:len(comb)-1]
		}
	}
	helper(0, choose)
	return res
}

func BestHandFromSeven(cards []Card) *Hand {
	combs := combinations(cards, 5)
	if len(combs) == 0 {
		return nil
	}

	best := NewHand(combs[0])
	for _, c := range combs[1:] {
		h := NewHand(c)
		if h.Compare(best) > 0 {
			best = h
		}
	}
	return best
}
