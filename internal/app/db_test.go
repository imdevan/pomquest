package app

import (
	"path/filepath"
	"testing"
)

func TestInitAndResetDB(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_pomquest.db")

	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}

	// InitDB seeds 1 default party
	var count int64
	db.Model(&Party{}).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 initial seeded party, got %d", count)
	}

	// Insert custom record
	p := Party{Name: "Reset Test Party"}
	if err := db.Create(&p).Error; err != nil {
		t.Fatalf("failed to insert party: %v", err)
	}

	db.Model(&Party{}).Count(&count)
	if count != 2 {
		t.Fatalf("expected 2 parties, got %d", count)
	}

	// Reset and migrate (re-seeds 1 initial default party)
	resetDB, err := ResetAndMigrateDB(dbPath)
	if err != nil {
		t.Fatalf("ResetAndMigrateDB failed: %v", err)
	}

	resetDB.Model(&Party{}).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 initial party after reset, got %d", count)
	}
}

func TestResetAndMigrateDB_InMemory(t *testing.T) {
	db, err := InitDB("file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("InitDB in-memory failed: %v", err)
	}

	p := Party{Name: "Memory Party"}
	if err := db.Create(&p).Error; err != nil {
		t.Fatalf("failed to insert party: %v", err)
	}

	resetDB, err := ResetAndMigrateDB("file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("ResetAndMigrateDB in-memory failed: %v", err)
	}

	var count int64
	resetDB.Model(&Party{}).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 initial party after in-memory reset, got %d", count)
	}
}

func TestReplaceOrAddHeroInParty(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "recruitment_test.db")

	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}

	party, err := LoadOrCreateActiveParty(db)
	if err != nil {
		t.Fatalf("LoadOrCreateActiveParty failed: %v", err)
	}
	if party.CurrentPartySize != 0 {
		t.Fatalf("expected initial party size 0, got %d", party.CurrentPartySize)
	}

	hero := Hero{
		Creature: Creature{
			Noun:  Noun{Name: "Conan"},
			HP:    12,
			MaxHP: 12,
		},
		Class: "barbarian",
	}

	if err := ReplaceOrAddHeroInParty(db, 0, hero); err != nil {
		t.Fatalf("ReplaceOrAddHeroInParty failed: %v", err)
	}

	updatedParty, err := LoadOrCreateActiveParty(db)
	if err != nil {
		t.Fatalf("failed to reload party: %v", err)
	}
	if updatedParty.CurrentPartySize != 1 {
		t.Fatalf("expected updated party size 1, got %d", updatedParty.CurrentPartySize)
	}
	if len(updatedParty.Heroes) != 1 || updatedParty.Heroes[0].Name != "Conan" {
		t.Fatalf("expected hero Conan in party, got %+v", updatedParty.Heroes)
	}
}

func TestSaveSelectedLocationAndLoadGameState(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "location_test.db")

	loc := Location{
		Name:               "The Sunken Tomb of Eldoria",
		Biome:              "Ancient Catacombs",
		Description:        "A dark tomb sunken beneath mossy swamps.",
		DifficultyModifier: 1.2,
	}

	savedLoc, err := SaveSelectedLocationToPath(dbPath, loc)
	if err != nil {
		t.Fatalf("SaveSelectedLocationToPath failed: %v", err)
	}
	if savedLoc.ID == 0 {
		t.Fatalf("expected non-zero ID for saved location")
	}

	gameState, err := LoadActiveGameStateFromPath(dbPath)
	if err != nil {
		t.Fatalf("LoadActiveGameStateFromPath failed: %v", err)
	}

	if gameState.CurrentLocationID == nil || *gameState.CurrentLocationID != savedLoc.ID {
		t.Fatalf("expected CurrentLocationID %d, got %v", savedLoc.ID, gameState.CurrentLocationID)
	}
	if gameState.CurrentLocation == nil || gameState.CurrentLocation.Name != "The Sunken Tomb of Eldoria" {
		t.Fatalf("expected location name 'The Sunken Tomb of Eldoria', got %+v", gameState.CurrentLocation)
	}
}

func TestIsPartyQuesting(t *testing.T) {
	partyWithLiving := Party{
		Heroes: []Hero{
			{Creature: Creature{Noun: Noun{Name: "Hero1"}, HP: 10, MaxHP: 10}},
		},
	}
	partyDead := Party{
		Heroes: []Hero{
			{Creature: Creature{Noun: Noun{Name: "Hero1"}, HP: 0, MaxHP: 10}, IsDead: true},
		},
	}
	emptyParty := Party{Heroes: []Hero{}}

	questActive := &Quest{
		Status:       "Active",
		DungeonState: "InRoom",
	}
	questCompleted := &Quest{
		Status:       "Completed",
		DungeonState: "Completed",
	}
	questFailed := &Quest{
		Status:       "Failed",
		DungeonState: "Defeat",
	}

	if !IsPartyQuesting(partyWithLiving, GameState{CurrentQuest: questActive}) {
		t.Errorf("expected IsPartyQuesting to be true for living party and active quest")
	}
	if IsPartyQuesting(partyDead, GameState{CurrentQuest: questActive}) {
		t.Errorf("expected IsPartyQuesting to be false for dead party")
	}
	if IsPartyQuesting(emptyParty, GameState{CurrentQuest: questActive}) {
		t.Errorf("expected IsPartyQuesting to be false for empty party")
	}
	if IsPartyQuesting(partyWithLiving, GameState{CurrentQuest: questCompleted}) {
		t.Errorf("expected IsPartyQuesting to be false for completed quest")
	}
	if IsPartyQuesting(partyWithLiving, GameState{CurrentQuest: questFailed}) {
		t.Errorf("expected IsPartyQuesting to be false for failed quest")
	}
	if IsPartyQuesting(partyWithLiving, GameState{CurrentQuest: nil}) {
		t.Errorf("expected IsPartyQuesting to be false for nil quest")
	}
}

// 6.6 a party whose max_party_size was zeroed is repaired to 1 on load and saved.
func TestLoadOrCreateActiveParty_RepairsMaxPartySize(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "repair.db")
	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { _ = CloseDB(dbPath) })

	party, _ := LoadOrCreateActiveParty(db)
	if err := db.Model(&Party{}).Where("id = ?", party.ID).Updates(map[string]any{"max_party_size": 0, "food_lbs": 0}).Error; err != nil {
		t.Fatalf("zero columns: %v", err)
	}

	got, err := LoadOrCreateActiveParty(db)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got.MaxPartySize != 1 {
		t.Fatalf("in-memory max_party_size = %d, want 1", got.MaxPartySize)
	}
	var stored Party
	db.First(&stored, party.ID)
	if stored.MaxPartySize != 1 {
		t.Fatalf("stored max_party_size = %d, want 1", stored.MaxPartySize)
	}
	if stored.FoodLbs != 0 {
		t.Fatalf("food should be left alone, got %d", stored.FoodLbs)
	}
}

// 6.2 SavePartyHeroes only writes heroes in the given party and never inserts.
func TestSavePartyHeroes_OnlyCombatColumnsAndOwnParty(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "heroes.db")
	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { _ = CloseDB(dbPath) })

	h := Hero{Creature: Creature{Noun: Noun{Name: "Ada"}, HP: 5, MaxHP: 5, Attack: 2}, Class: "wizard"}
	if err := ReplaceOrAddHeroInParty(db, 0, h); err != nil {
		t.Fatalf("add: %v", err)
	}
	party, _ := LoadOrCreateActiveParty(db)
	loaded := party.Heroes

	loaded[0].HP = 2
	loaded[0].XP = 7
	loaded[0].Attack = 99                                                                    // not a combat column: must not be written
	loaded = append(loaded, Hero{Creature: Creature{Noun: Noun{Name: "Ghost"}}, Class: "x"}) // ID 0: never inserted
	if err := SavePartyHeroes(db, party.ID, loaded); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := SavePartyHeroes(db, party.ID+1, loaded[:1]); err != nil {
		t.Fatalf("save other party: %v", err)
	}

	var heroes []Hero
	db.Find(&heroes)
	if len(heroes) != 1 {
		t.Fatalf("hero count = %d, want 1", len(heroes))
	}
	if heroes[0].HP != 2 || heroes[0].XP != 7 || heroes[0].Attack != 2 {
		t.Fatalf("unexpected hero after save: %+v", heroes[0])
	}
}

// Party size caps the active roster; benched heroes return when it grows.
func TestSetPartySize_CapsActiveRoster(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "party_size.db")
	db, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { _ = CloseDB(dbPath) })

	if size, err := SetPartySize(db, 4); err != nil || size != 4 {
		t.Fatalf("set size 4: size=%d err=%v", size, err)
	}
	for i, name := range []string{"A", "B", "C", "D"} {
		h := Hero{Creature: Creature{Noun: Noun{Name: name}, HP: 5, MaxHP: 5}, Class: "fighter"}
		if err := ReplaceOrAddHeroInParty(db, i, h); err != nil {
			t.Fatalf("add %s: %v", name, err)
		}
	}

	if _, err := SetPartySize(db, 2); err != nil {
		t.Fatalf("set size 2: %v", err)
	}
	party, err := LoadOrCreateActiveParty(db)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(party.Heroes) != 2 || party.Heroes[0].Name != "A" || party.Heroes[1].Name != "B" {
		t.Fatalf("expected roster [A B], got %d heroes", len(party.Heroes))
	}
	var stored Party
	db.First(&stored, party.ID)
	if stored.CurrentPartySize != 2 {
		t.Fatalf("stored current_party_size = %d, want 2", stored.CurrentPartySize)
	}

	if size, _ := SetPartySize(db, 9); size != 4 {
		t.Fatalf("expected clamp to 4, got %d", size)
	}
	party, _ = LoadOrCreateActiveParty(db)
	if len(party.Heroes) != 4 {
		t.Fatalf("expected benched heroes back, got %d", len(party.Heroes))
	}
	if size, _ := SetPartySize(db, 0); size != 1 {
		t.Fatalf("expected clamp to 1, got %d", size)
	}
}
