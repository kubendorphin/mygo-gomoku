package game

import "testing"

func TestNewBoardIsEmpty(t *testing.T) {
	b := NewBoard()
	for row := range Size {
		for col := range Size {
			if got := b.At(col, row); got != Empty {
				t.Fatalf("At(%d, %d) = %v，期望 Empty", col, row, got)
			}
		}
	}
}

func TestStarPoints(t *testing.T) {
	want := [5]Point{{3, 3}, {11, 3}, {7, 7}, {3, 11}, {11, 11}}
	if StarPoints != want {
		t.Fatalf("StarPoints = %v，期望 %v", StarPoints, want)
	}
}
