package floor

import (
	"bufio"
	"os"
	"projet/configuration"
	"projet/quadtree"
	"strconv"
)

// Init initialise les structures de données internes de f.
func (f *Floor) Init() {
	f.content = make([][]int, configuration.Global.NumTileY)
	for y := 0; y < len(f.content); y++ {
		f.content[y] = make([]int, configuration.Global.NumTileX)
	}

	switch configuration.Global.FloorKind {
	case FromFileFloor:
		f.fullContent = readFloorFromFile(configuration.Global.FloorFile)
	case QuadTreeFloor:
		f.quadtreeContent = quadtree.MakeFromArray(readFloorFromFile(configuration.Global.FloorFile))
	}
}

// lecture du contenu d'un fichier représentant un terrain
// pour le stocker dans un tableau
func readFloorFromFile(fileName string) (floorContent [][]int) {
	_, err := os.Stat(fileName)
	if err != nil {
		return
	}
	var myFile *os.File
	myFile, err = os.Open(fileName)
	var scanner *bufio.Scanner
	scanner = bufio.NewScanner(myFile)
	for scanner.Scan() {
		var nombre int
		var liste []int
		for i := 0; i < len(scanner.Text()); i++ {
			nombre, err = strconv.Atoi(string(scanner.Text()[i]))
			if err != nil {
				return nil
			}
			liste = append(liste, nombre)
		}
		floorContent = append(floorContent, liste)
	}
	err = myFile.Close()
	return floorContent
}
