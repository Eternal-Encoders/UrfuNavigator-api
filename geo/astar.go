package geo

import (
	"container/heap"
	"errors"
	"go.mongodb.org/mongo-driver/v2/bson"
	"math"
	"urfunavigator/index/models"
)

type searchNode struct {
	id     int
	fScore float64
}
type openSet []*searchNode

func (q openSet) Len() int           { return len(q) }
func (q openSet) Less(i, j int) bool { return q[i].fScore < q[j].fScore }
func (q openSet) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *openSet) Push(v any)        { *q = append(*q, v.(*searchNode)) }
func (q *openSet) Pop() any {
	old := *q
	n := old[len(old)-1]
	old[len(old)-1] = nil
	*q = old[:len(old)-1]
	return n
}

// Dense indexes replace per-vertex maps only. Costs, heuristic, lazy loading,
// duplicate queue entries and the closed-vertex policy match the original A*.
func astarSearch(env *pathEnvironment, start, end models.GraphPoint) ([]models.GraphPoint, error) {
	if start.BuildingId != end.BuildingId {
		return nil, errors.New("building ids of start and end point must be equal")
	}
	if err := env.seed(start, end); err != nil {
		return nil, err
	}
	if start.GetID() == end.GetID() {
		return []models.GraphPoint{start}, nil
	}
	endElevation, err := env.elevation(end.FloorId)
	if err != nil {
		return nil, err
	}
	capacity := len(env.points)
	indexes := make(map[bson.ObjectID]int, capacity)
	ids := make([]bson.ObjectID, 0, capacity)
	distances := make([]float64, 0, capacity)
	parents := make([]int, 0, capacity)
	closed := make([]bool, 0, capacity)
	add := func(id bson.ObjectID) int {
		if i, ok := indexes[id]; ok {
			return i
		}
		i := len(ids)
		indexes[id] = i
		ids = append(ids, id)
		distances = append(distances, math.Inf(1))
		parents = append(parents, -1)
		closed = append(closed, false)
		return i
	}
	startIndex := add(start.GetID())
	distances[startIndex] = 0
	startElevation, err := env.elevation(start.FloorId)
	if err != nil {
		return nil, err
	}
	q := openSet{}
	heap.Push(&q, &searchNode{id: startIndex, fScore: heuristic(start, end, startElevation, endElevation)})
	for len(q) > 0 {
		current := heap.Pop(&q).(*searchNode).id
		if closed[current] {
			continue
		}
		closed[current] = true
		if ids[current] == end.GetID() {
			path := make([]models.GraphPoint, 0)
			for i := current; i >= 0; i = parents[i] {
				p, err := env.point(ids[i])
				if err != nil {
					return nil, err
				}
				path = append(path, p)
			}
			reversePoints(path)
			return path, nil
		}
		point, err := env.point(ids[current])
		if err != nil {
			return nil, err
		}
		elevation, err := env.elevation(point.FloorId)
		if err != nil {
			return nil, err
		}
		neighbours, err := env.neighbours(point)
		if err != nil {
			return nil, err
		}
		for _, next := range neighbours {
			i := add(next.GetID())
			if closed[i] {
				continue
			}
			nextElevation, err := env.elevation(next.FloorId)
			if err != nil {
				return nil, err
			}
			candidate := distances[current] + moveCost(point, next, elevation, nextElevation)
			if candidate >= distances[i] {
				continue
			}
			parents[i] = current
			distances[i] = candidate
			heap.Push(&q, &searchNode{id: i, fScore: candidate + heuristic(next, end, nextElevation, endElevation)})
		}
	}
	return nil, errors.New("path not found")
}

func reversePoints(path []models.GraphPoint) {
	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}
}

func segmentPathByFloor(path []models.GraphPoint) map[bson.ObjectID][][]models.GraphPoint {
	if len(path) == 0 {
		return map[bson.ObjectID][][]models.GraphPoint{}
	}

	result := make(map[bson.ObjectID][][]models.GraphPoint)
	currentFloorID := path[0].FloorId
	currentSegment := []models.GraphPoint{path[0]}
	result[currentFloorID] = [][]models.GraphPoint{currentSegment}

	for i := 1; i < len(path); i++ {
		point := path[i]
		if point.FloorId == currentFloorID {
			currentSegment = append(currentSegment, point)
			result[currentFloorID][len(result[currentFloorID])-1] = currentSegment
			continue
		}

		currentFloorID = point.FloorId
		currentSegment = []models.GraphPoint{point}
		result[currentFloorID] = append(result[currentFloorID], currentSegment)
	}

	return result
}

func selectNearestExit(from models.GraphPoint, exits []models.GraphPoint, env *pathEnvironment) (models.GraphPoint, error) {
	if len(exits) == 0 {
		return models.GraphPoint{}, errors.New("no exits available")
	}

	fromElevation, err := env.elevation(from.FloorId)
	if err != nil {
		return models.GraphPoint{}, err
	}

	bestExit := exits[0]
	bestExitElevation, err := env.elevation(bestExit.FloorId)
	if err != nil {
		return models.GraphPoint{}, err
	}
	bestScore := estimatePointDistance(from, bestExit, fromElevation, bestExitElevation)

	for i := 1; i < len(exits); i++ {
		exit := exits[i]
		exitElevation, err := env.elevation(exit.FloorId)
		if err != nil {
			return models.GraphPoint{}, err
		}

		score := estimatePointDistance(from, exit, fromElevation, exitElevation)
		if score < bestScore {
			bestScore = score
			bestExit = exit
		}
	}

	return bestExit, nil
}
