package eval

import (
	"reflect"
	"testing"

	"poker/m/v2/internal/model"
)

func TestCheckWheel(t *testing.T) {
	tests := []struct {
		name      string
		input     []model.Card
		wantRanks []int // Expecting: [5, 4, 3, 2, 14]
		isNil     bool
	}{
		{
			name: "Valid Wheel A-2-3-4-5 (Input Descending)",
			input: []model.Card{
				{Rank: 14, Suit: 1},
				{Rank: 5, Suit: 3},
				{Rank: 4, Suit: 1},
				{Rank: 3, Suit: 2},
				{Rank: 2, Suit: 1},
			},
			wantRanks: []int{5, 4, 3, 2, 14},
			isNil:     false,
		},
		{
			name: "Wheel with extra high cards (Input Descending)",
			input: []model.Card{
				{Rank: 14, Suit: 1},
				{Rank: 12, Suit: 2},
				{Rank: 10, Suit: 1},
				{Rank: 5, Suit: 3},
				{Rank: 4, Suit: 1},
				{Rank: 3, Suit: 2},
				{Rank: 2, Suit: 1},
			},
			wantRanks: []int{5, 4, 3, 2, 14},
			isNil:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkWheel(tt.input)
			if tt.isNil {
				if got != nil {
					t.Errorf("got %v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatal("got nil, want cards")
			}

			var gotRanks []int
			for _, c := range got {
				gotRanks = append(gotRanks, int(c.Rank))
			}

			if !reflect.DeepEqual(gotRanks, tt.wantRanks) {
				t.Errorf("gotRanks %v, want %v", gotRanks, tt.wantRanks)
			}
		})
	}
}

func TestFindStraight(t *testing.T) {
	tests := []struct {
		name      string
		input     []model.Card
		wantRanks []int
		found     bool
	}{
		{
			name: "Broadway (A-K-Q-J-10)",
			input: []model.Card{
				{Rank: 14}, {Rank: 13}, {Rank: 12}, {Rank: 11}, {Rank: 10},
			},
			wantRanks: []int{14, 13, 12, 11, 10},
			found:     true,
		},
		{
			name: "Highest Straight of Two (9-8-7-6-5 and 8-7-6-5-4)",
			input: []model.Card{
				{Rank: 9}, {Rank: 8}, {Rank: 7}, {Rank: 6}, {Rank: 5}, {Rank: 4},
			},
			wantRanks: []int{9, 8, 7, 6, 5},
			found:     true,
		},
		{
			name: "Wheel (A-5-4-3-2)",
			input: []model.Card{
				{Rank: 14}, {Rank: 9}, {Rank: 5}, {Rank: 4}, {Rank: 3}, {Rank: 2},
			},
			wantRanks: []int{5, 4, 3, 2, 14},
			found:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := findStraight(tt.input)
			if ok != tt.found {
				t.Fatalf("found %v, want %v", ok, tt.found)
			}
			if ok {
				var gotRanks []int
				for _, c := range got {
					gotRanks = append(gotRanks, int(c.Rank))
				}
				if !reflect.DeepEqual(gotRanks, tt.wantRanks) {
					t.Errorf("gotRanks %v, want %v", gotRanks, tt.wantRanks)
				}
			}
		})
	}
}
