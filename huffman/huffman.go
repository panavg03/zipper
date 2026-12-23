package huffman

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

type node struct {
	Char  byte
	seq   int //for tie-breaking
	freq  int
	left  *node
	right *node
}

type FrequencyTable map[byte]int

type CodeTable map[string]byte

func BuildFrequencyTable(filename string) (FrequencyTable, error) {
	file, err := os.Open(filename)

	if err != nil {
		fmt.Printf("Error opening file %v \n", err)
	}

	defer func(file *os.File) {
		err := file.Close()

		if err != nil {
			fmt.Printf("Error closing file %v \n", err)
		}
	}(file)

	freqTab := make(FrequencyTable)
	reader := bufio.NewReader(file)

	// Reading byte by byte instead of a byte array due to unknown size of file

	for {
		char, err := reader.ReadByte()
		if err == io.EOF {
			fmt.Println("End of file")
			break
		} else if err != nil {
			fmt.Printf("Error reading file %v", err)
		}

		// Increasing frequency
		freqTab[char]++

	}

}
