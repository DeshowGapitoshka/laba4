package main

import (
	"fmt"
	"log"
	dfs "lr4/DFS"
	"lr4/parser"
	"lr4/render"
	"os"
	"sort"
	"strconv"
	"time"
)

func main() {
	args := os.Args
	if len(args) == 3 && args[2] != "--anim" {

		file, err := os.Open(args[1])
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()
		out, err := os.Create(args[2])
		if err != nil {
			log.Fatal(err)
		}
		data, err := parser.ParsFromInput(file)
		if err != nil {
			fmt.Fprint(out, err)
			return
		}
		info, err := parser.CheckCondition(data)
		if err != nil {
			fmt.Fprint(out, err)
			return
		}

		path, seen, found := dfs.DFSPovish(data, info)
		if found == true {
			fmt.Fprintf(out, "DFS %d %d %s\n", len(path), seen, path)
		} else {
			fmt.Fprintf(out, "DFS NO %d\n", seen)
		}
		path, seen, found = dfs.BFS(data, info, nil)
		if found == true {
			fmt.Fprintf(out, "BFS %d %d %s\n", len(path), seen, path)
		} else {
			fmt.Fprintf(out, "BFS NO %d\n", seen)
		}
		defer out.Close()
	}
	if len(args) == 3 && args[2] == "--anim" {
		image(args[1])
	}
	if len(args) == 5 && args[3] == "--bench" {
		count, err := strconv.Atoi(args[4])
		if err != nil {
			log.Fatal(err)
		}
		becnh(args[1], args[2], 3)
		timesDFS, timesBFS := becnh(args[1], args[2], count)
		timeDFS := mediana(timesDFS)
		timeBFS := mediana(timesBFS)
		log.Printf("Медиана DFS: %d мкс", timeDFS.Microseconds())
		log.Printf("Медиана BFS: %d мкс", timeBFS.Microseconds())
	}
}

func becnh(path_to_file string, path_to_output string, count int) ([]int, []int) {
	var timesDFC []int
	var timesBFS []int
	for i := 0; i < count; i++ {
		file, err := os.Open(path_to_file)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()
		out, err := os.Create(path_to_output)
		if err != nil {
			log.Fatal(err)
		}

		data, err := parser.ParsFromInput(file)
		if err != nil {
			fmt.Fprint(out, err)
			return timesDFC, timesBFS
		}
		info, err := parser.CheckCondition(data)
		if err != nil {
			fmt.Fprint(out, err)
			return timesDFC, timesBFS
		}
		startDFS := time.Now()
		path, seen, found := dfs.DFSPovish(data, info)
		timeDFS := time.Since(startDFS)
		timesDFC = append(timesDFC, int(timeDFS))
		if found == true {
			fmt.Fprintf(out, "DFS %d %d %s\n", len(path), seen, path)
		} else {
			fmt.Fprintf(out, "DFS NO %d\n", seen)
		}
		startBFS := time.Now()
		path, seen, found = dfs.BFS(data, info, nil)
		timeBFS := time.Since(startBFS)
		timesBFS = append(timesBFS, int(timeBFS))
		if found == true {
			fmt.Fprintf(out, "BFS %d %d %s\n", len(path), seen, path)
		} else {
			fmt.Fprintf(out, "BFS NO %d\n", seen)
		}

		defer out.Close()
	}
	return timesDFC, timesBFS
}

func mediana(times []int) time.Duration {
	n := len(times)
	sort.Ints(times)
	if n == 1 {
		return time.Duration(times[n])
	}
	if n%2 == 1 {
		return time.Duration(times[n/2])
	}
	return time.Duration((times[n/2] + times[n/2+1]) / 2)
}

func image(path_to_file string) {
	var events []dfs.Event
	var rec dfs.Recorder
	file, err := os.Open(path_to_file)
	if err != nil {
		log.Fatal(err)
	}

	data, err := parser.ParsFromInput(file)
	info, err := parser.CheckCondition(data)

	rec = func(e dfs.Event) {
		events = append(events, e)
	}
	os.MkdirAll("frames", 0755)
	path, _, found := dfs.BFS(data, info, rec)
	if found == true {
		scale := 400 / max(len(data.Lines), len(data.Lines[0]))
		onPath := dfs.FillOnPath(len(data.Lines), len(data.Lines[0]), info.Start, path)
		state := dfs.NewState(data)
		state.OnPath = onPath
		img := render.RenderFrame(data, info, state, scale, true)
		for i := 0; i <= 100; i++ {
			render.SavePNG(img, fmt.Sprintf("frames/result%04d.png", i))
		}
		render.SavePNG(img, "frames/result.png")
		for i, ev := range events {
			state.Apply(ev)
			if i%10 == 0 {
				img := render.RenderFrame(data, info, state, scale, false)
				render.SavePNG(img, fmt.Sprintf("frames/frame_%04d.png", i))
			}
		}

	}
}
