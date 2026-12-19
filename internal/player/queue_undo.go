package player

import "slices"

type queueMoveUndo struct {
	order   []int
	current int
}

// DiscardQueueMoveUndo forgets history the instant queue ownership, contents
// or the current occurrence changes. It never survives a session restore.
func (p *Player) DiscardQueueMoveUndo() { p.queueUndo = queueMoveUndo{} }

func (p *Player) CanUndoQueueMove() bool {
	u := p.queueUndo
	return u.order != nil && !p.IsRemote() && p.track != nil && p.at == u.current &&
		p.at >= 0 && p.at < len(p.order) && len(u.order) == len(p.order) && u.order[p.at] == p.order[p.at]
}

func (p *Player) rememberQueueMove() {
	if !p.IsRemote() && p.track != nil && p.at >= 0 && p.at < len(p.order) {
		p.queueUndo = queueMoveUndo{order: slices.Clone(p.order), current: p.at}
	} else {
		p.DiscardQueueMoveUndo()
	}
}

// UndoQueueMove restores only the local order, not transport or queue slots.
// In particular duplicate songs keep their per-occurrence queue provenance.
func (p *Player) UndoQueueMove() bool {
	if !p.CanUndoQueueMove() {
		p.DiscardQueueMoveUndo()
		return false
	}
	order := p.queueUndo.order
	p.DiscardQueueMoveUndo()
	p.order = order
	p.sync()
	return true
}
