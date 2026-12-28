package bot

import "eraofarcane/game"

// The host echoes this private, per-seat checkpoint only after an action was
// submitted. No sticky sessions, retained observations or cleanup RPCs.
type Memory struct {
	Turn, Steps                        int
	Blocked, Cycled                    map[string]bool
	Follow                             string
	Round, Peak, Load, Width, Progress int
	Committed                          bool
}

func (p *Policy) Restore(m Memory, rejected *game.ActionMessage) {
	p.turn, p.steps, p.blocked, p.cycled, p.dawnFollowUp = m.Turn, m.Steps, m.Blocked, m.Cycled, m.Follow
	p.growth = developmentHistory{m.Round, m.Peak, m.Load, m.Width, m.Progress, m.Committed}
	if p.blocked == nil {
		p.blocked = map[string]bool{}
	}
	if rejected != nil {
		p.Reject(Decision{Action: *rejected})
	} else {
		p.Accept()
	}
}
func (p *Policy) Checkpoint() Memory {
	g := p.growth
	return Memory{p.turn, p.steps, p.blocked, p.cycled, p.dawnFollowUp, g.round, g.peak, g.highLoad, g.highWidth, g.lastProgress, g.committed}
}
