package bot

import (
	"testing"

	"eraofarcane/game"
)

func TestFireOpensWithFireball(t *testing.T) {
	e, p := contenderTable(t, TournamentFireProfileID)
	ps := e.State.Players[0]
	ps.Hero.IsHorizontal = true
	ps.Elements["火"] = 2
	ps.SkillPool = []*game.CardInstance{
		dawnTestCard(firePassion, 0), dawnTestCard("3121012", 0), dawnTestCard(fireBall, 0),
	}
	playDawnDecision(t, e, p, 0, "learn_skill")
	if got := ps.Skills[0].Card.Number; got != fireBall {
		t.Fatalf("expected Fireball before setup, learned %s", got)
	}
}

func TestFireSavesSetupForMultipleAttacks(t *testing.T) {
	e, p := contenderTable(t, TournamentFireProfileID)
	ps := e.State.Players[0]
	ps.Elements["火"] = 6
	ball := put(t, e, fireBall, 0, 0, 0)
	ps.Skills[1] = dawnTestCard(firePassion, 0)
	ps.Skills[1].IsHorizontal = false
	d := playDawnDecision(t, e, p, 0, "cast_spell")
	if d.Action.Data["instance_id"] != ball.InstanceID {
		t.Fatalf("spent setup on a single shot: %+v", d)
	}
}

func TestFireRiderKeepsBothShotsAfterSetup(t *testing.T) {
	for _, tc := range []struct {
		name              string
		ultimate, passion bool
		fire              int
	}{
		{"ultimate", true, false, 5},
		{"passion", false, true, 5},
		{"both", true, true, 5},
		{"enough for rider and both attacks", true, true, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, p := contenderTable(t, TournamentFireProfileID)
			ps := e.State.Players[0]
			ps.Hero.IsHorizontal = true
			ps.Hero.UltimateUsed = !tc.ultimate
			ps.Elements["火"] = tc.fire
			ball := put(t, e, fireBall, 0, 0, 0)
			scroll := dawnTestCard("2121003", 0)
			ps.Hand = []*game.CardInstance{dawnTestCard("1121109", 0), scroll}
			ps.Deck = []*game.CardInstance{dawnTestCard("1011002", 0), dawnTestCard("1111001", 0)}
			if tc.passion {
				ps.Skills[1] = dawnTestCard(firePassion, 0)
				ps.Skills[1].IsHorizontal = false
				ps.Elements["火"]++
			}
			if tc.ultimate {
				playDawnDecision(t, e, p, 0, "use_ability")
			}
			if tc.passion {
				playDawnDecision(t, e, p, 0, "cast_spell")
				if ps.Skills[1].Statuses[game.StatusAbilityDuration] == 0 {
					t.Fatal("expected Passion before attacking")
				}
			}
			// Rider costs three, Fireball one and the scroll two.
			if tc.fire == 6 {
				playDawnDecision(t, e, p, 0, "summon")
				playDawnDecision(t, e, p, 0, "resolve_action")
			}
			if d := playDawnDecision(t, e, p, 0, "cast_spell"); d.Action.Data["instance_id"] != ball.InstanceID {
				t.Fatalf("expected Fireball, got %+v", d)
			}
			if e.State.Phase == game.PhaseDefenseWindow {
				if err := e.HandleAction(1, action("no_defend", nil)); err != nil {
					t.Fatal(err)
				}
			}
			if d := playDawnDecision(t, e, p, 0, "use_item"); d.Action.Data["instance_id"] != scroll.InstanceID {
				t.Fatalf("expected the scroll, got %+v", d)
			}
		})
	}
}

func TestFireVolleySharesBudgetAndReservesBoosts(t *testing.T) {
	fire := func(n int) map[string]int { return map[string]int{"火": n} }
	d := dawnPosition{available: fire(4), options: map[string]game.DecisionCard{}}
	for _, id := range []string{"main", "boost", "scroll"} {
		c := &card{ID: id, Category: "火", Scroll: id == "scroll"}
		if c.Scroll {
			d.You.Hand = append(d.You.Hand, c)
		} else {
			d.You.Skills = append(d.You.Skills, c)
		}
		d.options[id] = game.DecisionCard{
			CanCast: true, CanUseItem: true,
			Targets: []game.DecisionTarget{{Damage: 1, Cost: fire(1)}},
		}
	}
	var attacks dawnMoves
	attacks.add(dawnCast(d.You.Skills[0], game.DecisionTarget{}, nil, []string{"boost"}), fire(2), 1, "")
	if got := d.fireVolley(fire(1), &attacks[0]); got != 2 {
		t.Fatalf("expected a boosted hit and a scroll, got %d attacks", got)
	}
	if got := d.fireVolley(fire(2), &attacks[0]); got != 1 {
		t.Fatalf("setup left no fire for the scroll, got %d attacks", got)
	}
	if got := d.fireVolley(fire(3), &attacks[0]); got != 0 {
		t.Fatalf("setup left too little fire to pay for the boosted hit, got %d attacks", got)
	}
	d.You.Hand[0].Number = "2121112"
	if got := d.fireVolley(nil, &attacks[0]); got != 1 {
		t.Fatalf("counted an area scroll the attack plan would hold, got %d attacks", got)
	}
	d.You.Hand[0].Number = "2121011"
	delete(d.options, "scroll")
	if got := d.fireVolley(nil, &attacks[0]); got != 1 {
		t.Fatalf("reused main, boost or unavailable scroll, got %d attacks", got)
	}
}

func TestPrimalFlameExilesSpentPassionAndPreservesReadySpells(t *testing.T) {
	p := Policy{profile: TournamentFireProfileID}
	s := state{Pending: &pending{Type: "primal_divine_flame_exile", Max: 1}}
	s.You.DeckCount = 10
	passion := &card{ID: "passion", Number: firePassion, Sorcery: true}
	s.You.Skills = []*card{{ID: "ray", Number: "3121003"}, passion}
	for _, c := range s.You.Skills {
		s.Pending.Candidates = append(s.Pending.Candidates, map[string]any{"instance_id": c.ID})
	}
	for _, spent := range []bool{false, true} {
		passion.Horizontal = spent
		d, ok := p.contenderChoice(s, nil)
		if !ok {
			d = p.choose(s, nil)
		}
		ids, ok := d.Action.Data["selected"].([]any)
		if !ok || (spent && (len(ids) != 1 || ids[0] != passion.ID)) || (!spent && len(ids) != 0) {
			t.Fatalf("spent=%v, unexpected sacrifice: %+v", spent, d)
		}
	}
}

func TestPrimalFlameOnlyCoreSpellFollowsServerMinimum(t *testing.T) {
	e, p := contenderTable(t, TournamentFireProfileID)
	ps := e.State.Players[0]
	flame := put(t, e, primalFlame, 0, 0, 0)
	ball := dawnTestCard(fireBall, 0)
	ball.AttackBonus = 3
	ps.Skills[1] = ball
	e.State.CurrentTurn = 1
	ps.SkipNextDraw = true
	if err := e.HandleAction(1, action("end_turn", nil)); err != nil {
		t.Fatal(err)
	}
	pa := e.State.PendingAction
	if pa == nil || pa.Type != "primal_divine_flame_exile" {
		t.Fatalf("expected Primal Flame prayer, got %+v", pa)
	}
	d := playDawnDecision(t, e, p, 0, "resolve_action")
	if pa.MinSelect == 0 {
		if ps.Skills[1] != ball || flame.AttackBonus != 0 {
			t.Fatalf("optional prayer should preserve the buffed Fireball: %+v", d)
		}
	} else if ps.Skills[1] != nil || flame.AttackBonus != 1 || flame.PowerBonus != 2 {
		t.Fatalf("mandatory prayer failed to spend the only legal spell: %+v", d)
	}
}

func TestPrimalFlameForcedChoiceProtectsBuffedAttacks(t *testing.T) {
	p := Policy{profile: TournamentFireProfileID}
	s := state{Pending: &pending{Type: "primal_divine_flame_exile", Min: 1, Max: 1}}
	s.You.Skills = []*card{
		{ID: "ball", Number: fireBall, Category: "火", PrintedAttack: 1, Attack: 4},
		{ID: "ray", Number: "3121003", Category: "火", PrintedAttack: 1, Attack: 1},
		{ID: "prayer", Number: "3121103", Category: "火", Sorcery: true},
	}
	for _, c := range s.You.Skills {
		s.Pending.Candidates = append(s.Pending.Candidates, map[string]any{"instance_id": c.ID})
	}
	for _, want := range []string{"prayer", "ray", "ball"} {
		d, ok := p.contenderChoice(s, nil)
		ids, _ := d.Action.Data["selected"].([]any)
		if !ok || len(ids) != 1 || ids[0] != want {
			t.Fatalf("expected one mandatory exile of %s, got %+v", want, d)
		}
		s.Pending.Candidates = s.Pending.Candidates[:len(s.Pending.Candidates)-1]
	}
}

func TestPrimalFlameLearnsFuelBeforeRiskingFireball(t *testing.T) {
	e, p := contenderTable(t, TournamentFireProfileID)
	ps := e.State.Players[0]
	ps.Hero.IsHorizontal = true
	ps.Elements["火"] = 12
	ball := put(t, e, fireBall, 0, 0, 0)
	ball.AttackBonus, ball.IsHorizontal = 3, true
	ps.SkillPool = []*game.CardInstance{dawnTestCard(primalFlame, 0)}
	if d := next(t, e, p, 0); d.Action.Action == "learn_skill" {
		t.Fatalf("risked the only buffed Fireball: %+v", d)
	}
	ps.SkillPool = append(ps.SkillPool, dawnTestCard("3121103", 0))
	playDawnDecision(t, e, p, 0, "learn_skill")
	if ps.Skills[1].Card.Number != "3121103" {
		t.Fatal("expected a willing sacrifice before learning Primal Flame")
	}
	playDawnDecision(t, e, p, 0, "learn_skill")
	if ps.Skills[2].Card.Number != primalFlame {
		t.Fatal("did not learn Primal Flame after preparing fuel")
	}
}

func TestPrimalFlameCannotLearnByReplacingItsOnlyFuel(t *testing.T) {
	d := dawnPosition{options: map[string]game.DecisionCard{
		"flame": {CanLearn: true, LearnReplacementIDs: []string{"prayer", "ball"}},
	}}
	d.You.SkillSlots = 2
	d.You.Skills = []*card{
		{ID: "ball", Number: fireBall, Category: "火", PrintedAttack: 1, Attack: 4},
		{ID: "prayer", Number: "3121103", Category: "火", Sorcery: true},
	}
	d.You.Pool = []*card{{ID: "flame", Number: primalFlame}}
	var moves dawnMoves
	d.contenderLearn(&moves, nil, map[string]int{primalFlame: 500})
	if len(moves) != 0 {
		t.Fatalf("replacement leaves only the buffed Fireball to exile: %+v", moves)
	}
}
