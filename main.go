// main.go
package main

import (
	"fmt"
	"math/rand"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Skill upgrade system
type SkillUpgrade struct {
	Level             int
	PowerBonus        int
	CostReduction     int
	CooldownReduction int
	EffectBonus       int // Bonus to effect potency/duration
}

// Player skill data
type PlayerSkill struct {
	ID         int
	Level      int
	IsUnlocked bool
	Upgrades   []SkillUpgrade
}

// Skill tree categories
type SkillCategory int

const (
	CategoryCombat SkillCategory = iota
	CategoryMagic
	CategoryUtility
)

// Skill tree entry
type SkillTreeEntry struct {
	SkillID       int
	Category      SkillCategory
	UnlockCost    int
	Prerequisites []int // Required skill IDs
	Description   string
}

type EffectType int

const (
	EffectPoison EffectType = iota
	EffectParalysis
	EffectBleed
	EffectBurn       // Burn effect
	EffectHemorrhage // Combination effect (Burn + Bleed)
	EffectToxicShock // Combination effect (Poison + Paralysis)
)

var effectTypeToString = map[EffectType]string{
	EffectPoison:     "poison effect",
	EffectParalysis:  "paralysis effect",
	EffectBleed:      "bleed effect",
	EffectBurn:       "burn effect",
	EffectHemorrhage: "hemorrhage effect",
	EffectToxicShock: "toxic shock effect",
}

func (e EffectType) String() string {
	return effectTypeToString[e]
}

// Struct for skill effects
type SkillEffect struct {
	Type        EffectType
	Duration    int
	TriggerTurn int // Used for effects like poison (e.g., trigger on 3rd turn)
	Potency     int // e.g., damage for poison or % skip chance for paralysis
	TurnsLeft   int // Used at runtime
	StackCount  int // Track how many times this effect has stacked
}

// Effect interaction rules
type EffectInteraction struct {
	Effect1     EffectType
	Effect2     EffectType
	ResultType  EffectType
	ResultPower int // Multiplier for combined potency
}

// Define effect interactions
var effectInteractions = []EffectInteraction{
	{EffectBurn, EffectBleed, EffectHemorrhage, 150},       // Burn + Bleed = Hemorrhage (1.5x damage)
	{EffectBleed, EffectBurn, EffectHemorrhage, 150},       // Order doesn't matter
	{EffectPoison, EffectParalysis, EffectToxicShock, 120}, // Poison + Paralysis = Toxic Shock (1.2x effect)
	{EffectParalysis, EffectPoison, EffectToxicShock, 120}, // Order doesn't matter
}

type SkillType int

const (
	SkillAttack SkillType = iota
	SkillHeal
	SkillBuff
)

type Skill struct {
	ID          int
	Name        string
	Type        SkillType
	Power       int
	Description string
	Cost        int
	Cooldown    int
	Effects     []SkillEffect
}

type ComboKey struct {
	PrevID int
	CurrID int
}

type ComboRule struct {
	ResultName        string
	ResultDescription string
	// If true, add previous skill's Power as bonus.
	BonusPrevPower bool
	FlatPowerBonus int
}

var comboRules = map[ComboKey]ComboRule{
	// Strike -> Power Strike = Fatal Combo
	{PrevID: 1, CurrID: 2}: {
		ResultName:        "Fatal Combo",
		ResultDescription: "Combo: Strike → Power Strike",
		BonusPrevPower:    true,
	},
}

func interruptSkillSequence(c *Character) {
	c.HasLastSkill = false
}

func resolveCombo(user *Character, skill Skill) (resolved Skill, triggered bool, prev Skill) {
	if !user.HasLastSkill {
		return skill, false, Skill{}
	}

	prevSkill := user.LastSkillUsed
	rule, ok := comboRules[ComboKey{PrevID: prevSkill.ID, CurrID: skill.ID}]
	if !ok {
		return skill, false, prevSkill
	}

	resolved = skill
	resolved.Name = rule.ResultName
	resolved.Description = rule.ResultDescription
	if rule.BonusPrevPower {
		resolved.Power += prevSkill.Power
	}
	resolved.Power += rule.FlatPowerBonus
	return resolved, true, prevSkill
}

// Global skill pool
var skillPool = map[int]Skill{
	1: {1, "Strike", SkillAttack, 10, "A basic melee attack", 0, 1, []SkillEffect{}},
	2: {2, "Power Strike", SkillAttack, 35, "A powerful melee strike that deals heavy damage", 10, 3, []SkillEffect{}},
	3: {3, "Heal", SkillHeal, 25, "Restore health using magical energy", 15, 3, []SkillEffect{}},
	4: {4, "Battle Rage", SkillBuff, 10, "Enter a rage state, boosting attack power for 3 turns", 25, 4, []SkillEffect{}},
	5: {5, "Slime Attack", SkillAttack, 15, "A gooey attack that sticks to enemies", 0, 1, []SkillEffect{}},
	6: {6, "Acid Spit", SkillAttack, 25, "Spit corrosive acid at the target", 10, 3,
		[]SkillEffect{{Type: EffectPoison, Duration: 3, TriggerTurn: 3, Potency: 20}}},
	7: {7, "Regenerate", SkillHeal, 20, "Slowly regenerate health over time", 10, 4, []SkillEffect{}},
	8: {8, "Stab", SkillAttack, 20, "A quick stabbing attack with a sharp weapon", 0, 1, []SkillEffect{}},
	9: {9, "Poison Blade", SkillAttack, 30, "Attack with a poisoned weapon", 15, 3,
		[]SkillEffect{{Type: EffectPoison, Duration: 3, TriggerTurn: 3, Potency: 40}}},
	10: {10, "War Cry", SkillBuff, 8, "Let out a battle cry to boost attack power", 10, 4, []SkillEffect{}},
	11: {11, "Bite", SkillAttack, 10, "A savage bite attack", 0, 1, []SkillEffect{}},
	12: {12, "Slash", SkillAttack, 25, "A slashing attack with claws or weapons", 20, 3,
		[]SkillEffect{{Type: EffectBleed, Duration: 3, Potency: 5}}},
	13: {13, "Howl", SkillBuff, 8, "Howl to intimidate enemies and boost attack", 20, 4, []SkillEffect{}},
	14: {14, "Trickery", SkillAttack, 5, "Use cunning tricks to confuse and damage enemies", 5, 1,
		[]SkillEffect{{Type: EffectParalysis, Duration: 2, Potency: 40}}},
	15: {15, "Mischief", SkillBuff, 5, "Cause mischief to increase agility and speed", 10, 4, []SkillEffect{}},
	16: {16, "Arrow Shot", SkillAttack, 15, "Fire a precise arrow at the target", 0, 1, []SkillEffect{}},
	17: {17, "Poison Arrow", SkillAttack, 20, "Fire an arrow tipped with deadly poison", 10, 3,
		[]SkillEffect{{Type: EffectPoison, Duration: 3, TriggerTurn: 3, Potency: 40}}},
	18: {18, "Tunnel", SkillBuff, 5, "Quickly dig a tunnel to evade attacks", 5, 3, []SkillEffect{}},
	19: {19, "Claw", SkillAttack, 10, "Rake with sharp claws", 0, 1, []SkillEffect{}},
	20: {20, "Undead Stamina", SkillBuff, 10, "Draw upon undead energy to boost endurance", 0, 5, []SkillEffect{}},
	21: {21, "Club Smash", SkillAttack, 25, "Deliver a crushing blow with a heavy club", 0, 1, []SkillEffect{}},
	22: {22, "Berserker Rage", SkillBuff, 15, "Enter a berserker state for massive attack boost", 20, 5, []SkillEffect{}},
	23: {23, "Intimidate", SkillAttack, 35, "Strike fear into enemies with a terrifying attack", 10, 2,
		[]SkillEffect{{Type: EffectParalysis, Duration: 2, Potency: 65}}},
	24: {24, "Dark Bolt", SkillAttack, 30, "Launch a bolt of dark magical energy", 15, 2, []SkillEffect{}},
	25: {25, "Shadow Heal", SkillHeal, 35, "Use dark magic to restore health", 25, 4, []SkillEffect{}},
	26: {26, "Curse", SkillAttack, 40, "Cast a powerful curse to damage enemies", 30, 3,
		[]SkillEffect{{Type: EffectParalysis, Duration: 5, Potency: 35}}},
	27: {27, "Troll Smash", SkillAttack, 30, "A devastating smash attack with incredible force", 0, 2, []SkillEffect{}},
	28: {28, "Roar", SkillBuff, 10, "Let out a mighty roar to boost combat prowess", 15, 3, []SkillEffect{}},
	29: {29, "Fire Breath", SkillAttack, 50, "Breathe intense flames at enemies", 30, 5,
		[]SkillEffect{{Type: EffectBurn, Duration: 4, Potency: 12}}}, // Fire Breath causes burn
	30: {30, "Claws", SkillAttack, 40, "Rake with massive dragon claws", 20, 3,
		[]SkillEffect{{Type: EffectBleed, Duration: 4, Potency: 8}}}, // Enhanced with bleed
	31: {31, "Fly", SkillBuff, 20, "Take to the air to boost evasion capabilities", 25, 4, []SkillEffect{}},
	32: {32, "Raise Dead", SkillBuff, 30, "Summon undead minions to aid in battle", 25, 5, []SkillEffect{}},
	33: {33, "Life Drain", SkillAttack, 40, "Drain the life force from enemies", 30, 4,
		[]SkillEffect{{Type: EffectBleed, Duration: 5, Potency: 15}}},
	34: {34, "Dark Shield", SkillBuff, 20, "Create a shield of dark energy for protection", 20, 3, []SkillEffect{}},
	// Additional skills with burn effects
	35: {35, "Flame Strike", SkillAttack, 28, "A fiery melee attack that burns enemies", 12, 2,
		[]SkillEffect{{Type: EffectBurn, Duration: 3, Potency: 8}}},
	36: {36, "Molten Weapon", SkillBuff, 12, "Enchant weapon with fire for burning attacks", 20, 4,
		[]SkillEffect{{Type: EffectBurn, Duration: 2, Potency: 6}}}, // Self-buff that adds burn to attacks
	998: {998, "1HKO", SkillAttack, 999, "Debug skill", 0, 1, []SkillEffect{}},     // debug skills
	999: {999, "Omega Heal", SkillHeal, 999, "Debug skill", 0, 1, []SkillEffect{}}, //debug skills
}

func getSkill(id int) Skill {
	if skill, exists := skillPool[id]; exists {
		skill.ID = id
		return skill
	}
	// Return default skill if ID not found
	return Skill{ID: 1, Name: "Strike", Type: SkillAttack, Power: 10, Description: "A basic attack", Cost: 0, Cooldown: 1}
}

type Character struct {
	Name             string
	HP               int
	MaxHP            int
	Mana             int
	MaxMana          int
	Attack           int
	BaseAttack       int
	AttackBuff       int
	BuffTurns        int
	Speed            int // Speed stat
	BaseSpeed        int // Base speed for buff calculations
	SpeedBuff        int // Speed buff amount
	Level            int
	Experience       int
	ExperienceToNext int
	Gold             int
	SkillPoints      int // Skill points for upgrades
	Img              rl.Texture2D
	SkillIDs         []int
	PlayerSkills     map[int]PlayerSkill // Player's skill data
	SkillCooldowns   map[int]int
	ActiveEffects    []SkillEffect
	HasLastSkill     bool
	LastSkillUsed    Skill
}

type EnemyTemplate struct {
	Name       string
	HP         int
	Mana       int
	Attack     int
	Speed      int
	SkillIDs   []int
	ExpReward  int
	GoldReward int
	Difficulty float64
}

// Turn queue entry
type TurnEntry struct {
	Character  *Character
	IsPlayer   bool
	Initiative int
}

var (
	previousTurn      TurnEntry
	gameState         = "start" // start, battle, win, lose, levelup
	player            Character
	enemy             Character
	selectedSkill     = 0
	showSkills        = false
	turnDelay         = 0
	battleCount       = 0
	enemyTemplates    []EnemyTemplate
	battleLog         []string
	turnQueue         []TurnEntry                       // Turn queue system
	currentTurnIndex  int                               // Current turn in queue
	skillTree         []SkillTreeEntry                  // Skill tree
	showSkillTree                      = false          // Show skill tree UI
	selectedTreeSkill                  = 0              // Selected skill in tree
	skillTreeCategory                  = CategoryCombat // Current category
	skillScrollOffset int              = 0
)

// Initialize skill tree
func initializeSkillTree() {
	skillTree = []SkillTreeEntry{
		// Combat Skills
		{1, CategoryCombat, 0, []int{}, "Basic melee attack - always available"},
		{2, CategoryCombat, 1, []int{1}, "Powerful strike - requires Strike"},
		{8, CategoryCombat, 1, []int{1}, "Quick stabbing attack"},
		{12, CategoryCombat, 2, []int{8}, "Bleeding slash attack"},
		{35, CategoryCombat, 3, []int{2}, "Fiery melee attack"},
		{23, CategoryCombat, 4, []int{2, 12}, "Intimidating strike"},

		// Magic Skills
		{3, CategoryMagic, 1, []int{}, "Basic healing magic"},
		{6, CategoryMagic, 2, []int{}, "Acid attack with poison"},
		{9, CategoryMagic, 3, []int{6}, "Poisoned weapon attack"},
		{17, CategoryMagic, 2, []int{}, "Poisoned arrow"},
		{24, CategoryMagic, 4, []int{6, 9}, "Dark magic bolt"},
		{25, CategoryMagic, 3, []int{3}, "Advanced healing"},
		{26, CategoryMagic, 5, []int{24}, "Powerful curse"},
		{29, CategoryMagic, 6, []int{35}, "Dragon's fire breath"},

		// Utility Skills
		{4, CategoryUtility, 2, []int{}, "Combat rage buff"},
		{10, CategoryUtility, 1, []int{}, "Attack boost cry"},
		{14, CategoryUtility, 2, []int{}, "Paralyzing trickery"},
		{15, CategoryUtility, 1, []int{14}, "Speed boost mischief"},
		{18, CategoryUtility, 2, []int{}, "Evasion tunnel"},
		{22, CategoryUtility, 4, []int{4}, "Berserker rage"},
		{36, CategoryUtility, 3, []int{35}, "Fire weapon enchant"},
	}
}

// Get skill upgrades for a skill
func getSkillUpgrades(skillID int) []SkillUpgrade {
	switch skillID {
	case 1: // Strike
		return []SkillUpgrade{
			{1, 3, 0, 0, 0},
			{2, 5, 0, 0, 0},
			{3, 8, 0, 0, 0},
		}
	case 2: // Power Strike
		return []SkillUpgrade{
			{1, 8, 2, 0, 0},
			{2, 15, 3, 1, 0},
			{3, 25, 5, 1, 0},
		}
	case 3: // Heal
		return []SkillUpgrade{
			{1, 5, 2, 0, 0},
			{2, 10, 3, 1, 0},
			{3, 18, 5, 1, 0},
		}
	case 6: // Acid Spit
		return []SkillUpgrade{
			{1, 5, 2, 0, 5},
			{2, 10, 3, 1, 10},
			{3, 18, 5, 1, 15},
		}
	case 12: // Slash
		return []SkillUpgrade{
			{1, 5, 3, 0, 2},
			{2, 10, 5, 1, 4},
			{3, 18, 8, 1, 6},
		}
	case 35: // Flame Strike
		return []SkillUpgrade{
			{1, 6, 2, 0, 3},
			{2, 12, 4, 1, 5},
			{3, 20, 6, 1, 8},
		}
	default:
		// Default upgrades for other skills
		return []SkillUpgrade{
			{1, 3, 1, 0, 2},
			{2, 6, 2, 0, 4},
			{3, 10, 3, 1, 6},
		}
	}
}

// Get modified skill with upgrades applied
func getUpgradedSkill(skillID int, playerSkill PlayerSkill) Skill {
	baseSkill := getSkill(skillID)

	if !playerSkill.IsUnlocked || playerSkill.Level == 0 {
		return baseSkill
	}

	upgrades := getSkillUpgrades(skillID)
	if playerSkill.Level > len(upgrades) {
		return baseSkill
	}

	upgrade := upgrades[playerSkill.Level-1]

	// Apply upgrades
	baseSkill.Power += upgrade.PowerBonus
	baseSkill.Cost = max(0, baseSkill.Cost-upgrade.CostReduction)
	baseSkill.Cooldown = max(1, baseSkill.Cooldown-upgrade.CooldownReduction)

	// Upgrade effects
	for i := range baseSkill.Effects {
		baseSkill.Effects[i].Potency += upgrade.EffectBonus
		baseSkill.Effects[i].Duration += upgrade.EffectBonus / 5 // Small duration bonus
	}

	return baseSkill
}

func main() {
	rl.InitWindow(800, 600, "Turn-Based Combat - Go + raylib")
	rl.SetTargetFPS(60)

	initializeEnemyTemplates()
	initializePlayer()
	initializeSkillTree() // Initialize skill tree

	for !rl.WindowShouldClose() {
		update()

		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)

		switch gameState {
		case "start":
			battleLog = []string{}
			drawStartScreen()
		case "battle":
			drawBattle()
		case "win":
			drawWinScreen()
		case "lose":
			drawEndScreen("You Lose!")
		case "levelup":
			drawLevelUpScreen()
		}

		rl.EndDrawing()
	}

	rl.CloseWindow()
}

func initializePlayer() {
	player = Character{
		Name:             "Player",
		HP:               100,
		MaxHP:            100,
		Mana:             50,
		MaxMana:          50,
		Attack:           10,
		BaseAttack:       10,
		Speed:            15,
		BaseSpeed:        15,
		Level:            1,
		Experience:       0,
		ExperienceToNext: 100,
		Gold:             0,
		SkillPoints:      3, // Start with some skill points
		SkillIDs:         []int{1, 2},
		PlayerSkills:     make(map[int]PlayerSkill), // Initialize skill data
		SkillCooldowns:   make(map[int]int),
	}

	// Initialize starting skill
	player.PlayerSkills[1] = PlayerSkill{
		ID:         1,
		Level:      1,
		IsUnlocked: true,
		Upgrades:   getSkillUpgrades(1),
	}
}

func initializeEnemyTemplates() {
	enemyTemplates = []EnemyTemplate{
		{
			Name:       "Slime",
			HP:         80,
			Mana:       20,
			Attack:     5,
			Speed:      8, // Slow enemy
			SkillIDs:   []int{5, 6, 7},
			ExpReward:  50,
			GoldReward: 25,
			Difficulty: 1,
		},
		{
			Name:       "Goblin",
			HP:         100,
			Mana:       30,
			Attack:     5,
			Speed:      13, // Medium speed
			SkillIDs:   []int{8, 9, 14, 10},
			ExpReward:  75,
			GoldReward: 40,
			Difficulty: 1,
		},
		{
			Name:       "Wolf",
			HP:         120,
			Mana:       40,
			Attack:     10,
			Speed:      20, // Fast enemy
			SkillIDs:   []int{11, 12, 13},
			ExpReward:  75,
			GoldReward: 40,
			Difficulty: 2,
		},
		{
			Name:       "Forest Imp",
			HP:         60,
			Mana:       20,
			Attack:     1,
			Speed:      25, // Very fast but weak
			SkillIDs:   []int{1, 14, 15},
			ExpReward:  35,
			GoldReward: 15,
			Difficulty: 1,
		},
		{
			Name:       "Skeleton Archer",
			HP:         80,
			Mana:       15,
			Attack:     6,
			Speed:      9, // Slow but ranged
			SkillIDs:   []int{16, 17},
			ExpReward:  50,
			GoldReward: 25,
			Difficulty: 2,
		},
		{
			Name:       "Kobold",
			HP:         90,
			Mana:       5,
			Attack:     7,
			Speed:      14, // Medium speed
			SkillIDs:   []int{18, 11},
			ExpReward:  45,
			GoldReward: 20,
			Difficulty: 2,
		},
		{
			Name:       "Zombie",
			HP:         100,
			Mana:       0,
			Attack:     8,
			Speed:      5, // Very slow undead
			SkillIDs:   []int{19, 20},
			ExpReward:  55,
			GoldReward: 30,
			Difficulty: 3,
		},
		{
			Name:       "Orc Warrior",
			HP:         150,
			Mana:       25,
			Attack:     12,
			Speed:      9, // Slow but powerful
			SkillIDs:   []int{21, 22, 23},
			ExpReward:  100,
			GoldReward: 60,
			Difficulty: 5,
		},
		{
			Name:       "Dark Mage",
			HP:         100,
			Mana:       80,
			Attack:     6,
			Speed:      11, // Medium speed caster
			SkillIDs:   []int{24, 25, 26},
			ExpReward:  120,
			GoldReward: 80,
			Difficulty: 3,
		},
		{
			Name:       "Troll",
			HP:         200,
			Mana:       50,
			Attack:     15,
			Speed:      6, // Very slow but tanky
			SkillIDs:   []int{27, 7, 28},
			ExpReward:  150,
			GoldReward: 90,
			Difficulty: 6,
		},
		{
			Name:       "Dragon",
			HP:         300,
			Mana:       100,
			Attack:     20,
			Speed:      18, // Surprisingly fast for size
			SkillIDs:   []int{29, 30, 31},
			ExpReward:  300,
			GoldReward: 200,
			Difficulty: 10,
		},
		{
			Name:       "Necromancer",
			HP:         150,
			Mana:       120,
			Attack:     10,
			Speed:      13, // Medium speed caster
			SkillIDs:   []int{32, 33, 34},
			ExpReward:  200,
			GoldReward: 150,
			Difficulty: 8,
		},
	}
}

func generateRandomEnemy() Character {
	// Scale enemy difficulty based on battle count
	difficultyMultiplier := 1.0 + float64(battleCount)*0.6

	template := selectEnemy(enemyTemplates, difficultyMultiplier)

	return Character{
		Name:           template.Name,
		HP:             template.HP,
		MaxHP:          template.HP,
		Mana:           template.Mana,
		MaxMana:        template.Mana,
		Attack:         template.Attack,
		BaseAttack:     template.Attack,
		Speed:          template.Speed, // Set enemy speed
		BaseSpeed:      template.Speed, // Set enemy base speed
		SkillIDs:       template.SkillIDs,
		SkillCooldowns: make(map[int]int),
	}
}

// Function to select an enemy based on difficultyMultiplier
func selectEnemy(enemyTemplates []EnemyTemplate, difficultyMultiplier float64) EnemyTemplate {
	// Filter enemies within the desired difficulty range
	var suitableEnemies []EnemyTemplate
	lowerBound := difficultyMultiplier*0.8 - 2
	upperBound := difficultyMultiplier*1.1 + 1

	for _, enemy := range enemyTemplates {
		if enemy.Difficulty >= lowerBound && enemy.Difficulty <= upperBound {
			suitableEnemies = append(suitableEnemies, enemy)
		}
	}

	// If there are suitable enemies, select one randomly
	if len(suitableEnemies) > 0 {
		selectedEnemy := suitableEnemies[rand.Intn(len(suitableEnemies))]
		return selectedEnemy
	}

	// If no suitable enemies, find the closest enemy with difficulty < difficultyMultiplier
	var closestEnemy EnemyTemplate
	minDiff := difficultyMultiplier
	for _, enemy := range enemyTemplates {
		if enemy.Difficulty < difficultyMultiplier && (minDiff-enemy.Difficulty) > 0 {
			closestEnemy = enemy
			minDiff = enemy.Difficulty
		}
	}

	// Scale the closest enemy's difficulty to fit the range
	if closestEnemy.Difficulty > 0 {
		// Adjust the closest enemy's stats to fit the desired difficulty range
		closestEnemy.HP = int(float64(closestEnemy.HP) * difficultyMultiplier / closestEnemy.Difficulty)
		closestEnemy.Mana = int(float64(closestEnemy.Mana) * difficultyMultiplier / closestEnemy.Difficulty)
		closestEnemy.Attack = int(float64(closestEnemy.Attack) * difficultyMultiplier / closestEnemy.Difficulty)
		closestEnemy.Speed = int(float64(closestEnemy.Speed) * difficultyMultiplier / closestEnemy.Difficulty) // Scale speed too
		closestEnemy.ExpReward = int(float64(closestEnemy.ExpReward) * difficultyMultiplier / closestEnemy.Difficulty)
		closestEnemy.GoldReward = int(float64(closestEnemy.GoldReward) * difficultyMultiplier / closestEnemy.Difficulty)
		closestEnemy.Difficulty = difficultyMultiplier
	}

	return closestEnemy
}

// Initialize turn queue based on speed
func initializeTurnQueue() {
	turnQueue = []TurnEntry{}

	// Add multiple turns for each character based on their speed
	// Higher speed = more turns in the queue
	playerTurns := (player.Speed) / 5 // Every 5 speed = 1 extra turn
	enemyTurns := (enemy.Speed) / 5

	// Create turn entries with initiative (speed + random factor)
	for i := 0; i < playerTurns; i++ {
		turnQueue = append(turnQueue, TurnEntry{
			Character:  &player,
			IsPlayer:   true,
			Initiative: player.Speed * enemy.Speed / playerTurns * i,
		})
	}

	for i := 0; i < enemyTurns; i++ {
		turnQueue = append(turnQueue, TurnEntry{
			Character:  &enemy,
			IsPlayer:   false,
			Initiative: player.Speed * enemy.Speed / enemyTurns * i,
		})
	}

	// Sort by initiative (highest first)
	for i := 0; i < len(turnQueue)-1; i++ {
		for j := i + 1; j < len(turnQueue); j++ {
			if turnQueue[i].Initiative < turnQueue[j].Initiative {
				turnQueue[i], turnQueue[j] = turnQueue[j], turnQueue[i]
			}
		}
	}

	currentTurnIndex = 0
}

// Get current turn character
func getCurrentTurn() TurnEntry {
	if len(turnQueue) == 0 {
		initializeTurnQueue()
	}
	return turnQueue[currentTurnIndex]
}

// Advance to next turn
func nextTurn() {
	previousTurn = turnQueue[currentTurnIndex]
	currentTurnIndex++
	if currentTurnIndex >= len(turnQueue) {
		// Regenerate turn queue for next round
		initializeTurnQueue()
	}
}

func checkLevelUp() bool {
	if player.Experience >= player.ExperienceToNext {
		return true
	}
	return false
}

func levelUp() {
	player.Level++
	player.Experience -= player.ExperienceToNext

	// Increase stats
	hpIncrease := 20 + player.Level*5
	manaIncrease := 10 + player.Level*2
	attackIncrease := 2 + player.Level/2
	speedIncrease := 1 + player.Level/3
	skillPointsGained := 2 + player.Level/3 // Gain skill points

	player.MaxHP += hpIncrease
	player.MaxMana += manaIncrease
	player.BaseAttack += attackIncrease
	player.BaseSpeed += speedIncrease
	player.SkillPoints += skillPointsGained // Add skill points
	player.Attack = player.BaseAttack + player.AttackBuff
	player.Speed = player.BaseSpeed + player.SpeedBuff

	// Full heal on level up
	player.HP = player.MaxHP
	player.Mana = player.MaxMana

	// Increase experience needed for next level
	player.ExperienceToNext = 100 + (player.Level-1)*50

	battleLog = append(battleLog, fmt.Sprintf("Gained %d skill points!", skillPointsGained))
}

func update() {
	if turnDelay > 0 {
		turnDelay--
	}

	if turnDelay == 59 {

		// Update buff durations for the character whose turn just ended
		if previousTurn.IsPlayer {
			// Update player buffs when it's enemy's turn
			if player.BuffTurns > 0 {
				player.BuffTurns--
				if player.BuffTurns <= 0 {
					player.Attack = player.BaseAttack
					player.AttackBuff = 0
					player.Speed = player.BaseSpeed
					player.SpeedBuff = 0
				}
			}
			// Update player cooldowns
			for skillID, cooldown := range player.SkillCooldowns {
				if cooldown > 0 {
					player.SkillCooldowns[skillID] = cooldown - 1
				}
			}
		} else {
			// Update enemy buffs when it's player's turn
			if enemy.BuffTurns > 0 {
				enemy.BuffTurns--
				if enemy.BuffTurns <= 0 {
					enemy.Attack = enemy.BaseAttack
					enemy.AttackBuff = 0
					enemy.Speed = enemy.BaseSpeed
					enemy.SpeedBuff = 0
				}
			}
			// Update enemy cooldowns
			for skillID, cooldown := range enemy.SkillCooldowns {
				if cooldown > 0 {
					enemy.SkillCooldowns[skillID] = cooldown - 1
				}
			}
		}

		// Regenerate mana
		if player.Mana < player.MaxMana {
			player.Mana += 1
		}
		if enemy.Mana < enemy.MaxMana {
			enemy.Mana += 1
		}
	}

	if turnDelay == 1 && gameState == "battle" {
		applyEffects(&player)
		applyEffects(&enemy)

		// Clamp HP after effect ticks
		if player.HP < 0 {
			player.HP = 0
		}
		if enemy.HP < 0 {
			enemy.HP = 0
		}

		// Resolve win/lose from effect damage
		if player.HP <= 0 {
			gameState = "lose"
			showSkills = false
			turnDelay = 0
		} else if enemy.HP <= 0 {
			gameState = "win"
			showSkills = false
			turnDelay = 0
		}
	}
}

// Check for effect interactions and apply them
func checkEffectInteractions(target *Character, newEffect SkillEffect) {
	for _, interaction := range effectInteractions {
		// Check if the new effect can interact with existing effects
		if newEffect.Type == interaction.Effect1 {
			for i, existingEffect := range target.ActiveEffects {
				if existingEffect.Type == interaction.Effect2 {
					// Create the combined effect
					combinedEffect := SkillEffect{
						Type:        interaction.ResultType,
						Duration:    max(newEffect.Duration, existingEffect.Duration) + 1, // Slightly longer duration
						TriggerTurn: min(newEffect.TriggerTurn, existingEffect.TriggerTurn),
						Potency:     (newEffect.Potency + existingEffect.Potency) * interaction.ResultPower / 100,
						TurnsLeft:   max(newEffect.Duration, existingEffect.Duration) + 1,
						StackCount:  1,
					}

					// Remove the existing effect that was combined
					target.ActiveEffects = append(target.ActiveEffects[:i], target.ActiveEffects[i+1:]...)

					// Add the combined effect
					target.ActiveEffects = append(target.ActiveEffects, combinedEffect)

					battleLog = append(battleLog, fmt.Sprintf("%s's effects combine into %s!",
						target.Name, interaction.ResultType.String()))
					return // Exit after first interaction
				}
			}
		}
	}

	// If no interaction occurred, check for stacking
	stackEffect(target, newEffect)
}

// Handle effect stacking
func stackEffect(target *Character, newEffect SkillEffect) {
	for i, existingEffect := range target.ActiveEffects {
		if existingEffect.Type == newEffect.Type {
			// Stack the effect
			stackedEffect := existingEffect
			stackedEffect.StackCount++

			// Different stacking rules for different effects
			switch newEffect.Type {
			case EffectPoison:
				// Poison stacks by extending duration and slightly increasing potency
				stackedEffect.Duration = max(existingEffect.Duration, newEffect.Duration) + 1
				stackedEffect.TurnsLeft = max(existingEffect.TurnsLeft, newEffect.TurnsLeft) + 1
				stackedEffect.Potency = existingEffect.Potency + (newEffect.Potency / 2) // 50% additional potency

			case EffectBleed:
				// Bleed stacks by increasing damage per turn
				stackedEffect.Duration = max(existingEffect.Duration, newEffect.Duration)
				stackedEffect.TurnsLeft = max(existingEffect.TurnsLeft, newEffect.TurnsLeft)
				stackedEffect.Potency = existingEffect.Potency + (newEffect.Potency / 3) // 1 third damage stacking

			case EffectBurn:
				// Burn stacks by increasing damage and extending duration
				stackedEffect.Duration = max(existingEffect.Duration, newEffect.Duration) + 1
				stackedEffect.TurnsLeft = max(existingEffect.TurnsLeft, newEffect.TurnsLeft) + 1
				stackedEffect.Potency = existingEffect.Potency + (newEffect.Potency * 3 / 4) // 75% additional potency

			case EffectParalysis:
				// Paralysis stacks by increasing chance and extending duration
				stackedEffect.Duration = max(existingEffect.Duration, newEffect.Duration)
				stackedEffect.TurnsLeft = max(existingEffect.TurnsLeft, newEffect.TurnsLeft)
				stackedEffect.Potency = min(95, existingEffect.Potency+(newEffect.Potency/3)) // Cap at 95%

			case EffectHemorrhage:
				// Hemorrhage (combined effect) stacks more powerfully
				stackedEffect.Duration = max(existingEffect.Duration, newEffect.Duration) + 2
				stackedEffect.TurnsLeft = max(existingEffect.TurnsLeft, newEffect.TurnsLeft) + 2
				stackedEffect.Potency = existingEffect.Potency + newEffect.Potency // Full stacking

			case EffectToxicShock:
				// Toxic Shock combines paralysis chance with poison damage
				stackedEffect.Duration = max(existingEffect.Duration, newEffect.Duration) + 1
				stackedEffect.TurnsLeft = max(existingEffect.TurnsLeft, newEffect.TurnsLeft) + 1
				stackedEffect.Potency = existingEffect.Potency + (newEffect.Potency / 2)
			}

			target.ActiveEffects[i] = stackedEffect

			battleLog = append(battleLog, fmt.Sprintf("%s's %s stacks! (Stack: %d)",
				target.Name, newEffect.Type.String(), stackedEffect.StackCount))
			return
		}
	}

	// If no existing effect to stack with, add as new effect
	newEffect.TurnsLeft = newEffect.Duration
	newEffect.StackCount = 1
	target.ActiveEffects = append(target.ActiveEffects, newEffect)
}

func applyEffects(c *Character) {
	currentChar := getCurrentTurn().Character
	newEffects := []SkillEffect{}
	for _, eff := range c.ActiveEffects {
		switch eff.Type {
		case EffectPoison:
			if currentChar.Name == c.Name && eff.TurnsLeft == eff.Duration-eff.TriggerTurn+1 {
				c.HP -= eff.Potency
				battleLog = append(battleLog, fmt.Sprintf("%s takes %d poison damage! (Stack: %d)",
					c.Name, eff.Potency, eff.StackCount))
			}
		case EffectParalysis:
			if currentChar.Name == c.Name && rand.Intn(100) < eff.Potency {
				builder := strings.Builder{}
				builder.WriteString(fmt.Sprintf("%s", c.Name))
				builder.WriteString(" is paralyzed and misses a turn!")
				if eff.StackCount > 1 {
					builder.WriteString(fmt.Sprintf(" (Stack: %d)", eff.StackCount))
				}

				battleLog = append(battleLog, builder.String())

				// Skipping a turn breaks combo sequences
				interruptSkillSequence(c)
				nextTurn()
				turnDelay = 60
			}

		case EffectBleed:
			c.HP -= eff.Potency
			battleLog = append(battleLog, fmt.Sprintf("%s takes %d bleed damage! (Stack: %d)",
				c.Name, eff.Potency, eff.StackCount))

		case EffectBurn: // Burn effect
			c.HP -= eff.Potency
			battleLog = append(battleLog, fmt.Sprintf("%s takes %d burn damage! (Stack: %d)",
				c.Name, eff.Potency, eff.StackCount))

		case EffectHemorrhage: // Combined effect (more powerful)
			damage := eff.Potency
			c.HP -= damage
			battleLog = append(battleLog, fmt.Sprintf("%s suffers %d hemorrhage damage! (Stack: %d)",
				c.Name, damage, eff.StackCount))

		case EffectToxicShock: // Combined effect (paralysis + poison)
			if currentChar.Name == c.Name {
				// Poison component
				poisonDamage := eff.Potency / 2
				c.HP -= poisonDamage

				// Paralysis component
				if rand.Intn(100) < (eff.Potency / 3) {
					battleLog = append(battleLog, fmt.Sprintf("%s suffers toxic shock! %d damage and paralyzed! (Stack: %d)",
						c.Name, poisonDamage, eff.StackCount))
					// Skipping a turn breaks combo sequences
					interruptSkillSequence(c)
					nextTurn()
					turnDelay = 60
				} else {
					battleLog = append(battleLog, fmt.Sprintf("%s takes %d toxic damage! (Stack: %d)",
						c.Name, poisonDamage, eff.StackCount))
				}
			}
		}
		if currentChar.Name == c.Name {
			eff.TurnsLeft--
		}
		if eff.TurnsLeft > 0 {
			newEffects = append(newEffects, eff)
		}
	}
	c.ActiveEffects = newEffects

	// Prevent negative HP from effect damage
	if c.HP < 0 {
		c.HP = 0
	}
}

func drawStartScreen() {
	rl.DrawText("Turn-Based Combat RPG", 250, 200, 30, rl.Black)
	rl.DrawText(fmt.Sprintf("Level: %d", player.Level), 350, 250, 20, rl.Blue)
	rl.DrawText(fmt.Sprintf("Gold: %d", player.Gold), 350, 280, 20, rl.Gold)
	rl.DrawText(fmt.Sprintf("Skill Points: %d", player.SkillPoints), 350, 310, 20, rl.Purple) // NEW
	rl.DrawText("Press [ENTER] to Start Battle", 250, 350, 20, rl.Black)
	rl.DrawText("Press [T] for Skill Tree", 250, 380, 20, rl.DarkGreen) // NEW

	if rl.IsKeyPressed(rl.KeyEnter) && !showSkillTree {
		enemy = generateRandomEnemy()
		battleCount++
		initializeTurnQueue()
		gameState = "battle"
	}

	// Open skill tree
	if rl.IsKeyPressed(rl.KeyT) {
		showSkillTree = true
		selectedTreeSkill = 0
	}

	// Handle skill tree
	if showSkillTree {
		drawSkillTree()
	}
}

// Draw skill tree interface
func drawSkillTree() {
	// Background
	rl.DrawRectangle(50, 50, 700, 500, rl.LightGray)
	rl.DrawRectangleLines(50, 50, 700, 500, rl.Black)

	rl.DrawText("SKILL TREE", 350, 60, 24, rl.Black)
	rl.DrawText(fmt.Sprintf("Skill Points: %d", player.SkillPoints), 550, 90, 16, rl.Purple)

	// Category tabs
	categories := []string{"Combat", "Magic", "Utility"}
	for i, cat := range categories {
		color := rl.Gray
		if SkillCategory(i) == skillTreeCategory {
			color = rl.Blue
		}
		rl.DrawText(cat, 80+int32(i*100), 90, 16, color)
	}

	// Filter skills by category
	var categorySkills []SkillTreeEntry
	for _, entry := range skillTree {
		if entry.Category == skillTreeCategory {
			categorySkills = append(categorySkills, entry)
		}
	}

	// Draw skills
	for i, entry := range categorySkills {
		y := 130 + int32(i*35)
		skill := getSkill(entry.SkillID)
		playerSkill, exists := player.PlayerSkills[entry.SkillID]

		// Determine skill status
		canUnlock := true
		for _, prereq := range entry.Prerequisites {
			if prereqSkill, hasPrereq := player.PlayerSkills[prereq]; !hasPrereq || !prereqSkill.IsUnlocked {
				canUnlock = false
				break
			}
		}

		// Color coding
		var color rl.Color
		var statusText string

		if exists && playerSkill.IsUnlocked {
			color = rl.Green
			statusText = fmt.Sprintf("Level %d", playerSkill.Level)
		} else if canUnlock && player.SkillPoints >= entry.UnlockCost {
			color = rl.Blue
			statusText = fmt.Sprintf("Cost: %d", entry.UnlockCost)
		} else {
			color = rl.Gray
			statusText = "Locked"
		}

		// Highlight selected
		if i == selectedTreeSkill {
			rl.DrawRectangle(60, y-2, 680, 30, rl.SkyBlue)
		}

		// Draw skill info
		rl.DrawText(skill.Name, 70, y, 16, color)
		rl.DrawText(statusText, 250, y, 14, color)
		rl.DrawText(entry.Description, 350, y, 12, rl.DarkGray)

		// Show upgrade options if unlocked
		if exists && playerSkill.IsUnlocked && playerSkill.Level < len(playerSkill.Upgrades) {
			upgradeCost := playerSkill.Level + 1
			upgradeText := fmt.Sprintf("Upgrade: %d pts", upgradeCost)
			if player.SkillPoints >= upgradeCost {
				rl.DrawText(upgradeText, 600, y, 12, rl.Purple)
			} else {
				rl.DrawText(upgradeText, 600, y, 12, rl.Gray)
			}
		}
	}

	// Controls
	rl.DrawText("[W,S] Navigate [1,2,3] Categories", 60, 520, 12, rl.DarkGray)
	rl.DrawText("[E] Unlock/Upgrade [X] Close", 60, 535, 12, rl.DarkGray)

	// Handle input
	handleSkillTreeInput(categorySkills)
}

// Handle skill tree input
func handleSkillTreeInput(categorySkills []SkillTreeEntry) {
	// Navigate categories
	if rl.IsKeyPressed(rl.KeyOne) {
		skillTreeCategory = CategoryCombat
		selectedTreeSkill = 0
	}
	if rl.IsKeyPressed(rl.KeyTwo) {
		skillTreeCategory = CategoryMagic
		selectedTreeSkill = 0
	}
	if rl.IsKeyPressed(rl.KeyThree) {
		skillTreeCategory = CategoryUtility
		selectedTreeSkill = 0
	}

	// Navigate skills
	if (rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressed(rl.KeyW)) && selectedTreeSkill > 0 {
		selectedTreeSkill--
	}
	if (rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressed(rl.KeyS)) && selectedTreeSkill < len(categorySkills)-1 {
		selectedTreeSkill++
	}

	// Unlock/Upgrade skill
	if (rl.IsKeyPressed(rl.KeyE) || rl.IsKeyPressed(rl.KeyEnter)) && selectedTreeSkill < len(categorySkills) {
		entry := categorySkills[selectedTreeSkill]
		unlockSkill(entry)
	}

	// Close skill tree
	if rl.IsKeyPressed(rl.KeyX) {
		showSkillTree = false
	}
}

// Unlock a skill
func unlockSkill(entry SkillTreeEntry) {
	playerSkill, exists := player.PlayerSkills[entry.SkillID]

	// Check if already unlocked
	if exists && playerSkill.IsUnlocked {
		upgradeSkill(entry.SkillID)
		return
	}

	// Check prerequisites
	for _, prereq := range entry.Prerequisites {
		if prereqSkill, hasPrereq := player.PlayerSkills[prereq]; !hasPrereq || !prereqSkill.IsUnlocked {
			return // Prerequisites not met
		}
	}

	// Check skill points
	if player.SkillPoints < entry.UnlockCost {
		return // Not enough skill points
	}

	// Unlock the skill
	player.SkillPoints -= entry.UnlockCost
	player.PlayerSkills[entry.SkillID] = PlayerSkill{
		ID:         entry.SkillID,
		Level:      1,
		IsUnlocked: true,
		Upgrades:   getSkillUpgrades(entry.SkillID),
	}

	// Add to skill list if not already there
	hasSkill := false
	for _, skillID := range player.SkillIDs {
		if skillID == entry.SkillID {
			hasSkill = true
			break
		}
	}
	if !hasSkill {
		player.SkillIDs = append(player.SkillIDs, entry.SkillID)
	}
}

// Upgrade a skill
func upgradeSkill(skillID int) {
	playerSkill, exists := player.PlayerSkills[skillID]
	if !exists || !playerSkill.IsUnlocked {
		return // Skill not unlocked
	}

	if playerSkill.Level >= len(playerSkill.Upgrades) {
		return // Max level reached
	}

	upgradeCost := playerSkill.Level + 1
	if player.SkillPoints < upgradeCost {
		return // Not enough skill points
	}

	// Upgrade the skill
	player.SkillPoints -= upgradeCost
	playerSkill.Level++
	player.PlayerSkills[skillID] = playerSkill
}

func drawBattle() {
	rl.DrawRectangle(100, 300, 100, 100, rl.Blue) // Player
	rl.DrawRectangle(500, 100, 100, 100, rl.Red)  // Enemy

	// Draw character info with speed and active effects
	rl.DrawText(player.Name, 100, 420, 20, rl.Blue)
	rl.DrawText(fmt.Sprintf("Level: %d", player.Level), 100, 440, 16, rl.Blue)
	rl.DrawText(fmt.Sprintf("HP: %d/%d", player.HP, player.MaxHP), 100, 460, 16, rl.Blue)
	rl.DrawText(fmt.Sprintf("Mana: %d/%d", player.Mana, player.MaxMana), 100, 480, 16, rl.Blue)
	rl.DrawText(fmt.Sprintf("Speed: %d", player.Speed), 100, 500, 16, rl.Blue)
	rl.DrawText(fmt.Sprintf("EXP: %d/%d", player.Experience, player.ExperienceToNext), 100, 520, 14, rl.Purple)
	if player.AttackBuff > 0 {
		rl.DrawText(fmt.Sprintf("ATK: %d (+%d) [%d turns]", player.Attack, player.AttackBuff, player.BuffTurns), 100, 540, 14, rl.Green)
	}

	// Display active effects for player
	if len(player.ActiveEffects) > 0 {
		rl.DrawText("Effects:", 100, 560, 12, rl.Purple)
		for i, eff := range player.ActiveEffects {
			effectText := fmt.Sprintf("%s (%d)", eff.Type.String(), eff.TurnsLeft)
			if eff.StackCount > 1 {
				effectText += fmt.Sprintf(" x%d", eff.StackCount)
			}
			rl.DrawText(effectText, 100, 575+int32(i*12), 10, rl.Purple)
		}
	}

	rl.DrawText(enemy.Name, 500, 20, 20, rl.Red)
	rl.DrawText(fmt.Sprintf("HP: %d/%d", enemy.HP, enemy.MaxHP), 500, 50, 16, rl.Red)
	rl.DrawText(fmt.Sprintf("Speed: %d", enemy.Speed), 500, 70, 16, rl.Red)
	if enemy.AttackBuff > 0 {
		rl.DrawText(fmt.Sprintf("ATK: %d (+%d)", enemy.Attack, enemy.AttackBuff), 500, 90, 14, rl.Green)
	}

	// Display active effects for enemy
	if len(enemy.ActiveEffects) > 0 {
		rl.DrawText("Effects:", 500, 110, 12, rl.Purple)
		for i, eff := range enemy.ActiveEffects {
			effectText := fmt.Sprintf("%s (%d)", eff.Type.String(), eff.TurnsLeft)
			if eff.StackCount > 1 {
				effectText += fmt.Sprintf(" x%d", eff.StackCount)
			}
			rl.DrawText(effectText, 500, 125+int32(i*12), 10, rl.Purple)
		}
	}

	// Draw battle log
	y := 100
	for i := max(0, len(battleLog)-5); i < len(battleLog); i++ {
		rl.DrawText(battleLog[i], 10, int32(y), 14, rl.DarkGray)
		y += 20
	}

	// Turn indicator - Show whose turn it is based on turn queue
	currentTurn := getCurrentTurn()
	if currentTurn.IsPlayer {
		rl.DrawText("Your Turn", 350, 550, 24, rl.DarkGreen)
	} else {
		rl.DrawText("Enemy Turn", 350, 550, 24, rl.Red)
	}

	if currentTurn.IsPlayer && turnDelay == 0 {
		handlePlayerTurn()
	} else if !currentTurn.IsPlayer && turnDelay == 0 {
		handleEnemyTurn()
	}
}

func handlePlayerTurn() {
	if !showSkills {
		rl.DrawText("[S] Show Skills", 100, 540, 16, rl.Black)
		if rl.IsKeyPressed(rl.KeyS) {
			showSkills = true
			selectedSkill = 0
		}
	} else {
		drawSkillMenu()

		// Navigate skills
		if (rl.IsKeyPressed(rl.KeyUp) || rl.IsKeyPressed(rl.KeyW)) && selectedSkill > 0 {
			selectedSkill--
			if selectedSkill < skillScrollOffset {
				skillScrollOffset--
			}
		}
		if (rl.IsKeyPressed(rl.KeyDown) || rl.IsKeyPressed(rl.KeyS)) && selectedSkill < len(player.SkillIDs)-1 {
			selectedSkill++
			if selectedSkill >= skillScrollOffset+4 {
				skillScrollOffset++
			}

		}

		// Use skill
		if rl.IsKeyPressed(rl.KeyEnter) {
			skillID := player.SkillIDs[selectedSkill]
			playerSkill := player.PlayerSkills[skillID]
			skill := getUpgradedSkill(skillID, playerSkill) // Use upgraded skill

			if useSkill(&player, &enemy, skill) {
				showSkills = false
				if enemy.HP <= 0 {
					gameState = "win"
				} else {
					nextTurn()
					turnDelay = 60
				}
			}
		}

		// Cancel
		if rl.IsKeyPressed(rl.KeyX) {
			showSkills = false
		}
	}
}

func handleEnemyTurn() {
	tries := 2
	skill := enemyAI()

	for tries > 0 && !useSkill(&enemy, &player, skill) {
		skill = enemyAI()
		tries--
	}
	if tries <= 0 {
		skill = getSkill(enemy.SkillIDs[0])
		useSkill(&enemy, &player, skill)

	}

	if player.HP <= 0 {
		gameState = "lose"
	} else {
		nextTurn()
		turnDelay = 60 // 1 second delay
	}
}

func restorePlayer() {
	player.HP = player.MaxHP
	player.Mana = player.MaxMana
	player.Attack = player.BaseAttack
	player.AttackBuff = 0
	player.BuffTurns = 0
	player.Speed = player.BaseSpeed
	player.SpeedBuff = 0
	player.ActiveEffects = []SkillEffect{}
	player.HasLastSkill = false

	// Clear cooldowns
	for skill := range player.SkillCooldowns {
		player.SkillCooldowns[skill] = 0
	}
}

func drawWinScreen() {
	// Calculate rewards based on enemy template
	var expReward, goldReward int
	for _, template := range enemyTemplates {
		if template.Name == enemy.Name {
			expReward = int(float64(template.ExpReward) * (1.0 + float64(battleCount-1)*0.1))
			goldReward = int(float64(template.GoldReward) * (1.0 + float64(battleCount-1)*0.1))
			break
		}
	}

	rl.DrawText("Victory!", 350, 200, 40, rl.Green)
	rl.DrawText(fmt.Sprintf("Defeated: %s", enemy.Name), 300, 260, 20, rl.Black)
	rl.DrawText(fmt.Sprintf("Experience gained: %d", expReward), 280, 300, 20, rl.Purple)
	rl.DrawText(fmt.Sprintf("Gold gained: %d", goldReward), 300, 330, 20, rl.Gold)
	rl.DrawText("Press [ENTER] to Continue", 280, 400, 20, rl.DarkGray)

	if rl.IsKeyPressed(rl.KeyEnter) {
		// Award experience and gold
		player.Experience += expReward
		player.Gold += goldReward

		// Check for level up
		if checkLevelUp() {
			gameState = "levelup"
		} else {

			restorePlayer()
			gameState = "start"
			// Reset turn system
			turnQueue = []TurnEntry{}
			currentTurnIndex = 0
		}
	}
}

func drawLevelUpScreen() {
	rl.DrawText("LEVEL UP!", 320, 200, 40, rl.Gold)
	rl.DrawText(fmt.Sprintf("Level: %d", player.Level), 350, 260, 24, rl.Blue)
	rl.DrawText("Stats Increased!", 320, 300, 20, rl.Green)
	rl.DrawText("HP and Mana Restored!", 290, 330, 20, rl.Green)
	rl.DrawText("Press [ENTER] to Continue", 280, 400, 20, rl.DarkGray)

	if rl.IsKeyPressed(rl.KeyEnter) {
		levelUp()
		// Reset for next battle

		restorePlayer()
		gameState = "start"
		// Reset turn system
		turnQueue = []TurnEntry{}
		currentTurnIndex = 0
	}
}

// Function to wrap text to fit within a certain width
func wrapText(text string, fontSize int, maxWidth int) []string {
	fontSize32 := int32(fontSize)
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{text}
	}

	var lines []string
	lines = append(lines, words[0])
	lineLength := rl.MeasureText(lines[0], fontSize32)

	for _, word := range words[1:] {
		wordLength := rl.MeasureText(word, fontSize32)
		if lineLength+wordLength+rl.MeasureText(" ", fontSize32) <= int32(maxWidth) {
			lines[len(lines)-1] += " " + word
			lineLength += wordLength + rl.MeasureText(" ", fontSize32)
		} else {
			lines = append(lines, word)
			lineLength = wordLength
		}
	}

	return lines
}

func drawSkillMenu() {
	// Draw skill menu background
	rl.DrawRectangle(250, 300, 300, 250, rl.LightGray)
	rl.DrawRectangleLines(250, 300, 300, 250, rl.Black)

	rl.DrawText("Select Skill:", 260, 310, 20, rl.Black)

	visibleCount := 4
	endIndex := min(len(player.SkillIDs), skillScrollOffset+visibleCount)
	for i := skillScrollOffset; i < endIndex; i++ {
		skillID := player.SkillIDs[i]
		displayIndex := i - skillScrollOffset

		// Get upgraded skill
		playerSkill := player.PlayerSkills[skillID]
		skill := getUpgradedSkill(skillID, playerSkill)

		color := rl.Black
		if i == selectedSkill {
			color = rl.Blue
			rl.DrawRectangle(260, 335+int32(displayIndex*25), 280, 20, rl.SkyBlue)
		}

		cooldownText := ""
		if cooldown, exists := player.SkillCooldowns[skill.ID]; exists && cooldown > 0 {
			cooldownText = fmt.Sprintf(" (CD: %d)", cooldown)
		}

		// Show skill level
		levelText := ""
		if playerSkill.IsUnlocked && playerSkill.Level > 1 {
			levelText = fmt.Sprintf(" Lv.%d", playerSkill.Level)
		}

		rl.DrawText(fmt.Sprintf("%s%s%s", skill.Name, levelText, cooldownText), 265, 335+int32(displayIndex*25), 16, color)
	}

	// Show selected skill description
	if selectedSkill < len(player.SkillIDs) {
		skillID := player.SkillIDs[selectedSkill]
		playerSkill := player.PlayerSkills[skillID]
		skill := getUpgradedSkill(skillID, playerSkill)

		rl.DrawText("Description:", 260, 460, 14, rl.DarkGray)

		// Wrap the description text
		wrappedDescription := wrapText(skill.Description, 12, 250)
		for j, line := range wrappedDescription {
			rl.DrawText(line, 260, 475+int32(j*15), 12, rl.DarkGray)
		}

		rl.DrawText(fmt.Sprintf("Power: %d | Cost: %d MP | Cooldown: %d", skill.Power, skill.Cost, skill.Cooldown), 260, 475+int32(len(wrappedDescription)*15), 12, rl.DarkGray)
	}

	rl.DrawText("[W,S] Navigate [ENTER] Use [X] Cancel", 260, 520, 12, rl.Gray)
}

func cleanseEffect(user *Character, effect EffectType) {
	result := []SkillEffect{}
	for _, v := range user.ActiveEffects {
		if v.Type != effect {
			result = append(result, v)
		}
	}
	user.ActiveEffects = result
}
func useSkill(user *Character, target *Character, skill Skill) bool {
	resolvedSkill, comboTriggered, prevSkill := resolveCombo(user, skill)

	// Check if the skill is on cooldown
	if cooldown, exists := user.SkillCooldowns[skill.ID]; exists && cooldown > 0 {
		return false // Skill is on cooldown, cannot use
	}

	// Check if the user has enough mana
	if user.Mana < resolvedSkill.Cost {
		return false // Not enough mana
	}

	// Deduct the mana cost
	user.Mana -= resolvedSkill.Cost

	// Set the cooldown
	user.SkillCooldowns[skill.ID] = resolvedSkill.Cooldown

	// Apply the skill effect
	switch resolvedSkill.Type {
	case SkillAttack:
		damage := resolvedSkill.Power + user.Attack
		target.HP -= damage
		if target.HP < 0 {
			target.HP = 0
		}

	case SkillHeal:
		user.HP += resolvedSkill.Power
		if user.HP > user.MaxHP {
			user.HP = user.MaxHP
		}
		cleanseEffect(user, EffectPoison)

	case SkillBuff:
		user.AttackBuff = resolvedSkill.Power
		user.Attack = user.BaseAttack + user.AttackBuff
		user.BuffTurns = resolvedSkill.Cooldown
	}

	if comboTriggered {
		battleLog = append(battleLog, fmt.Sprintf("Combo! %s → %s = %s!",
			prevSkill.Name, skill.Name, resolvedSkill.Name))
	}
	battleLog = append(battleLog, fmt.Sprintf("%s used %s!", user.Name, resolvedSkill.Name))

	// Apply skill effects with stacking/interaction system
	for _, eff := range resolvedSkill.Effects {
		checkEffectInteractions(target, eff)
	}

	// Track last successfully used skill for combos
	user.LastSkillUsed = skill
	user.HasLastSkill = true

	return true
}

func enemyAI() Skill {
	// Simple AI logic
	healthPercent := float32(enemy.HP) / float32(enemy.MaxHP)

	// If health is low (below 30%), prioritize healing
	if healthPercent < 0.3 {
		for _, skillID := range enemy.SkillIDs {
			skill := getSkill(skillID)
			if skill.Type == SkillHeal {
				return skill
			}
		}
	}

	// If no buff active and health is decent, consider buffing
	if enemy.BuffTurns == 0 && healthPercent > 0.5 && rand.Float32() < 0.3 {
		for _, skillID := range enemy.SkillIDs {
			skill := getSkill(skillID)
			if skill.Type == SkillBuff {
				return skill
			}
		}
	}

	// Otherwise, choose a random attack skill
	attackSkills := []Skill{}
	for _, skillID := range enemy.SkillIDs {
		skill := getSkill(skillID)
		if skill.Type == SkillAttack {
			attackSkills = append(attackSkills, skill)
		}
	}

	if len(attackSkills) > 0 {
		return attackSkills[rand.Intn(len(attackSkills))]
	}

	// Fallback to first skill
	return getSkill(enemy.SkillIDs[0])
}

func drawEndScreen(message string) {
	rl.DrawText(message, 300, 250, 40, rl.Black)
	rl.DrawText(fmt.Sprintf("Battles Won: %d", battleCount-1), 320, 300, 20, rl.DarkGray)
	rl.DrawText(fmt.Sprintf("Final Level: %d", player.Level), 320, 330, 20, rl.DarkGray)
	rl.DrawText("Press [R] to Restart", 280, 380, 20, rl.DarkGray)
	if rl.IsKeyPressed(rl.KeyR) {
		// Reset game
		battleCount = 0
		initializePlayer()
		gameState = "start"
		// Reset turn system
		turnQueue = []TurnEntry{}
		currentTurnIndex = 0
	}
}
