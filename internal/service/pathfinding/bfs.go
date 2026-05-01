package pathfinding

import (
	"errors"

	"01.tomorrow-school.ai/git/bsagidan/lem-in.git/internal/model"
)

func FindRightPaths(input *model.Input) ([][]string, error) {
	// We track the valid paths and also track the blocked paths to prevent repeating the same path
	blocked := make(map[string]bool)
	validPaths := make([][]string, 0)

	for {
		// We get the valid path from our bfs and pass the blocked
		path := bfs(input, blocked)

		// We iterate until we exhaust valid paths
		if path == nil {
			break
		}

		validPaths = append(validPaths, path)

		// from found path we block the inner rooms to prevent the repeating
		// example: [0, 2, 3, 1] -> [2, 3] will be blocked on the next iteration of bfs. 
		for _, room := range path[1 : len(path)-1] {
			blocked[room] = true
		}
	}

	// if we didn't found valid paths then we send error.
	if len(validPaths) == 0 {
		return nil, errors.New("no valid paths found")
	}

	return validPaths, nil
}

func bfs(input *model.Input, blocked map[string]bool) []string {
	// queue for getting current room
	// visited track rooms that are already been checked to prevent cycles
	// came from tracks the path of room
	queue := make([]string, 0)
	visited := make(map[string]bool)
	cameFrom := make(map[string]string)

	queue = append(queue, input.StartRoom.Name)
	for len(queue) > 0 {
		// get the room from queue
		room := queue[0]

		// removing room from queue
		queue = queue[1:]

		// if we found ending room we start to reconstruct the path
		if room == input.EndRoom.Name {
			path := make([]string, 0)
			current := room

			for current != input.StartRoom.Name {
				path = append(path, current)
				current = cameFrom[current]
			}

			path = append(path, input.StartRoom.Name)

			// reversing the slice to give the path from start
			// example: [1, 3, 2, 0] -> [0, 2, 3, 1]
			for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
				path[i], path[j] = path[j], path[i]
			}

			return path
		}

		// Check for neighbors of current room and append them queue
		for _, link := range input.Links[room] {
			// we take the next room if it's not visited and blocked and append to queue
			if !visited[link] && !blocked[link] {
				visited[link] = true
				cameFrom[link] = room

				queue = append(queue, link)
			}
		}
	}

	return nil
}
