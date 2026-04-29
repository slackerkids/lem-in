package pathfinding

import (
	"errors"

	"01.tomorrow-school.ai/git/bsagidan/lem-in.git/internal/model"
)

func FindRightPaths(input *model.Input) ([][]string, error) {
	blocked := make(map[string]bool)
	validPaths := make([][]string, 0)

	for {
		path := bfs(input, blocked)

		if path == nil {
			break
		}

		validPaths = append(validPaths, path)
		for _, room := range path[1 : len(path)-1] {
			blocked[room] = true
		}
	}

	if len(validPaths) == 0 {
		return nil, errors.New("no valid paths found")
	}

	return validPaths, nil
}

func bfs(input *model.Input, blocked map[string]bool) []string {
	queue := make([]string, 0)
	visited := make(map[string]bool)
	cameFrom := make(map[string]string)

	queue = append(queue, input.StartRoom.Name)
	for len(queue) > 0 {
		// get the room from queue
		room := queue[0]

		// removing room from queue
		queue = queue[1:]

		if room == input.EndRoom.Name {
			path := make([]string, 0)
			current := room

			for current != input.StartRoom.Name {
				path = append(path, current)
				current = cameFrom[current]
			}

			path = append(path, input.StartRoom.Name)

			for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
				path[i], path[j] = path[j], path[i]
			}

			return path
		}

		for _, link := range input.Links[room] {
			if !visited[link] && !blocked[link] {
				visited[link] = true
				cameFrom[link] = room

				queue = append(queue, link)
			}
		}
	}

	return nil
}
