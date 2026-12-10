package floor

import "testing"

// Vérifie la fonction readFloorFromFile

func TestBeaupasbeau(t *testing.T) {
	var Filename string = "../floor-files/beaupasbeau"
	expected := [][]int{{0, 0, 1, 0, 2, 2, 2, 2},
		{0, 0, 1, 0, 2, 2, 2, 2},
		{0, 0, 1, 0, 2, 2, 2, 2},
		{0, 0, 1, 1, 0, 0, 0, 0},
		{0, 0, 0, 1, 1, 1, 0, 0},
		{2, 2, 0, 0, 0, 1, 0, 0},
		{2, 2, 2, 0, 0, 1, 0, 0},
		{2, 2, 2, 0, 0, 1, 0, 0}}

	var result [][]int = readFloorFromFile(Filename)
	if len(result) != len(expected) {
		t.Error("La fonction nous retourne ", result, "\n au lieu de :", expected)
	}
	for i := 0; i < len(result); i++ {
		if len(result[i]) != len(expected[i]) {
			t.Error("La fonction nous retourne ", result, "\n au lieu de :", expected)
		}
		for y := 0; y < len(result[i]); y++ {
			if result[i][y] != expected[i][y] {
				t.Error("La fonction nous retourne ", result, "\n au lieu de :", expected)
			}
		}
	}
}

func TestExemple(t *testing.T) {
	var Filename string = "../floor-files/exemple"
	expected := [][]int{{1, 1, 3, 4},
		{1, 1, 4, 3},
		{0, 0, 2, 2},
		{0, 0, 2, 2}}

	var result [][]int = readFloorFromFile(Filename)
	if len(result) != len(expected) {
		t.Error("La fonction nous retourne ", result, "\n au lieu de :", expected)
	}
	for i := 0; i < len(result); i++ {
		if len(result[i]) != len(expected[i]) {
			t.Error("La fonction nous retourne ", result, "\n au lieu de :", expected)
		}
		for y := 0; y < len(result[i]); y++ {
			if result[i][y] != expected[i][y] {
				t.Error("La fonction nous retourne ", result, "\n au lieu de :", expected)
			}
		}
	}
}

func TestValidation(t *testing.T) {
	var Filename string = "../floor-files/validation"
	expected := [][]int{{0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0},
		{1, 2, 2, 2, 1, 2, 2, 2, 1, 2, 2, 2, 1, 2, 1, 2, 1, 2, 2, 2, 1},
		{0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0},
		{1, 2, 2, 2, 1, 2, 2, 2, 1, 2, 2, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1},
		{0, 2, 0, 2, 0, 2, 2, 1, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0},
		{1, 2, 2, 2, 1, 2, 1, 2, 1, 2, 1, 2, 1, 0, 2, 0, 1, 2, 2, 2, 1},
		{0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0}}

	var result [][]int = readFloorFromFile(Filename)
	if len(result) != len(expected) {
		t.Error("La fonction nous retourne ", result, "\n au lieu de :", expected)
	}
	for i := 0; i < len(result); i++ {
		if len(result[i]) != len(expected[i]) {
			t.Error("La fonction nous retourne ", result, "\n au lieu de :", expected)
		}
		for y := 0; y < len(result[i]); y++ {
			if result[i][y] != expected[i][y] {
				t.Error("La fonction nous retourne ", result, "\n au lieu de :", expected)
			}
		}
	}
}
