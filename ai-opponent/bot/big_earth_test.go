package bot

import (
	"testing"

	"eraofarcane/game"
)

func TestBigEarthShiftsFromGrowthToAreaAttack(t *testing.T) {
	d := corrosionPosition{bigEarth: true, partners: 2, strongest: 3}
	d.You.DeckCount = 10
	d.Number = 2
	d.economy.Load = 8
	growth := &card{Number: corGrowth, Sorcery: true}
	insight := &card{Number: corInsight, Sorcery: true}
	reset := &card{Number: corReset, Sorcery: true}
	resonance := &card{Number: earthResonance, PrintedAttack: 1, Power: 9}
	if d.earthLearn(growth) <= d.earthLearn(resonance) || d.earthLearn(reset) == 0 {
		t.Fatal("an undeveloped board needs growth and refresh first")
	}
	d.Number = 5
	if d.earthLearn(resonance) > d.earthLearn(growth) {
		t.Fatal("a late turn alone is insufficient to switch to attacks")
	}
	d.preparing, d.economy.Load, d.strongest = true, 15, 6
	if d.earthLearn(resonance) <= d.earthLearn(reset) || d.earthLearn(reset) <= d.earthLearn(growth) {
		t.Fatal("learn the area spell and keep the reset over early growth")
	}
	d.You.Skills = []*card{resonance, {Number: corEcho}, {Number: corStrike}, {Number: corShaker}, reset}
	if d.earthLearn(&card{Number: corRock}) <= d.earthLearn(reset)+65 {
		t.Fatal("a full board needs the fifth combat spell")
	}
	d.You.DeckCount = 0
	d.You.Units[0][0] = &card{Number: corLizard}
	if d.earthLearn(insight) != 0 {
		t.Fatal("no cards to draw and no space for a lizard split")
	}
}

func TestBigEarthKeepsFireDefensePlan(t *testing.T) {
	d := corrosionPosition{bigEarth: true, partners: 2, strongest: 5}
	d.Number = 5
	d.economy.Load = 16
	d.Opponent.Hero = &card{Category: "火"}
	strike := &card{Number: corStrike}
	if got := d.earthSkillPriority(strike, 480); got != 480 {
		t.Fatalf("changed the fire matchup priority to %d", got)
	}
	d.Opponent.Hero.Category = "光"
	if got := d.earthSkillPriority(strike, 480); got <= 480 {
		t.Fatalf("expected higher attack priority with a developed board, got %d", got)
	}
	d.underFire = true
	if got := d.earthSkillPriority(strike, 950); got != 950 {
		t.Fatalf("overrode urgent first defense with %d", got)
	}
}

func TestBigEarthCommunionFundsMediumAndRefresh(t *testing.T) {
	e, p := contenderTable(t, BigEarthProfileID)
	ps := e.State.Players[0]
	e.State.TurnNumber = 4
	deer := put(t, e, corDeer, 0, 0, 2)
	donor := put(t, e, "1421005", 0, 2, 2)
	put(t, e, corEcho, 0, 0, 0)
	ps.Hand = []*game.CardInstance{dawnTestCard(corCommunion, 0)}
	p.commitOffense()
	playDawnDecision(t, e, p, 0, "consume")
	if deer.IsHorizontal || donor.IsHorizontal {
		t.Fatal("cannot pay with the two intended partners")
	}
	playDawnDecision(t, e, p, 0, "use_item")
	playDawnDecision(t, e, p, 0, "resolve_action")
	if deer.ElementsGainSet["地"] != 5 || sum(donor.ElementsGainSet) != 0 {
		t.Fatal("expected both loads on the deer")
	}
	playDawnDecision(t, e, p, 0, "consume")
	if !deer.IsHorizontal {
		t.Fatal("collect the deer's load before the medium trigger")
	}
	playDawnDecision(t, e, p, 0, "cast_spell")
	if e.State.Phase == game.PhaseDefenseWindow {
		if err := e.HandleAction(1, action("no_defend", nil)); err != nil {
			t.Fatal(err)
		}
	}
	if deer.IsHorizontal || deer.UsedThisTurn == 0 {
		t.Fatal("medium did not ready the concentrated load")
	}
}
