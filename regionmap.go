package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// The region map is an equirectangular projection cropped to latitudes 80 to -60,
// two SVG units per degree. Land is a deliberately coarse outline: the map shows
// where configured nodes are, not borders, and needs no external map service.
const (
	mapNorth = 80.0
	mapSouth = -60.0
	mapScale = 2.0
)

type regionMap struct {
	Width, Height int
	Land          []string // SVG polygon point lists
	Nodes         []mapNode
	Unplaced      []string // node IDs without configured coordinates
}

type mapNode struct {
	X, Y           float64
	ID, Label      string
	Kind           string
	Simulated      bool
	LabelLeft      bool // labels in the eastern part sit left of the dot, inside the map
	LabelX, LabelY float64
}

func project(lat, lon float64) (float64, float64) {
	return (lon + 180) * mapScale, (mapNorth - lat) * mapScale
}

func buildRegionMap(regions []regionView) regionMap {
	m := regionMap{Width: int(360 * mapScale), Height: int((mapNorth - mapSouth) * mapScale)}
	for _, outline := range landOutlines {
		points := make([]string, 0, len(outline))
		for _, p := range outline {
			x, y := project(p[1], p[0])
			points = append(points, fmt.Sprintf("%.0f,%.0f", x, y))
		}
		m.Land = append(m.Land, strings.Join(points, " "))
	}
	for _, r := range regions {
		if !r.Settings.Located {
			m.Unplaced = append(m.Unplaced, r.Node.ID)
			continue
		}
		x, y := project(r.Settings.Latitude, r.Settings.Longitude)
		n := mapNode{X: x, Y: y, ID: r.Node.ID, Label: r.Node.Region, Kind: r.Status.State, Simulated: r.Settings.Simulated}
		n.LabelLeft = x > float64(m.Width)*0.6
		n.LabelX, n.LabelY = x+10, y+4
		if n.LabelLeft {
			n.LabelX = x - 10
		}
		m.Nodes = append(m.Nodes, n)
	}
	separateLabels(m.Nodes)
	return m
}

// Label sizes in map units: 12px text is about 14 units tall, and a label such as
// "Auckland · Beroperasi" is about 140 units wide.
const (
	labelLine  = 14.0
	labelWidth = 140.0
)

// separateLabels moves apart the labels of nodes that sit close together (Seoul and
// Tokyo are 25 units apart), so the texts do not overlap: the upper label moves up and
// the lower one down, keeping each next to its own dot.
func separateLabels(nodes []mapNode) {
	order := make([]int, len(nodes))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return nodes[order[a]].Y < nodes[order[b]].Y })
	for k := 1; k < len(order); k++ {
		lower := &nodes[order[k]]
		for j := k - 1; j >= 0; j-- {
			upper := &nodes[order[j]]
			if upper.LabelLeft != lower.LabelLeft || math.Abs(upper.X-lower.X) > labelWidth {
				continue
			}
			if gap := lower.LabelY - upper.LabelY; gap < labelLine {
				mid := (upper.LabelY + lower.LabelY) / 2
				upper.LabelY, lower.LabelY = mid-labelLine/2, mid+labelLine/2
			}
		}
	}
}

// landOutlines are coarse continent and island outlines as (longitude, latitude).
var landOutlines = [][][2]float64{
	// North America
	{{-168, 66}, {-162, 70}, {-140, 70}, {-125, 70}, {-95, 72}, {-80, 73}, {-62, 67}, {-55, 52}, {-66, 45}, {-70, 42}, {-76, 35}, {-81, 31}, {-80, 25}, {-82, 27}, {-84, 30}, {-90, 29}, {-97, 26}, {-97, 21}, {-92, 18}, {-87, 21}, {-88, 16}, {-83, 10}, {-79, 8}, {-85, 11}, {-92, 14}, {-105, 20}, {-110, 24}, {-112, 30}, {-118, 34}, {-124, 40}, {-124, 48}, {-132, 55}, {-140, 60}, {-150, 60}, {-158, 58}, {-165, 61}},
	// Greenland
	{{-73, 78}, {-60, 82}, {-30, 83}, {-20, 78}, {-22, 70}, {-40, 65}, {-45, 60}, {-52, 64}, {-55, 70}},
	// South America
	{{-79, 8}, {-72, 12}, {-62, 10}, {-52, 5}, {-50, 0}, {-35, -5}, {-38, -13}, {-40, -22}, {-48, -26}, {-53, -34}, {-58, -38}, {-65, -41}, {-68, -50}, {-70, -54}, {-75, -50}, {-73, -40}, {-71, -30}, {-70, -18}, {-76, -14}, {-81, -5}, {-80, 0}, {-78, 4}},
	// Europe and Asia
	{{-10, 36}, {-9, 43}, {-2, 44}, {-5, 48}, {2, 51}, {5, 53}, {8, 57}, {5, 62}, {15, 69}, {25, 71}, {40, 68}, {45, 68}, {60, 70}, {70, 73}, {80, 73}, {100, 77}, {115, 74}, {130, 71}, {140, 72}, {160, 70}, {170, 70}, {180, 66}, {178, 62}, {163, 60}, {157, 51}, {150, 59}, {142, 59}, {135, 55}, {141, 52}, {140, 48}, {130, 42}, {129, 35}, {126, 35}, {126, 38}, {122, 40}, {121, 37}, {119, 35}, {122, 31}, {120, 26}, {116, 23}, {110, 21}, {108, 16}, {109, 12}, {105, 9}, {103, 10}, {100, 13}, {99, 9}, {104, 1}, {101, 3}, {98, 8}, {98, 16}, {94, 17}, {92, 21}, {88, 22}, {86, 20}, {80, 16}, {80, 10}, {77, 8}, {73, 16}, {72, 21}, {67, 24}, {62, 25}, {57, 26}, {56, 24}, {59, 22}, {55, 17}, {52, 16}, {45, 13}, {43, 15}, {39, 21}, {35, 28}, {34, 31}, {36, 36}, {30, 36}, {27, 37}, {26, 40}, {29, 41}, {32, 42}, {36, 41}, {41, 41}, {37, 45}, {33, 45}, {30, 46}, {28, 44}, {23, 40}, {23, 37}, {21, 38}, {19, 42}, {14, 45}, {13, 43}, {16, 41}, {18, 40}, {16, 38}, {12, 38}, {12, 42}, {9, 44}, {5, 43}, {3, 43}, {0, 39}, {-2, 37}, {-6, 36}},
	// Great Britain and Ireland
	{{-5, 50}, {1, 51}, {2, 53}, {-2, 57}, {-3, 59}, {-6, 58}, {-5, 55}, {-3, 54}, {-5, 52}},
	{{-6, 52}, {-10, 52}, {-10, 54}, {-8, 55}, {-6, 55}},
	// Africa and Madagascar
	{{-17, 21}, {-17, 15}, {-15, 11}, {-8, 5}, {-2, 5}, {5, 6}, {9, 4}, {9, -1}, {12, -6}, {13, -12}, {12, -18}, {15, -27}, {18, -32}, {20, -35}, {26, -34}, {32, -29}, {35, -24}, {35, -18}, {40, -15}, {40, -10}, {39, -5}, {42, 0}, {48, 5}, {51, 11}, {44, 11}, {43, 13}, {39, 16}, {37, 20}, {35, 24}, {33, 28}, {32, 31}, {25, 32}, {20, 31}, {15, 32}, {11, 33}, {10, 37}, {3, 37}, {-2, 35}, {-6, 36}, {-10, 30}, {-13, 27}},
	{{44, -25}, {47, -25}, {50, -15}, {49, -12}, {44, -17}},
	// Japan, Philippines, Indonesia and New Guinea
	{{130, 31}, {132, 34}, {135, 34}, {140, 35}, {141, 38}, {142, 42}, {145, 44}, {142, 45}, {140, 42}, {139, 38}, {136, 36}, {133, 35}, {130, 33}},
	{{120, 18}, {122, 18}, {124, 13}, {126, 7}, {122, 7}, {121, 12}, {120, 14}},
	{{95, 5}, {98, 4}, {104, -2}, {106, -6}, {102, -4}, {97, 1}},
	{{105, -6}, {111, -7}, {115, -8}, {110, -8}, {105, -7}},
	{{109, 2}, {113, 4}, {117, 7}, {119, 5}, {118, 1}, {116, -3}, {111, -3}, {109, -1}},
	{{119, -5}, {121, 1}, {125, 1}, {121, -1}, {123, -5}, {120, -6}},
	{{131, -1}, {138, -2}, {145, -5}, {150, -10}, {143, -9}, {138, -8}, {134, -4}},
	// Australia, Tasmania and New Zealand
	{{114, -22}, {114, -34}, {118, -35}, {124, -34}, {131, -31}, {137, -33}, {140, -38}, {146, -39}, {150, -37}, {153, -28}, {153, -25}, {146, -19}, {142, -11}, {141, -17}, {136, -12}, {130, -11}, {126, -14}, {122, -18}},
	{{145, -41}, {148, -41}, {148, -43}, {146, -44}},
	{{172, -34}, {175, -37}, {178, -38}, {177, -39}, {175, -41}, {174, -40}, {174, -37}},
	{{172, -41}, {174, -41}, {173, -43}, {171, -45}, {169, -47}, {166, -46}, {168, -44}},
}
