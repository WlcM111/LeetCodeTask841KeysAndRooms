package main

import "fmt"

var mp = make(map[int]bool)

func dfs(start int, visited map[int]bool, arr [][]int) {
	visited[start] = true
	mp[start] = true
	n := len(arr[start])

	for i := 0; i < n; i++ {
		if val, ok := visited[arr[start][i]]; ok {
			if !val {
				dfs(arr[start][i], visited, arr)
			}
		}
	}

	visited[start] = false

	return
}

func canVisitAllRooms(rooms [][]int) bool {
	visited := make(map[int]bool)

	n := len(rooms)
	cnt := 0

	for i := 0; i < n; i++ {
		visited[i] = false
	}

	for i := 0; i < n; i++ {
		dfs(0, visited, rooms)
	}

	for _, val := range mp {
		if val {
			cnt++
		}
	}

	return cnt == n
}

func main() {
	fmt.Println(canVisitAllRooms([][]int{{6, 7, 8}, {5, 4, 9}, {}, {8}, {4}, {}, {1, 9, 2, 3}, {7}, {6, 5}, {2, 3, 1}}))
	fmt.Println(canVisitAllRooms([][]int{{1}, {2}, {3}, {}}))
}
