package poker

import (
	"strings"
	"testing"
)

func mustParseCards(t *testing.T, s string) []Card {
	t.Helper()

	if strings.TrimSpace(s) == "" {
		return nil
	}

	parts := strings.Fields(s)
	var cards []Card

	for _, p := range parts {
		if len(p) != 2 {
			t.Fatalf("invalid card %q", p)
		}

		var suit Suit
		switch p[0] {
		case 'H':
			suit = Hearts
		case 'D':
			suit = Diamonds
		case 'S':
			suit = Spades
		case 'C':
			suit = Clubs
		default:
			t.Fatalf("invalid suit %q", p)
		}

		var rank Rank
		switch p[1] {
		case '2':
			rank = Two
		case '3':
			rank = Three
		case '4':
			rank = Four
		case '5':
			rank = Five
		case '6':
			rank = Six
		case '7':
			rank = Seven
		case '8':
			rank = Eight
		case '9':
			rank = Nine
		case 'T':
			rank = Ten
		case 'J':
			rank = Jack
		case 'Q':
			rank = Queen
		case 'K':
			rank = King
		case 'A':
			rank = Ace
		default:
			t.Fatalf("invalid rank %q", p)
		}

		cards = append(cards, NewCard(suit, rank))
	}
	return cards
}

func TestHandValue(t *testing.T) {
	tests := []struct {
		name     string
		hand     string
		expected HandVal
	}{
		{"RoyalFlush", "CT CJ CQ CK CA", RoyalFlush},

		{"StraightFlush1", "D8 DQ DJ DT D9", StraightFlush},
		{"StraightFlush2", "H8 HT HJ H7 H9", StraightFlush},

		{"Poker1", "HT SQ ST DT CT", FourOfAKind},
		{"Poker2", "HT SK ST DT CT", FourOfAKind},
		{"Poker3", "H8 SQ S8 D8 C8", FourOfAKind},
		{"Poker4", "H7 SK S7 D7 C7", FourOfAKind},

		{"FullHouse1", "H2 SQ C2 D2 CQ", FullHouse},
		{"FullHouse2", "H2 SJ C2 D2 CJ", FullHouse},

		{"Flush1", "HK HQ H2 H4 H5", Flush},
		{"Flush2", "D5 D4 D2 DQ DK", Flush},

		{"Straight1", "H3 S7 H5 D6 H4", Straight},
		{"Straight2", "C9 CT SJ D7 H8", Straight},
		{"Straight3", "H4 S5 HA D3 H2", Straight},

		{"ThreeKind1", "H2 SQ S2 D2 CK", ThreeOfAKind},
		{"ThreeKind2", "H2 S7 S2 D2 C9", ThreeOfAKind},
		{"ThreeKind3", "H2 S8 S2 D2 C9", ThreeOfAKind},

		{"TwoPairs1", "H5 SQ C5 DT CT", TwoPairs},
		{"TwoPairs2", "H9 SQ C9 DT CT", TwoPairs},

		{"OnePair1", "H3 S8 H5 D8 CA", OnePair},
		{"OnePair2", "S4 DA H3 CA HT", OnePair},

		{"HighCard1", "H3 S8 H5 DK CA", HighCard},
		{"HighCard2", "H3 S8 H5 DK CT", HighCard},
		{"HighCard3", "H3 S8 H5 DK C2", HighCard},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cards := mustParseCards(t, tt.hand)
			h := NewHand(cards)

			if h.Value != tt.expected {
				t.Errorf(
					"hand %q: expected %v, got %v",
					tt.hand, tt.expected, h.Value,
				)
			}
		})
	}
}

func TestBestHandFromSevenCards(t *testing.T) {
	tests := []struct {
		name     string
		cards    string //7 Karten
		expected HandVal
	}{
		{"HighCard1", "D6 S9 H4 S3 C2 SK CA", HighCard},
		{"HighCard2", "D6 S9 H4 S3 C2 HA SQ", HighCard},
		{"HighCard3", "D6 S9 H4 S3 C2 HA CK", HighCard},
		{"HighCard4", "D6 S9 H4 H3 H2 C7 DQ", HighCard},
		{"HighCard5", "D6 S9 H4 H3 H2 C8 DJ", HighCard},

		{"OnePair", "SK HT C8 C7 D2 DK C5", OnePair},
		{"OnePair2", "SK HT C8 C7 D2 H8 D5", OnePair},
		{"OnePair3", "SK HT C8 C7 D2 DK C4", OnePair},
		{"OnePair4", "SK HT C8 C7 D2 HK D5", OnePair},
		{"OnePair5", "HA DA ST C9 D4 D5 C6", OnePair},
		{"OnePair6", "HA DA ST C9 D4 H7 C2", OnePair},

		{"TwoPairs", "SA DQ CK D6 H6 HA C3", TwoPairs},
		{"TwoPairs2", "SA DQ CK D6 H6 CQ H4", TwoPairs},
		{"TwoPairs3", "SA DQ CK D6 H6 HQ C3", TwoPairs},
		{"TwoPairs4", "SA DQ CK D6 H6 SQ H4", TwoPairs},
		{"TwoPairs5", "SA DQ CK D6 H5 HQ C6", TwoPairs},
		{"TwoPairs6", "SA DQ CK D6 H5 CA HK", TwoPairs},

		{"ThreeOfAKind", "SA D3 H3 C8 SJ C3 H2", ThreeOfAKind},
		{"ThreeOfAKind2", "SA D3 H3 C8 SJ C3 S2", ThreeOfAKind},
		{"ThreeOfAKind3", "SA D3 H3 C8 SJ S3 H2", ThreeOfAKind},
		{"ThreeOfAKind4", "HA SA DA H3 HT S2 S5", ThreeOfAKind},
		{"ThreeOfAKind5", "HA SA DA H3 HT H2 SK", ThreeOfAKind},

		{"Straight", "H3 S4 C5 S6 HT D7 HA", Straight},
		{"Straight2", "H3 S4 C5 S6 HT H2 SA", Straight},
		{"Straight3", "H3 S4 C5 S6 HT H7 SA", Straight},
		{"Straight4", "H2 H3 S4 C5 HT HA S3", Straight},
		{"Straight5", "H2 H3 S4 C5 HT H6 SA", Straight},

		{"Flush", "D3 D6 DT C5 HQ DK DA", Flush},
		{"Flush2", "D3 D6 DT C5 HQ D2 DQ", Flush},
		{"Flush3", "D3 D6 DT DJ DK C3 HA", Flush},
		{"Flush4", "D3 D6 DT DJ DK S9 HJ", Flush},
		{"Flush5", "D3 D6 DT C5 HQ D2 D5", Flush},
		{"Flush6", "D3 D6 DT C5 HQ DJ DA", Flush},

		{"FullHouse", "HQ SQ HT DT C3 DQ C2", FullHouse},
		{"FullHouse2", "HQ SQ HT DT C3 CT C4", FullHouse},
		{"FullHouse3", "HQ SQ HT DT C3 ST C2", FullHouse},
		{"FullHouse4", "HQ SQ HT DT C3 CQ C4", FullHouse},
		{"FullHouse5", "SA HQ SQ HT D8 HA DQ", FullHouse},
		{"FullHouse6", "SA HQ SQ HT D8 DA CQ", FullHouse},

		{"FourOfAKind", "HT ST CT DT HK HA S7", FourOfAKind},
		{"FourOfAKind2", "HT ST CT DT HK DJ C5", FourOfAKind},
		{"FourOfAKind3", "HT ST CT DT S8 C2 C3", FourOfAKind},
		{"FourOfAKind4", "HT ST CT DT S8 C5 HK", FourOfAKind},
		{"FourOfAKind5", "S5 D5 C5 H5 HA CT HT", FourOfAKind},
		{"FourOfAKind6", "S5 D5 C5 H5 HA C4 SQ", FourOfAKind},

		{"StraightFlush", "H3 H4 H5 H6 HT H7 HA", StraightFlush},
		{"StraightFlush2", "H3 H4 H5 H6 HT H2 SA", StraightFlush},
		{"StraightFlush3", "H3 H4 H5 H6 H7 HA ST", StraightFlush},
		{"StraightFlush4", "H3 H4 H5 H6 H7 CQ D6", StraightFlush},
		{"StraightFlush5", "S7 S8 S9 ST DK S6 C2", StraightFlush},
		{"StraightFlush5", "S7 S8 S9 ST DK SJ D5", StraightFlush},

		{"RoyalFlush1", "DT DJ DQ DK DA S6 C2", RoyalFlush},
		{"RoyalFlush1", "DT DJ DQ DK DA SJ H3", RoyalFlush},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cards := mustParseCards(t, tt.cards)
			if len(cards) != 7 {
				t.Fatalf("expected 7 cards, got %d", len(cards))
			}

			h := BestHandFromSeven(cards)

			if h.Value != tt.expected {
				t.Errorf("hand %q: expected %v, got %v",
					tt.cards, tt.expected, h.Value)
			}
		})
	}
}

func TestCompareTwoHands(t *testing.T) {
	tests := []struct {
		name     string
		hand1    string
		hand2    string
		expected int // 1 = hand1 gewinnt, 0 = gleich, -1 = hand2 gewinnt
	}{
		// --- High Card ---
		{"HighCard_Hand1Wins",
			"CA SK S9 D6 H4",
			"HA SQ S9 D6 H4",
			1,
		},
		{"HighCard_Draw",
			"CA SK S9 D6 H4",
			"HA SK S9 D6 H4",
			0,
		},
		{"HighCard_Hand1Wins2",
			"DQ S9 C7 D6 H4",
			"DJ S9 C8 D6 H4",
			1,
		},

		// --- One Pair ---
		{"OnePair_Hand1Wins",
			"DK SK HT C8 C7",
			"H8 C8 SK HT C7",
			1,
		},
		{"OnePair_Draw",
			"DK SK HT C8 C7",
			"HK SK HT C8 C7",
			0,
		},
		{"OnePair_Hand2Wins",
			"HA DA ST C9 C6",
			"HA DA ST C9 H7",
			-1,
		},

		// --- Two Pairs ---
		{"TwoPairs_Hand1Wins",
			"HA SA D6 H6 CK",
			"CQ DQ D6 H6 SA",
			1,
		},
		{"TwoPairs_Draw",
			"HQ DQ D6 H6 SA",
			"SQ DQ D6 H6 SA",
			0,
		},
		{"TwoPairs_Hand2Wins",
			"HQ DQ C6 D6 SA",
			"CA SA HK CK DQ",
			-1,
		},

		// --- Three of a Kind ---
		{"ThreeKind_Hand1Wins",
			"HJ SJ SJ SA C8",
			"D3 H3 C3 SA SJ",
			1,
		},
		{"ThreeKind_Draw",
			"D3 H3 C3 SA SJ",
			"D3 H3 S3 SA SJ",
			0,
		},
		{"ThreeKind_Hand2Wins",
			"HA SA DA HT S5",
			"HA SA DA SK HT",
			-1,
		},

		// --- Straight ---
		{"Straight_Hand1Wins",
			"H3 S4 C5 S6 D7",
			"H2 H3 S4 C5 S6",
			1,
		},
		{"Straight_Draw",
			"H3 S4 C5 S6 D7",
			"H3 S4 C5 S6 H7",
			0,
		},
		{"Straight_Hand2Wins",
			"HA H2 H3 S4 C5",
			"H2 H3 S4 C5 H6",
			-1,
		},

		// --- Flush ---
		{"Flush_Hand1Wins",
			"D3 D6 DT DK DA",
			"D3 D6 DT D2 DQ",
			1,
		},
		{"Flush_Draw",
			"D3 D6 DT DJ DK",
			"D3 D6 DT DJ DK",
			0,
		},
		{"Flush_Hand2Wins",
			"D3 D6 DT D2 D5",
			"D3 D6 DT DJ DA",
			-1,
		},

		// --- Full House ---
		{"FullHouse_Hand1Wins",
			"HQ SQ DQ HT DT",
			"HQ SQ HT DT CT",
			1,
		},
		{"FullHouse_Draw",
			"HA SA DQ HQ SQ",
			"DA SA CQ HQ SQ",
			0,
		},
		{"FullHouse_Hand2Wins",
			"HQ SQ HT DT ST",
			"HQ SQ CQ HT DT",
			-1,
		},

		// --- Four of a Kind ---
		{"FourKind_Hand1Wins",
			"HT ST CT DT HA",
			"HT ST CT DT HK",
			1,
		},
		{"FourKind_Draw",
			"S5 D5 C5 H5 HA",
			"S5 D5 C5 H5 HA",
			0,
		},
		{"FourKind_Hand2Wins",
			"HT ST CT DT S8",
			"HT ST CT DT HK",
			-1,
		},

		// --- Straight Flush ---
		{"StraightFlush_Hand1Wins",
			"H3 H4 H5 H6 H7",
			"H2 H3 H4 H5 H6",
			1,
		},
		{"StraightFlush_Draw",
			"H3 H4 H5 H6 H7",
			"H3 H4 H5 H6 H7",
			0,
		},
		{"StraightFlush_Hand2Wins",
			"S6 S7 S8 S9 ST",
			"S7 S8 S9 ST SJ",
			-1,
		},

		// --- Royal Flush ---
		{"RoyalFlush_Draw",
			"DT DJ DQ DK DA",
			"HT HJ HQ HK HA",
			0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h1 := NewHand(mustParseCards(t, tt.hand1))
			h2 := NewHand(mustParseCards(t, tt.hand2))

			result := h1.Compare(h2)
			if result != tt.expected {
				t.Fatalf(
					"%s\nhand1=%s (%v, %v)\nhand2=%s (%v, %v)\nexpected=%d got=%d",
					tt.name,
					tt.hand1, h1.Value, h1.Tiebreak,
					tt.hand2, h2.Value, h2.Tiebreak,
					tt.expected, result,
				)
			}
		})
	}
}
