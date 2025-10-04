package allocator

import (
	"errors"
	"sort"
	"strconv"

	"baus_buff/services/googlemaps"
)

const (
	MaxPerDriver = 4
	MaxDistM     = 300.0
)

type OrderNode struct {
	OrderNo string
	Lat     float64
	Lon     float64
}

type Driver struct {
	ID int
}

// Allocate returns driver assignments + waiting list
func Allocate(orders []OrderNode, drivers []Driver) (map[int][]string, []string, error) {
	totalOrder := len(orders)
	totalDriver := len(drivers)
	if totalDriver == 0 {
		return nil, nil, errors.New("no drivers provided")
	}

	waiting := []string{}

	// --- Distance matrix antar orders ---
	dist := make([][]float64, totalOrder)
	for i := 0; i < totalOrder; i++ {
		dist[i] = make([]float64, totalOrder)
	}
	for i := 0; i < totalOrder; i++ {
		for j := i + 1; j < totalOrder; j++ {
			td := googlemaps.GetTravelDistance(
				orders[i].Lat, orders[i].Lon,
				orders[j].Lat, orders[j].Lon,
				"driving",
			)
			dist[i][j] = float64(td.DistanceMeters)
			dist[j][i] = float64(td.DistanceMeters)
		}
	}

	// --- Adjacency list berdasarkan MaxDistM ---
	adj := make([][]int, totalOrder)
	for i := 0; i < totalOrder; i++ {
		for j := 0; j < totalOrder; j++ {
			if i != j && dist[i][j] <= MaxDistM {
				adj[i] = append(adj[i], j)
			}
		}
	}

	// --- Greedy clustering ---
	type degree struct{ idx, deg int }
	degs := make([]degree, totalOrder)
	for i := 0; i < totalOrder; i++ {
		degs[i] = degree{idx: i, deg: len(adj[i])}
	}
	sort.Slice(degs, func(i, j int) bool { return degs[i].deg > degs[j].deg })

	assigned := make([]bool, totalOrder)
	var clusters [][]int

	for _, d := range degs {
		idx := d.idx
		if assigned[idx] {
			continue
		}
		placed := false
		for ci := range clusters {
			if len(clusters[ci]) >= MaxPerDriver {
				continue
			}
			ok := true
			for _, member := range clusters[ci] {
				if dist[idx][member] > MaxDistM {
					ok = false
					break
				}
			}
			if ok {
				clusters[ci] = append(clusters[ci], idx)
				assigned[idx] = true
				placed = true
				break
			}
		}
		if !placed {
			clusters = append(clusters, []int{idx})
			assigned[idx] = true
		}
	}

	// --- Driver slots & assignment ---
	driverSlots := make(map[int]int)
	driverAssign := make(map[int][]string)
	for _, d := range drivers {
		driverSlots[d.ID] = MaxPerDriver
		driverAssign[d.ID] = []string{}
	}

	// --- Urutkan cluster terbesar dulu ---
	sort.Slice(clusters, func(i, j int) bool { return len(clusters[i]) > len(clusters[j]) })

	clusterQueue := make([][]int, len(clusters))
	copy(clusterQueue, clusters)

	driverIDs := []int{}
	for _, d := range drivers {
		driverIDs = append(driverIDs, d.ID)
	}

	// --- First pass: alokasikan cluster ke driver yang cukup slot ---
	for _, did := range driverIDs {
		newQueue := [][]int{}
		for _, c := range clusterQueue {
			if len(c) <= driverSlots[did] {
				for _, idx := range c {
					driverAssign[did] = append(driverAssign[did], orders[idx].OrderNo)
					driverSlots[did]--
				}
			} else {
				newQueue = append(newQueue, c)
			}
		}
		clusterQueue = newQueue
	}

	// --- Second pass: sisa cluster dialokasikan secara greedy ---
	for _, c := range clusterQueue {
		allocated := false
		for _, did := range driverIDs {
			if driverSlots[did] >= len(c) {
				for _, idx := range c {
					driverAssign[did] = append(driverAssign[did], orders[idx].OrderNo)
					driverSlots[did]--
				}
				allocated = true
				break
			}
		}
		if !allocated {
			// cluster tidak muat → masuk waiting
			for _, idx := range c {
				waiting = append(waiting, orders[idx].OrderNo)
			}
		}
	}

	return driverAssign, waiting, nil
}

// ParseLatLon parses string lat/lon to float64
func ParseLatLon(latStr, lonStr string) (float64, float64, error) {
	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		return 0, 0, err
	}
	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		return 0, 0, err
	}
	return lat, lon, nil
}
