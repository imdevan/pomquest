package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/pomquest/internal/utils"
)

// DefaultDBPath returns the global default path for the pomquest SQLite database.
func DefaultDBPath() string {
	return utils.DBPathGlobal()
}

// AutoMigrateDB runs GORM AutoMigrate for all domain data models.
func AutoMigrateDB(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&Hero{},
		&ClassDef{},
		&Monster{},
		&NPC{},
		&Party{},
		&Hoard{},
		&Quest{},
		&Location{},
		&Encounter{},
		&GameState{},
		&Player{},
		&GameLog{},
	); err != nil {
		return err
	}
	return purgeSoftDeletedGameLogs(db)
}

// purgeSoftDeletedGameLogs is a one-time cleanup for databases made while
// GameLog embedded gorm.Model. Every save soft deleted the whole log and
// re-inserted it, so those rows piled up. It removes them for good, drops the
// unused deleted_at/updated_at columns and compacts the file. It does nothing
// once deleted_at is gone.
func purgeSoftDeletedGameLogs(db *gorm.DB) error {
	if !db.Migrator().HasColumn(&GameLog{}, "deleted_at") {
		return nil
	}
	steps := []string{
		"DELETE FROM game_logs WHERE deleted_at IS NOT NULL",
		"DROP INDEX IF EXISTS idx_game_logs_deleted_at",
		"ALTER TABLE game_logs DROP COLUMN deleted_at",
	}
	if db.Migrator().HasColumn(&GameLog{}, "updated_at") {
		steps = append(steps, "ALTER TABLE game_logs DROP COLUMN updated_at")
	}
	for _, sql := range steps {
		if err := db.Exec(sql).Error; err != nil {
			return fmt.Errorf("purge soft-deleted game logs: %w", err)
		}
	}
	// Compact the file; a failure here only leaves free pages behind.
	_ = db.Exec("VACUUM").Error
	return nil
}

// EnsureInitialData ensures basic initial models exist in DB (first open / post-reset seeding).
func EnsureInitialData(db *gorm.DB) error {
	var partyCount int64
	if err := db.Model(&Party{}).Count(&partyCount).Error; err != nil {
		return err
	}
	if partyCount == 0 {
		initialParty := Party{
			Name:             "Adventuring Party",
			CurrentPartySize: 0,
			MaxPartySize:     1,
			Coins:            1000,
			FoodLbs:          100,
			Diet:             "balanced",
			Pace:             "fast",
			SpareParts:       2,
			Oxen:             2,
		}
		if err := db.Create(&initialParty).Error; err != nil {
			return err
		}
	}

	var playerCount int64
	if err := db.Model(&Player{}).Count(&playerCount).Error; err != nil {
		return err
	}
	if playerCount == 0 {
		initialPlayer := Player{
			Name: "Maia",
		}
		if err := db.Create(&initialPlayer).Error; err != nil {
			return err
		}
	}

	var hoardCount int64
	if err := db.Model(&Hoard{}).Count(&hoardCount).Error; err != nil {
		return err
	}
	if hoardCount == 0 {
		initialHoard := Hoard{
			GoldTotal: 1250,
		}
		if err := db.Create(&initialHoard).Error; err != nil {
			return err
		}
	}

	return nil
}

// LoadOrCreateActiveParty loads the active party from DB or initializes a default party if missing.
func LoadOrCreateActiveParty(db *gorm.DB) (Party, error) {
	if err := EnsureInitialData(db); err != nil {
		return Party{}, err
	}

	var party Party
	err := db.Preload("Heroes", func(tx *gorm.DB) *gorm.DB { return tx.Order("id") }).First(&party).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			party = Party{
				Name:             "Adventuring Party",
				CurrentPartySize: 0,
				MaxPartySize:     1,
				Coins:            1000,
			}
			if createErr := db.Create(&party).Error; createErr != nil {
				return party, createErr
			}
			return party, nil
		}
		return party, err
	}

	if party.MaxPartySize <= 0 || party.MaxPartySize > PartySizeLimit {
		// Data repair: an older questing save wiped max_party_size to 0.
		// Supply columns zeroed by the same bug are left alone (they can be rebought).
		party.MaxPartySize = ClampPartySize(party.MaxPartySize)
		if err := UpdatePartyFields(db, party.ID, map[string]any{"max_party_size": party.MaxPartySize}); err != nil {
			return party, err
		}
	}

	// Only the first MaxPartySize heroes are in the active roster. Heroes past
	// that stay in the DB (benched) and return if the party size grows again.
	if len(party.Heroes) > party.MaxPartySize {
		party.Heroes = party.Heroes[:party.MaxPartySize]
	}

	var activeHeroesCount int
	for _, h := range party.Heroes {
		if !h.IsDead {
			activeHeroesCount++
		}
	}
	party.CurrentPartySize = activeHeroesCount
	return party, nil
}

// PartySizeMin and PartySizeLimit bound the party size chosen in settings.
const (
	PartySizeMin   = 1
	PartySizeLimit = 4
)

// ClampPartySize keeps a party size within [PartySizeMin, PartySizeLimit].
func ClampPartySize(n int) int {
	if n < PartySizeMin {
		return PartySizeMin
	}
	if n > PartySizeLimit {
		return PartySizeLimit
	}
	return n
}

// SetPartySize stores the active party's max size (clamped to 1-4) and
// refreshes current_party_size. It returns the stored size.
func SetPartySize(db *gorm.DB, size int) (int, error) {
	party, err := LoadOrCreateActiveParty(db)
	if err != nil {
		return 0, err
	}
	size = ClampPartySize(size)
	if err := UpdatePartyFields(db, party.ID, map[string]any{"max_party_size": size}); err != nil {
		return 0, err
	}
	return size, RefreshPartySize(db, party.ID)
}

// SetPartySizeToPath opens the DB at dbPath and sets the active party's max size.
func SetPartySizeToPath(dbPath string, size int) (int, error) {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return 0, err
	}
	return SetPartySize(db, size)
}

var (
	dbCacheMu sync.Mutex
	dbCache   = make(map[string]*gorm.DB)
)

// CloseDB closes and removes a cached DB connection.
func CloseDB(dbPath string) error {
	dbCacheMu.Lock()
	defer dbCacheMu.Unlock()
	if db, exists := dbCache[dbPath]; exists {
		delete(dbCache, dbPath)
		sqlDB, err := db.DB()
		if err == nil && sqlDB != nil {
			return sqlDB.Close()
		}
	}
	return nil
}

// CloseAllDBs closes all cached database connections.
func CloseAllDBs() {
	dbCacheMu.Lock()
	defer dbCacheMu.Unlock()
	for p, db := range dbCache {
		delete(dbCache, p)
		sqlDB, err := db.DB()
		if err == nil && sqlDB != nil {
			_ = sqlDB.Close()
		}
	}
}

func initDBUncached(dbPath string) (*gorm.DB, error) {
	if dbPath != ":memory:" && dbPath != "file::memory:?cache=shared" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("failed to create database directory: %w", err)
		}
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Discard,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.Exec("PRAGMA foreign_keys = ON;")
	db.Exec("PRAGMA journal_mode = WAL;")

	if err := AutoMigrateDB(db); err != nil {
		return nil, fmt.Errorf("failed to auto-migrate database: %w", err)
	}

	if err := EnsureInitialData(db); err != nil {
		return nil, fmt.Errorf("failed to seed initial database records: %w", err)
	}

	// The WAL file keeps its largest size until truncated, so a crash or one
	// long session leaves it large for good. Fold it into the database now,
	// after the migrations and seeding above have written to it.
	db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")

	return db, nil
}

// InitDB returns a cached SQLite database connection at dbPath or initializes and caches one.
func InitDB(dbPath string) (*gorm.DB, error) {
	dbCacheMu.Lock()
	defer dbCacheMu.Unlock()

	if db, exists := dbCache[dbPath]; exists {
		sqlDB, err := db.DB()
		if err == nil && sqlDB.Ping() == nil {
			return db, nil
		}
		delete(dbCache, dbPath)
	}

	db, err := initDBUncached(dbPath)
	if err != nil {
		return nil, err
	}
	dbCache[dbPath] = db
	return db, nil
}

// ResetAndMigrateDB resets the database by removing existing tables/file and auto-migrating all models.
func ResetAndMigrateDB(dbPath string) (*gorm.DB, error) {
	_ = CloseDB(dbPath)

	if dbPath != ":memory:" && dbPath != "file::memory:?cache=shared" {
		_ = os.Remove(dbPath)
		_ = os.Remove(dbPath + "-wal")
		_ = os.Remove(dbPath + "-shm")
	}

	db, err := InitDB(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to re-initialize database after reset: %w", err)
	}

	if dbPath == ":memory:" || dbPath == "file::memory:?cache=shared" {
		err = db.Migrator().DropTable(
			&Hero{}, &ClassDef{}, &Monster{}, &NPC{}, &Party{},
			&Hoard{}, &Quest{}, &Location{}, &Encounter{}, &GameState{},
			&Player{}, &GameLog{},
		)
		if err != nil {
			return nil, fmt.Errorf("failed to drop tables for in-memory reset: %w", err)
		}
		if err := AutoMigrateDB(db); err != nil {
			return nil, fmt.Errorf("failed to auto-migrate after dropping tables: %w", err)
		}
		if err := EnsureInitialData(db); err != nil {
			return nil, fmt.Errorf("failed to re-seed initial database records: %w", err)
		}
	}

	return db, nil
}

// ReplaceOrAddHeroInParty saves a recruited hero into the active party in SQLite DB as passed.
func ReplaceOrAddHeroInParty(db *gorm.DB, index int, hero Hero) error {
	party, err := LoadOrCreateActiveParty(db)
	if err != nil {
		return err
	}

	hero.PartyID = &party.ID

	if index >= 0 && index < len(party.Heroes) {
		existingID := party.Heroes[index].ID
		hero.ID = existingID
		if err := db.Save(&hero).Error; err != nil {
			return err
		}
	} else {
		if err := db.Create(&hero).Error; err != nil {
			return err
		}
	}

	return RefreshPartySize(db, party.ID)
}

// RefreshPartySize recounts the living heroes in a party and stores it in current_party_size.
// Only heroes in the active roster (the first max_party_size) are counted.
func RefreshPartySize(db *gorm.DB, partyID uint) error {
	var party Party
	if err := db.Select("id", "max_party_size").First(&party, partyID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	var heroes []Hero
	if err := db.Select("id", "is_dead").Where("party_id = ?", partyID).Order("id").
		Limit(ClampPartySize(party.MaxPartySize)).Find(&heroes).Error; err != nil {
		return err
	}
	var activeCount int
	for _, h := range heroes {
		if !h.IsDead {
			activeCount++
		}
	}
	return db.Model(&Party{}).Where("id = ?", partyID).Update("current_party_size", activeCount).Error
}

// UpdatePartyFields updates only the given columns of a party row, leaving every other column untouched.
func UpdatePartyFields(db *gorm.DB, partyID uint, fields map[string]any) error {
	if partyID == 0 {
		return errors.New("update party fields: party id is 0")
	}
	if len(fields) == 0 {
		return nil
	}
	return db.Model(&Party{}).Where("id = ?", partyID).Updates(fields).Error
}

// SavePartyLoot stores the coins and loot a quest has earned without touching the party's other columns.
func SavePartyLoot(db *gorm.DB, partyID uint, coins, loot int) error {
	return UpdatePartyFields(db, partyID, map[string]any{
		"coins": coins,
		"loot":  loot,
	})
}

// LoadActivePartyFromPath opens/connects to the SQLite DB at dbPath and loads or creates the active party.
func LoadActivePartyFromPath(dbPath string) (Party, error) {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return Party{
			Name:             "Adventuring Party",
			CurrentPartySize: 0,
			MaxPartySize:     1,
			Coins:            1000,
		}, err
	}
	return LoadOrCreateActiveParty(db)
}

// SaveRecruitedHeroToPath opens/connects to the SQLite DB at dbPath and saves/replaces a hero in the active party.
func SaveRecruitedHeroToPath(dbPath string, targetIndex int, hero Hero) error {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return err
	}
	return ReplaceOrAddHeroInParty(db, targetIndex, hero)
}

// SaveParty saves or updates party inventory supplies and coin totals in SQLite DB.
func SaveParty(db *gorm.DB, party Party) error {
	if party.ID == 0 {
		existing, err := LoadOrCreateActiveParty(db)
		if err == nil && existing.ID != 0 {
			party.ID = existing.ID
		}
	}
	return db.Save(&party).Error
}

// SavePartyToPath opens DB at dbPath and saves party inventory supplies and coins.
func SavePartyToPath(dbPath string, party Party) error {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return err
	}
	return SaveParty(db, party)
}

// SaveSelectedLocation creates the location in DB and updates active GameState.
func SaveSelectedLocation(db *gorm.DB, loc Location) (Location, error) {
	if err := db.Create(&loc).Error; err != nil {
		return loc, err
	}

	var state GameState
	err := db.Preload("CurrentLocation").Where("is_active = ?", true).First(&state).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			state = GameState{
				IsActive: true,
			}
			if createErr := db.Create(&state).Error; createErr != nil {
				return loc, createErr
			}
		} else {
			return loc, err
		}
	}

	state.CurrentLocationID = &loc.ID
	state.CurrentLocation = &loc
	state.CurrentQuestID = nil
	state.CurrentQuest = nil
	if err := db.Save(&state).Error; err != nil {
		return loc, err
	}

	_ = ClearGameLogs(db, state.ID)

	return loc, nil
}

// SaveSelectedLocationToPath opens DB at dbPath and saves location to active GameState.
func SaveSelectedLocationToPath(dbPath string, loc Location) (Location, error) {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return loc, err
	}
	return SaveSelectedLocation(db, loc)
}

// LoadActiveGameState loads active session GameState from DB.
func LoadActiveGameState(db *gorm.DB) (GameState, error) {
	var state GameState
	err := db.Preload("CurrentLocation").Preload("Party").Preload("Hoard").Preload("CurrentQuest").Where("is_active = ?", true).First(&state).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			state = GameState{
				IsActive: true,
			}
			if createErr := db.Create(&state).Error; createErr != nil {
				return state, createErr
			}
			return state, nil
		}
		return state, err
	}
	return state, nil
}

// LoadActiveGameStateFromPath opens DB at dbPath and loads active GameState.
func LoadActiveGameStateFromPath(dbPath string) (GameState, error) {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return GameState{}, err
	}
	return LoadActiveGameState(db)
}

// SaveActiveQuest creates or updates the active quest in DB and sets it on active GameState.
func SaveActiveQuest(db *gorm.DB, quest Quest) (Quest, error) {
	if quest.ID == 0 {
		if err := db.Create(&quest).Error; err != nil {
			return quest, err
		}
	} else {
		if err := db.Save(&quest).Error; err != nil {
			return quest, err
		}
	}

	var state GameState
	err := db.Where("is_active = ?", true).First(&state).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			state = GameState{
				IsActive: true,
			}
			if createErr := db.Create(&state).Error; createErr != nil {
				return quest, createErr
			}
		} else {
			return quest, err
		}
	}

	state.CurrentQuestID = &quest.ID
	state.CurrentQuest = &quest
	if err := db.Save(&state).Error; err != nil {
		return quest, err
	}

	return quest, nil
}

// AbandonActiveQuest marks the current quest as abandoned so it can no longer be
// continued. The party is left as it is. It does nothing without a quest.
func AbandonActiveQuest(db *gorm.DB) error {
	state, err := LoadActiveGameState(db)
	if err != nil {
		return err
	}
	if state.CurrentQuest == nil {
		return nil
	}
	return db.Model(&Quest{}).Where("id = ?", state.CurrentQuest.ID).Update("status", "Abandoned").Error
}

// AbandonActiveQuestToPath opens DB at dbPath and abandons the current quest.
func AbandonActiveQuestToPath(dbPath string) error {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return err
	}
	return AbandonActiveQuest(db)
}

// HasLivingPartyMembers returns true if at least one hero in the party is alive.
func HasLivingPartyMembers(party Party) bool {
	for _, h := range party.Heroes {
		if !h.IsDead && (h.HP > 0 || h.MaxHP == 0) {
			return true
		}
	}
	return false
}

// IsPartyQuesting checks whether the party currently has an active, unfinished quest and living heroes.
func IsPartyQuesting(party Party, gameState GameState) bool {
	if gameState.CurrentQuest == nil {
		return false
	}
	q := gameState.CurrentQuest
	if q.Status != "Active" || q.DungeonState == "Completed" || q.DungeonState == "Defeat" || q.DungeonState == "Failed" {
		return false
	}
	return HasLivingPartyMembers(party)
}

// SaveActiveQuestToPath opens DB at dbPath and saves active quest state.
func SaveActiveQuestToPath(dbPath string, quest Quest) (Quest, error) {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return quest, err
	}
	return SaveActiveQuest(db, quest)
}

// SaveGameLogs replaces/persists log messages for the given gameStateID.
func SaveGameLogs(db *gorm.DB, gameStateID uint, messages []string) error {
	if gameStateID == 0 {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("game_state_id = ?", gameStateID).Delete(&GameLog{}).Error; err != nil {
			return err
		}
		if len(messages) == 0 {
			return nil
		}
		gLogs := make([]GameLog, len(messages))
		for i, msg := range messages {
			gLogs[i] = newGameLog(gameStateID, msg)
		}
		return tx.Create(&gLogs).Error
	})
}

func newGameLog(gameStateID uint, msg string) GameLog {
	return GameLog{GameStateID: gameStateID, Message: msg, Category: "dungeon"}
}

// SyncGameLogs writes only what changed in a log since the last sync.
//
// saved is the result of the previous sync (or LoadGameLogRows), oldest first.
// dropped is how many lines were trimmed off the front of the log since then,
// so messages[i] is the line saved as saved[dropped+i]. Lines past the end of
// saved are inserted, lines whose text changed are updated, and saved rows no
// longer in messages are hard deleted.
//
// It returns the rows now stored, one per message. On error nothing is written
// and saved stays valid for the next try.
func SyncGameLogs(db *gorm.DB, gameStateID uint, saved []GameLog, dropped int, messages []string) ([]GameLog, error) {
	if gameStateID == 0 {
		return saved, nil
	}
	dropped = max(dropped, 0)

	rows := make([]GameLog, len(messages))
	var stale []uint
	var fresh []GameLog
	var freshIdx []int
	for j, row := range saved {
		if i := j - dropped; i < 0 || i >= len(messages) {
			stale = append(stale, row.ID)
		}
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		if len(stale) > 0 {
			if err := tx.Where("id IN ?", stale).Delete(&GameLog{}).Error; err != nil {
				return err
			}
		}
		for i, msg := range messages {
			j := dropped + i
			if j >= len(saved) {
				fresh = append(fresh, newGameLog(gameStateID, msg))
				freshIdx = append(freshIdx, i)
				continue
			}
			row := saved[j]
			if row.Message != msg {
				if err := tx.Model(&GameLog{}).Where("id = ?", row.ID).Update("message", msg).Error; err != nil {
					return err
				}
				row.Message = msg
			}
			rows[i] = row
		}
		if len(fresh) == 0 {
			return nil
		}
		return tx.Create(&fresh).Error
	})
	if err != nil {
		return saved, err
	}
	for k, i := range freshIdx {
		rows[i] = fresh[k]
	}
	return rows, nil
}

// SaveGameLogsToPath opens DB at dbPath and saves log messages.
func SaveGameLogsToPath(dbPath string, gameStateID uint, messages []string) error {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return err
	}
	return SaveGameLogs(db, gameStateID, messages)
}

// LoadGameLogRows loads all saved log rows for a given gameStateID, oldest first.
func LoadGameLogRows(db *gorm.DB, gameStateID uint) ([]GameLog, error) {
	if gameStateID == 0 {
		return nil, nil
	}
	var logs []GameLog
	if err := db.Where("game_state_id = ?", gameStateID).Order("id asc").Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

// LoadGameLogRowsFromPath opens DB at dbPath and loads log rows.
func LoadGameLogRowsFromPath(dbPath string, gameStateID uint) ([]GameLog, error) {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return nil, err
	}
	return LoadGameLogRows(db, gameStateID)
}

// LoadGameLogs loads all saved log messages for a given gameStateID.
func LoadGameLogs(db *gorm.DB, gameStateID uint) ([]string, error) {
	logs, err := LoadGameLogRows(db, gameStateID)
	if err != nil {
		return nil, err
	}
	var res []string
	for _, l := range logs {
		res = append(res, l.Message)
	}
	return res, nil
}

// LoadGameLogsFromPath opens DB at dbPath and loads log messages.
func LoadGameLogsFromPath(dbPath string, gameStateID uint) ([]string, error) {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return nil, err
	}
	return LoadGameLogs(db, gameStateID)
}

// ClearGameLogs deletes all saved log messages for the given gameStateID.
func ClearGameLogs(db *gorm.DB, gameStateID uint) error {
	if gameStateID == 0 {
		return nil
	}
	return db.Where("game_state_id = ?", gameStateID).Delete(&GameLog{}).Error
}

// ClearGameLogsToPath deletes all saved log messages in DB at dbPath.
func ClearGameLogsToPath(dbPath string, gameStateID uint) error {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return err
	}
	return ClearGameLogs(db, gameStateID)
}

// heroCombatColumns are the only hero columns the questing screen may write.
var heroCombatColumns = []string{"hp", "max_hp", "xp", "level", "status", "is_dead", "statuses", "ability", "updated_at"}

// SavePartyHeroes writes the combat columns (hp, max_hp, xp, level, status, is_dead, statuses, ability)
// of heroes that still belong to partyID. It never inserts or renames a hero.
//
// A hero is skipped when the stored row has changed since it was loaded: a
// different name/class, a different party, or a newer updated_at. This keeps a
// stale screen from overwriting a fresh recruit. On a successful write the
// hero's UpdatedAt is advanced so later saves from the same caller still apply.
// current_party_size is refreshed afterwards.
//
// Guards are not saved: they last for one combat, and the monsters in a room
// are not saved, so a resumed quest never needs them.
func SavePartyHeroes(db *gorm.DB, partyID uint, heroes []Hero) error {
	if partyID == 0 {
		return nil
	}
	for i := range heroes {
		h := &heroes[i]
		if h.ID == 0 {
			continue
		}

		var stored Hero
		err := db.Select("id", "name", "class", "party_id", "updated_at").First(&stored, h.ID).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			return err
		}
		if stored.PartyID == nil || *stored.PartyID != partyID ||
			stored.Name != h.Name || stored.Class != h.Class ||
			(!h.UpdatedAt.IsZero() && stored.UpdatedAt.After(h.UpdatedAt)) {
			continue
		}

		statuses, err := savedStatuses(h.Statuses)
		if err != nil {
			return err
		}
		ability, err := json.Marshal(h.Ability)
		if err != nil {
			return err
		}
		now := time.Now().Round(0)
		err = db.Model(&Hero{}).
			Where("id = ? AND party_id = ?", h.ID, partyID).
			Select(heroCombatColumns).
			Updates(map[string]any{
				"hp":         h.HP,
				"max_hp":     h.MaxHP,
				"xp":         h.XP,
				"level":      h.Level,
				"status":     h.Status,
				"is_dead":    h.IsDead,
				"statuses":   statuses,
				"ability":    string(ability),
				"updated_at": now,
			}).Error
		if err != nil {
			return err
		}
		h.UpdatedAt = now
	}
	return RefreshPartySize(db, partyID)
}

// savedStatuses encodes every effect except guards for the statuses column.
// Updates from a map skip the field's JSON serializer, so it is done here.
func savedStatuses(effects []StatusEffect) (string, error) {
	kept := []StatusEffect{}
	for _, e := range effects {
		if e.Turns > 0 || e.Power > 0 {
			kept = append(kept, e)
		}
	}
	data, err := json.Marshal(kept)
	return string(data), err
}

// ResetHeroesForQuestToPath removes every hero's status effects and makes their
// abilities ready, so a new quest starts without leftovers from the last one.
func ResetHeroesForQuestToPath(dbPath string) error {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return err
	}
	return db.Model(&Hero{}).Where("statuses IS NOT NULL OR ability IS NOT NULL").
		UpdateColumns(map[string]any{"statuses": gorm.Expr("NULL"), "ability": gorm.Expr("NULL")}).Error
}

// SavePartyHeroesToPath opens DB at dbPath and saves party hero stats.
func SavePartyHeroesToPath(dbPath string, partyID uint, heroes []Hero) error {
	if dbPath == "" {
		dbPath = DefaultDBPath()
	}
	db, err := InitDB(dbPath)
	if err != nil {
		return err
	}
	return SavePartyHeroes(db, partyID, heroes)
}
