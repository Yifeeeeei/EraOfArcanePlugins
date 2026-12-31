package bot

import (
	"sort"

	"eraofarcane/game"
)

const (
	primalFlame   = "3111102"
	firePassion   = "3121007"
	offeringTorch = "2121110"
	fireBall      = "3121001"
)

// Early/late learning preferences from observed, affordable alternatives.
// Zero means no evidence. Apply only to skills already scored by the plan.
var fireSkillPreference = map[string][2]int{
	primalFlame: {137, 69},
	fireBall:    {106, 0},
	"3121002":   {52, 99},
	"3121003":   {-7, 142},
	"3121004":   {-61, -82},
	firePassion: {-158, 55},
	"3121012":   {-57, -82},
	"3121015":   {137, -49},
	"3121103":   {-90, -69},
	"3121107":   {-61, -82},
}

// Selected together by paired self-play. Learning scales the preference
// table in percent. The other values are additive action scores.
var fireTuning = struct {
	learn, opening, volley, cheap, passion, pressure int
}{learn: 112, opening: 94, volley: 180, cheap: 72, passion: 2, pressure: 140}

// Plan around the current spell costs. A ready scroll counts only if it has
// a legal target and fits in the same budget as the rest of the sequence.
func (d dawnPosition) fireVolley(extra map[string]int, first *dawnIntent) int {
	count := 0
	reserved := map[string]bool{}
	if first != nil {
		extra = plus(extra, first.cost)
		if !d.payable(extra) {
			return 0
		}
		count++
		// A spell committed as a boost cannot be the next main attack.
		reserved[text(first.move.Data["instance_id"])] = true
		boosts, _ := first.move.Data["boost_ids"].([]any)
		for _, id := range boosts {
			reserved[text(id)] = true
		}
	}
	var shots []map[string]int
	for _, c := range append(d.You.spells(), d.You.Hand...) {
		if !d.contenderSpellReady(c) || c.Category != "火" || reserved[c.ID] {
			continue
		}
		for _, t := range d.options[c.ID].Targets {
			if t.Damage > 0 || len(t.Impacts) > 0 {
				shots = append(shots, t.Cost)
				break
			}
		}
	}
	sort.SliceStable(shots, func(i, j int) bool { return sum(shots[i]) < sum(shots[j]) })
	for _, cost := range shots {
		if next := plus(extra, cost); d.payable(next) {
			extra = next
			count++
		}
	}
	return count
}

func fireDonor(c *card) int {
	if c.Sorcery || c.Category != "火" || c.DefenseOnly || c.Number == fireBall || c.Number == "3121015" || c.Attack < 2 {
		return 0
	}
	score := 25*c.Attack + 2*c.AttackPower
	if c.Horizontal {
		score += 45
	}
	if c.Number == "3121107" {
		score += 30
	}
	return score
}
func fireRecipient(c *card) int {
	if c.Sorcery || c.DefenseOnly || c.Category != "火" {
		return 0
	}
	score := 0
	switch c.Number {
	case fireBall:
		score = 120
	case "3121015":
		score = 105
	case "3121002", "3121003", "3121004":
		score = 80
	}
	if score > 0 && !c.Horizontal {
		score += 25
	}
	return score
}

// Positive scores are willing sacrifices. Only a mandatory prayer should
// spend a live draw engine, a useful torch donor or a buffed attack.
func primalExileScore(c *card, deckCount int) int {
	if c.Sorcery || c.Attack <= c.PrintedAttack {
		switch c.Number {
		case "3121103":
			return 100
		case "3121012":
			return 92
		case "3121004":
			return 37
		case firePassion:
			if c.Horizontal || deckCount == 0 {
				return 96
			}
			return -96
		}
	}
	return -max(fireRecipient(c), fireDonor(c)) - 65*max(0, c.Attack-c.PrintedAttack)
}

// Prayer sees only the remaining learned slots, never bound spells.
func (d dawnPosition) primalFuel(replace string) (hasOther, hasFuel bool) {
	for _, c := range d.You.Skills {
		if c == nil || c.Number == primalFlame || c.Category != "火" || c.ID == replace {
			continue
		}
		hasOther = true
		if primalExileScore(c, d.You.DeckCount) > 0 {
			return true, true
		}
	}
	return hasOther, false
}

func (d dawnPosition) tournamentFire(moves *dawnMoves, cycled map[string]bool) {
	plan := &brahmaPlan
	skills := d.You.spells()
	volley := d.fireVolley(nil, nil)
	growing := dawnFind(skills, primalFlame) != nil
	donor, recipient := false, false
	strike := 0
	var first *dawnIntent
	hero := d.You.Hero
	armed := hero != nil && hero.Statuses["梵天火焰命中"] > 0
	passion := dawnFind(skills, firePassion)
	drawing := passion != nil && passion.Statuses[game.StatusAbilityDuration] > 0
	for i := range *moves {
		m := &(*moves)[i]
		if m.move.Action != "cast_spell" && m.move.Action != "use_item" {
			continue
		}
		if m.score < 1000 {
			if armed || drawing {
				m.score += 360
			} else if volley > 1 {
				m.score += fireTuning.volley
			}
			if sum(m.cost) <= 1 {
				m.score += fireTuning.cheap
			}
			if m.followUp != "fire-hit" {
				m.score += fireTuning.pressure
			}
		}
		if m.followUp == "fire-hit" && m.score > strike && d.payable(m.cost) {
			strike, first = m.score, m
		}
	}
	// Do not spend the once-per-game ability on a lone early shot. Fund
	// the draw spell only when the planned attack still fits afterwards.
	chain := first != nil && strike < 1000 && d.fireVolley(nil, first) >= 2
	if hero != nil && d.options[hero.ID].CanUltimate && chain {
		moves.add(dawnAbility(hero, "ultimate"), nil, strike+3, "梵天在连击前开启绝技，命中后永久增加火焰负载")
	}
	for _, c := range skills {
		if c == nil {
			continue
		}
		o := d.options[c.ID]
		donor = donor || fireDonor(c) > 0 && (c.Horizontal || c.Number == "3121107")
		recipient = recipient || fireRecipient(c) > 0 && fireDonor(c) == 0
		if c.Number == firePassion && o.CanCast && d.You.DeckCount > 0 && chain && d.fireVolley(o.UseCost, first) >= 2 {
			moves.add(dawnCast(c, game.DecisionTarget{Type: "none"}, nil, nil), o.UseCost, strike+2, "先释放激情之火，让后续命中补充手牌")
		}
	}
	for _, c := range d.You.Equipment {
		if c != nil && c.Number == "2021003" && !c.Horizontal && d.options[c.ID].CanPerTurn && volley == 0 {
			for _, spell := range skills {
				if spell != nil && spell.Horizontal && !spell.Sorcery && !spell.DefenseOnly && sum(d.options[spell.ID].UseCost) < 3 && d.payable(d.options[spell.ID].UseCost) {
					moves.add(dawnAbility(c, "per_turn"), nil, 352, "随心魔杖重置低费法术")
					break
				}
			}
		}
	}
	for _, c := range d.You.Hand {
		if c == nil || c.Scroll {
			continue
		}
		score := plan.body(d.state, c)
		switch c.Number {
		case "1121109":
			// After setup, keep the planned opener (including its boosts)
			// and a second shot affordable before paying for the rider.
			if (armed || drawing) && chain && d.fireVolley(c.Cost, first) < 2 {
				continue
			}
			if d.fireVolley(c.Cost, nil) > 0 && strike < 1000 {
				score = max(score, strike+1)
			} else if d.companions > 1 {
				continue
			}
		case "1111001":
			if ownTurn(d.state) < 3 {
				score -= 60
			}
		case "1011002":
			if ownTurn(d.state) < 5 {
				score -= 60
			}
		case "2021003":
			if !recipient {
				continue
			}
		case "2111002":
			if d.fireVolley(c.Cost, nil) < 1 {
				continue
			}
		case offeringTorch:
			// This is specific to the tournament recipe. Upstream brahma has
			// neither this item nor Primal Flame, so only trade a real donor.
			if !donor || !recipient {
				continue
			}
			score = 790
		}
		d.deployContender(moves, c, score)
	}
	priority := plan.learnScores(d)
	stage := planStage(d.state)
	for id := range priority {
		priority[id] += fireSkillPreference[id][stage] * fireTuning.learn / 100
	}
	if _, ok := priority[fireBall]; ok && stage == 0 && dawnFind(skills, fireBall) == nil {
		priority[fireBall] += fireTuning.opening
	}
	// Local tournament cards. Reserve a sacrificial skill for Primal Flame
	// and make a cheap receiver available before spending the torch.
	hasOther, hasFodder := d.primalFuel("")
	// There is no optional/mandatory flag before the first prayer. Prepare
	// fuel before learning Primal Flame over a board of core spells.
	prepare := !growing && hasOther && !hasFodder && dawnFind(d.You.Pool, primalFlame) != nil
	if prepare {
		delete(priority, primalFlame)
	} else if !growing && corrosionSpells(d.You) > 0 {
		priority[primalFlame] += 140
	}
	if (growing || prepare) && !hasFodder {
		priority["3121103"] += 185
	} else {
		delete(priority, "3121103")
	}
	if dawnFind(d.You.Hand, offeringTorch) != nil {
		priority["3121107"] += 70
	}
	if d.You.DeckCount > 0 && (growing || volley >= 2) {
		priority[firePassion] += fireTuning.passion
	}
	d.contenderLearn(moves, cycled, priority)
}
