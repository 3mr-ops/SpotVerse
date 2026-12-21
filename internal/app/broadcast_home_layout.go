package app

import "slices"

type broadcastModule uint8

const (
	broadcastFeatured broadcastModule = iota + 1
	broadcastPicks
	broadcastFolders
	broadcastModuleCount = 3
)

const broadcastMinWeight, broadcastMaxWeight = 13, 69

type broadcastHomePrefs struct {
	// Order runs from the leading to the trailing edge in either language.
	// Weights stay attached to their module, not to their current position.
	Order   [broadcastModuleCount]broadcastModule `json:"order"`
	Weights [broadcastModuleCount]int             `json:"widths"`
	Widget  broadcastWidget                       `json:"widget,omitempty"`
	City    broadcastWeatherCity                  `json:"weather_city,omitzero"`
}

func (s homeLayoutPrefs) broadcast() broadcastHomePrefs {
	if s.Broadcast != nil {
		return *s.Broadcast
	}
	return broadcastHomePrefs{
		Order:   [broadcastModuleCount]broadcastModule{broadcastFeatured, broadcastPicks, broadcastFolders},
		Weights: [broadcastModuleCount]int{43, 36, 21},
	}
}

func (p broadcastHomePrefs) valid() bool {
	var seen [broadcastModuleCount + 1]bool
	total := 0
	for i, m := range p.Order {
		n := p.Weights[i]
		if m < broadcastFeatured || m > broadcastFolders || seen[m] ||
			n < broadcastMinWeight || n > broadcastMaxWeight {
			return false
		}
		seen[m] = true
		total += n
	}
	return total == 100 && p.Widget <= broadcastWidgetQuickLook && (p.City == (broadcastWeatherCity{}) || p.City.valid())
}

func (p broadcastHomePrefs) move(id, target broadcastModule) (broadcastHomePrefs, bool) {
	from, to := slices.Index(p.Order[:], id), slices.Index(p.Order[:], target)
	if from < 0 || to < 0 || from == to {
		return p, false
	}
	if from < to {
		copy(p.Order[from:to], p.Order[from+1:to+1])
	} else {
		copy(p.Order[to+1:from+1], p.Order[to:from])
	}
	p.Order[to] = id
	return p, true
}

func (p broadcastHomePrefs) resize(id, neighbor broadcastModule, amount int) (broadcastHomePrefs, bool) {
	if id < broadcastFeatured || id > broadcastFolders || neighbor < broadcastFeatured || neighbor > broadcastFolders || id == neighbor {
		return p, false
	}
	i, j := id-1, neighbor-1
	a, b := p.Weights[i], p.Weights[j]
	step := max(max(broadcastMinWeight-a, b-broadcastMaxWeight), min(amount, min(b-broadcastMinWeight, broadcastMaxWeight-a)))
	if step == 0 {
		return p, false
	}
	p.Weights[i] += step
	p.Weights[j] -= step
	return p, true
}

type broadcastSlot struct {
	id    broadcastModule
	width float32
}

type broadcastRow struct {
	slots [broadcastModuleCount]broadcastSlot
	count int
}

type broadcastBoard struct {
	rows   [broadcastModuleCount]broadcastRow
	count  int
	height float32
	gap    float32
}

func (r broadcastRow) modules() []broadcastSlot { return r.slots[:r.count] }

func (g broadcastBoard) visibleOrder() []broadcastModule {
	out := make([]broadcastModule, 0, broadcastModuleCount)
	for _, row := range g.rows[:g.count] {
		for _, slot := range row.modules() {
			out = append(out, slot.id)
		}
	}
	return out
}

func (g broadcastBoard) widthOf(id broadcastModule) float32 {
	for _, row := range g.rows[:g.count] {
		for _, slot := range row.modules() {
			if slot.id == id {
				return slot.width
			}
		}
	}
	return 0
}

func broadcastMinWidth(id broadcastModule) float32 {
	switch id {
	case broadcastFeatured:
		return 292
	case broadcastPicks:
		return 240
	default:
		return 188
	}
}

func broadcastLayoutFor(width float32, hasFeatured, hasPicks bool, p broadcastHomePrefs) broadcastBoard {
	width = max(1, width)
	g := broadcastBoard{gap: min(18, max(10, width*.014)), height: min(328, max(238, width*.30))}
	maxCols := 1
	if width >= 930 {
		maxCols = 3
	} else if width >= 650 {
		maxCols = 2
	}
	minimum := float32(0)
	for _, id := range p.Order {
		if id == broadcastFeatured && !hasFeatured || id == broadcastPicks && !hasPicks {
			continue
		}
		if g.count == 0 {
			g.count = 1
		}
		row := &g.rows[g.count-1]
		m := broadcastMinWidth(id)
		if row.count == maxCols || row.count != 0 && minimum+g.gap*float32(row.count)+m > width {
			finishBroadcastRow(row, width, g.gap, p)
			row = &g.rows[g.count]
			g.count++
			minimum = 0
		}
		row.slots[row.count].id = id
		row.count++
		minimum += m
	}
	if g.count != 0 {
		finishBroadcastRow(&g.rows[g.count-1], width, g.gap, p)
	}
	return g
}

func finishBroadcastRow(row *broadcastRow, width, gap float32, p broadcastHomePrefs) {
	if row.count == 1 {
		row.slots[0].width = width
		return
	}
	space := width - gap*float32(row.count-1)
	weight := 0
	for _, slot := range row.modules() {
		weight += p.Weights[slot.id-1]
	}
	// Take minimum widths out first; distribute the remaining usable width
	// proportionally among the other modules. No slot or gap can overrun.
	for {
		fixed := false
		for i := 0; i < row.count; i++ {
			slot := &row.slots[i]
			if slot.width != 0 {
				continue
			}
			n := p.Weights[slot.id-1]
			minimum := broadcastMinWidth(slot.id)
			if space*float32(n)/float32(weight) < minimum {
				slot.width = minimum
				space -= minimum
				weight -= n
				fixed = true
			}
		}
		if !fixed {
			break
		}
	}
	for i := 0; i < row.count; i++ {
		slot := &row.slots[i]
		if slot.width == 0 {
			slot.width = space * float32(p.Weights[slot.id-1]) / float32(weight)
		}
	}
}
