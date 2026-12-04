package parser

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Info struct {
	Start [2]int
	End   [2]int
	Order [4]string
}

type Data struct {
	Lines       [][]int
	Order       string
	CountString int
}

func ParsFromInput(file *os.File) (Data, error) {
	var size int
	var lines [][]int
	var order string
	var errp error
	var countString int
	var flag bool
	var seenOrder bool
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		countString++
		var line []int
		bratka := strings.Fields(scanner.Text())
		if len(bratka) > 2 && !flag && bratka[0] != "ORDER" {
			size = len(bratka)
			flag = true
		}
		if len(bratka) == 0 {
			continue
		}
		if !seenOrder {
			if len(bratka) != 2 || bratka[0] != "ORDER" || !perm(bratka[1]) {
				return Data{}, fmt.Errorf("ERROR %d bad_header", countString)
			}
			order = bratka[1]
			seenOrder = true
			continue
		}
		if len(bratka) != size {
			if errp == nil {
				return Data{}, fmt.Errorf("ERROR %d bad_row", countString)
			}
		}
		for _, i := range bratka {
			temp, err := strconv.Atoi(i)
			if err != nil || (temp != 2 && temp != 10 && temp != 9 && temp != 4) {
				if errp == nil {
					return Data{}, fmt.Errorf("ERROR %d bad_row", countString)
				}

			} else {
				line = append(line, temp)
			}
		}
		lines = append(lines, line)
	}
	if !seenOrder {
		return Data{}, fmt.Errorf("ERROR %d bad_header", countString+1)
	}
	data := Data{Lines: lines, Order: order, CountString: countString}
	return data, errp
}

func CheckCondition(data Data) (Info, error) {
	var oneStart, oneEnd bool
	var start, end [2]int
	var order []string
	var info Info
	for i := 0; i < len(data.Lines); i++ {
		for j := 0; j < len(data.Lines[i]); j++ {
			if data.Lines[i][j] == 10 {
				if oneStart {
					return info, fmt.Errorf("ERROR %d bad_markers ", i+2)
				}
				start = [2]int{i, j}
				oneStart = true
			}
			if data.Lines[i][j] == 9 {
				if oneEnd {
					return info, fmt.Errorf("ERROR %d bad_markers", i+2)
				}
				end = [2]int{i, j}
				oneEnd = true
			}
		}
	}
	temp := strings.Split(data.Order, "")
	for i := 0; i < len(temp); i++ {
		order = append(order, temp[i])
	}
	info = Info{Start: start, End: end, Order: [4]string(order)}
	if !oneEnd || !oneStart {
		return info, fmt.Errorf("ERROR %d bad_markers", data.CountString+1)
	}
	return info, nil
}

func perm(s string) bool {
	if len(s) != 4 {
		return false
	}
	var seen [4]bool
	for i := 0; i < 4; i++ {
		var k int
		switch s[i] {
		case 'U':
			k = 0
		case 'D':
			k = 1
		case 'L':
			k = 2
		case 'R':
			k = 3
		default:
			return false
		}
		if seen[k] {
			return false
		}
		seen[k] = true
	}
	return true
}
