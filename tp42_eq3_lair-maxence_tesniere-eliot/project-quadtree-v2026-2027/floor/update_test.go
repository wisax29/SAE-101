package floor

import (
	"testing"
)

/*
func TestUpdatebeaupasbeau(t *testing.T) {

	fc := [][]int{{0, 0, 1, 0, 2, 2, 2, 2},
		{0, 0, 1, 0, 2, 2, 2, 2},
		{0, 0, 1, 0, 2, 2, 2, 2},
		{0, 0, 1, 1, 0, 0, 0, 0},
		{0, 0, 0, 1, 1, 1, 0, 0},
		{2, 2, 0, 0, 0, 1, 0, 0},
		{2, 2, 2, 0, 0, 1, 0, 0},
		{2, 2, 2, 0, 0, 1, 0, 0}}
	f := Floor{fullContent: fc}

	f.updateFromFileFloor(3, 5)
	expected := [][]int{
		{0, 0, 1, 0, 0, -1, -1, -1},
		{0, 0, 1, 0, 0, -1, -1, -1},
		{0, 0, 1, 0, 0, -1, -1, -1},
		{-1, -1, -1, -1, -1, -1, -1, -1},
		{-1, -1, -1, -1, -1, -1, -1, -1},
		{-1, -1, -1, -1, -1, -1, -1, -1},
		{-1, -1, -1, -1, -1, -1, -1, -1},
		{-1, -1, -1, -1, -1, -1, -1, -1},
	}

	if !equal(expected, f.content) {
		fmt.Println(f.content)
		t.Error("La fonction nous retourne ", f.content, "\n au lieu de :", expected)
	}
}

func TestUpdateexemple(t *testing.T) {
	fc := [][]int{{1, 1, 3, 4},
		{1, 1, 4, 3},
		{0, 0, 2, 2},
		{0, 0, 2, 2},
	}
	f := Floor{fullContent: fc}
	f.updateFromFileFloor(1, 1)
	expected := [][]int{
		{1, 4, 3, -1},
		{0, 2, 2, -1},
		{0, 2, 2, -1},
		{-1, -1, -1, -1},
	}
	if !equal(expected, f.content) {
		fmt.Println(f.content)
		t.Error("La fonction nous retourne ", f.content, "\n au lieu de :", expected)
	}
}
*/

func equal(tab [][]int, liste [][]int) bool {
	if len(liste) != len(tab) {
		return false
	}
	for i := 0; i < len(tab); i++ {
		if len(tab[i]) != len(liste[i]) {
			return false
		}
		for y := 0; y < len(tab[i]); y++ {
			if tab[i][y] != liste[i][y] {
				return false
			}
		}
	}
	return true
}

/*
func TestUpdateCasLimites(t *testing.T) {
	fc := [][]int{
		{1, 1, 3, 4},
		{1, 1, 4, 3},
		{0, 0, 2, 2},
		{0, 0, 2, 2},
	}
	f := Floor{fullContent: fc}

	// 1. Premier appel avec coordonnées négatives (hors cadre haut-gauche)
	f.updateFromFileFloor(-1, -1)
	expected := [][]int{
		{-1, -1, -1, -1},
		{-1, 1, 1, 3},
		{-1, 1, 1, 4},
		{-1, 0, 0, 2},
	}
	if !equal(expected, f.content) {
		t.Error("Échec coordonnées négatives :", f.content, "\nau lieu de :", expected)
	}
}
*/

func Test_cam1(t *testing.T) {
	fc := [][]int{{1, 1, 3, 4},
		{1, 1, 4, 3},
		{0, 0, 2, 2},
		{0, 0, 2, 2},
	}
	f := Floor{fullContent: fc}
	f.updateFromFileFloor(-2, -2)
	expected := [][]int{
		{-1, -1, -1, -1},
		{-1, -1, -1, -1},
		{-1, -1, 1, 1},
		{-1, -1, 1, 1},
	}
	if !equal(expected, f.content) {
		t.Error("Échec coordonnées négatives :", f.content, "\nau lieu de :", expected)
	}
}
