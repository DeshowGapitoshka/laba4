package dfs

import (
	"lr4/parser"
	"slices"
)

const Wall = 4

type Recorder func(e Event)

type State struct {
	Visited [][]bool
	Current [2]int
	OnPath  [][]bool
}

func NewState(data parser.Data) *State {
	rows := len(data.Lines)
	cols := len(data.Lines[0])

	visited := make([][]bool, rows)
	onPath := make([][]bool, rows)
	for i := range visited {
		visited[i] = make([]bool, cols)
		onPath[i] = make([]bool, cols)
	}
	return &State{
		Visited: visited,
		OnPath:  onPath,
	}
}

func (s *State) Apply(e Event) {
	switch e.Kind {
	case "enter":
		s.Visited[e.R][e.C] = true
		s.Current = [2]int{e.R, e.C}
	case "leave":
	case "dequeue":
		s.Visited[e.R][e.C] = true
		s.Current = [2]int{e.R, e.C}
	case "enqueue":
	}
}

type Event struct {
	Kind string // "enter", "laeve", "enqueue", "dequeue"
	R, C int
}

type Point struct {
	R, C int
}

type Frame struct {
	R, C int
	Next int
}

func direct(x string) (int, int) {
	switch x {
	case "U":
		return -1, 0
	case "D":
		return 1, 0
	case "L":
		return 0, -1
	case "R":
		return 0, 1
	}
	return 0, 0
}

func DFS(data parser.Data, info parser.Info, rec Recorder) ([]byte, int, bool) {
	rows := len(data.Lines)
	cols := len(data.Lines[0])
	seen := 0

	visited := make([][]bool, rows)
	for i := range visited {
		visited[i] = make([]bool, cols)
	}

	var stack []byte // Текущие буквы

	var dfs func(r, c int) bool
	dfs = func(r, c int) bool {
		visited[r][c] = true
		seen++
		if rec != nil {
			rec(Event{Kind: "enter", R: r, C: c})
		}
		if r == info.End[0] && c == info.End[1] {
			return true
		}
		for _, x := range info.Order {
			dr, dc := direct(x)
			nr, nc := r+dr, c+dc

			if nr < 0 || nr >= rows || nc < 0 || nc >= cols { // За полем
				continue
			}
			if data.Lines[nr][nc] == Wall || visited[nr][nc] { // Стена или были
				continue
			}
			stack = append(stack, x[0])
			if dfs(nr, nc) {
				return true
			}
			stack = stack[:len(stack)-1]
			if rec != nil {
				rec(Event{Kind: "leave", R: nr, C: nc})
			}
		}
		return false
	}
	if dfs(info.Start[0], info.Start[1]) {
		return stack, seen, true
	}
	return nil, seen, false
}

func DFSPovish(data parser.Data, info parser.Info) ([]byte, int, bool) {
	rows := len(data.Lines)
	cols := len(data.Lines[0])
	seen := 0
	var path []byte

	visited := make([][]bool, rows)
	for i := range visited {
		visited[i] = make([]bool, cols)
	}
	visited[info.Start[0]][info.Start[1]] = true // первый вызов
	seen++

	stack := []Frame{{R: info.Start[0], C: info.Start[1], Next: 0}}
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.R == info.End[0] && top.C == info.End[1] {
			return path, seen, true

		}
		if top.Next >= len(info.Order) {
			stack = stack[:len(stack)-1]
			if len(path) > 0 {
				path = path[:len(path)-1]
			}
			continue
		}
		x := info.Order[top.Next]
		top.Next++

		dr, dc := direct(x)
		nr, nc := top.R+dr, top.C+dc

		if nr < 0 || nr >= rows || nc < 0 || nc >= cols { // За полем
			continue
		}
		if data.Lines[nr][nc] == Wall || visited[nr][nc] { // Стена или были
			continue
		}
		visited[nr][nc] = true
		seen++
		path = append(path, x[0])
		stack = append(stack, Frame{nr, nc, 0})
	}
	return nil, seen, false
}

func BFS(data parser.Data, info parser.Info, rec Recorder) ([]byte, int, bool) {
	rows := len(data.Lines)
	cols := len(data.Lines[0])
	seen := 0

	visited := make([][]bool, rows)
	parent := make([][][2]int, rows)
	move := make([][]byte, rows)
	for i := range visited {
		visited[i] = make([]bool, cols)
		parent[i] = make([][2]int, cols)
		move[i] = make([]byte, cols)
	}
	start := [2]int{info.Start[0], info.Start[1]}
	end := [2]int{info.End[0], info.End[1]}

	queue := [][2]int{start}
	head := 0
	visited[start[0]][start[1]] = true
	found := false

	for head < len(queue) {
		v := queue[head]
		head++
		seen++
		if rec != nil {
			rec(Event{Kind: "dequeue", R: v[0], C: v[1]})
		}

		if v == end {
			found = true
			break
		}
		for _, x := range info.Order {
			dr, dc := direct(x)
			nr, nc := v[0]+dr, v[1]+dc

			if nr < 0 || nr >= rows || nc < 0 || nc >= cols { // За полем
				continue
			}
			if data.Lines[nr][nc] == Wall || visited[nr][nc] { // Стена или были
				continue
			}

			visited[nr][nc] = true
			parent[nr][nc] = v
			move[nr][nc] = x[0]
			queue = append(queue, [2]int{nr, nc})
			if rec != nil {
				rec(Event{Kind: "enqueue", R: nr, C: nc})
			}
		}
	}
	if !found {
		return nil, seen, false
	}
	var path []byte
	cur := end
	for cur != start {
		path = append(path, move[cur[0]][cur[1]])
		cur = parent[cur[0]][cur[1]]
	}
	slices.Reverse(path)
	return path, seen, true
}

func FillOnPath(rows, cols int, start [2]int, path []byte) [][]bool {
	onPath := make([][]bool, rows)
	for i := range onPath {
		onPath[i] = make([]bool, cols)
	}
	cur := [2]int{start[0], start[1]}
	onPath[cur[0]][cur[1]] = true
	for _, ch := range path {
		dr, dc := direct(string(ch))
		cur = [2]int{cur[0] + dr, cur[1] + dc}
		onPath[cur[0]][cur[1]] = true
	}
	return onPath
}
