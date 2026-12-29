package huffman

import (
	"bufio"
	"cmp"
	_ "encoding/binary"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
)

type node struct {
	char  byte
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
		return nil, err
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
			return nil, err
		}

		// Increasing frequency
		freqTab[char]++

	}

	if len(freqTab) == 0 {
		return nil, fmt.Errorf("Empty file")
	}

	return freqTab, nil

}

func BuildHuffmanTree(freqTab FrequencyTable) *node {
	if len(freqTab) == 0 {
		return nil
	}

	// Special case for a single character

	if len(freqTab) == 1 {
		for ch, freq := range freqTab {
			return &node{
				char:  ch,
				freq:  freq,
				seq:   0,
				left:  nil,
				right: nil,
			}
		}
	}

	// A slice of pointers (nodes), so that
	// one node can be pointed to others
	nodes := make([]*node, len(freqTab))

	chars := slices.Collect(maps.Keys(freqTab))

	i := 0
	// Iterating over nodes to set their frequency
	// and building a slice of nodes in the file
	for _, c := range chars {
		nodes[i] = &node{
			char:  c,
			freq:  freqTab[c],
			seq:   0,
			left:  nil,
			right: nil,
		}
		i++
	}

	/* Thoda complicated but basically sorting the nodes we have
	based on their frequencies by using SortFunc where the func is a closure
	(anonymous function) where it compares *node ki frequency, if same frequency
	toh it will compare seq, a tie breaking field.
	*/
	slices.SortFunc(nodes, func(a, b *node) int {
		if c := cmp.Compare(a.freq, b.freq); c != 0 {
			return c
		}
		return cmp.Compare(a.seq, b.seq)
	})

	// Assigining sequential numbers after sorting

	seqbit := 0
	for i := 0; i < len(nodes); i++ {
		nodes[i].seq = seqbit
		seqbit++

	}

	// Tree formation returns a root

	for len(nodes) != 1 {

		// Pick 2 smallest nodes

		n1, n2 := nodes[0], nodes[1]

		n3 := &node{
			freq:  n1.freq + n2.freq,
			seq:   seqbit,
			left:  n1,
			right: n2,
		}
		seqbit++

		pos := findParentPos(&nodes, n3)

		// Inserting parent node
		nodes = slices.Insert(nodes, pos, n3)

		//Deleting the smallest 2 nodes
		nodes = slices.Delete(nodes, 0, 2)

	}

	//Root of the tree
	root := nodes[0]
	return root
}

// Inserting the new parent node with binary search
// to avoid sorting again
func findParentPos(s *[]*node, p *node) int {
	f := p.freq
	low := 0
	high := len(*s) - 1
	mid := 0
	samefreq := false
	//(*s)[index].freq => (dereferenced slice at pointer)[node].(field{in this case frequency})
	for low <= high {
		mid = (low + high) / 2

		if (*s)[mid].freq == f {
			samefreq = true
			break
		} else if (*s)[mid].freq < f {
			low = mid + 1
		} else if (*s)[mid].freq > f {
			high = mid - 1
		}
	}
	/*
	 Basically if same frequency nodes exist then this will insert
	 the new node with the same frequency at the very last
	 in the range, since it's a parent node it will have the higher
	 sequencing bit
	*/

	if samefreq {
		temp := mid
		for temp < len(*s) && (*s)[temp].freq != f {
			temp++
		}
		return temp
	}

	return low
}
