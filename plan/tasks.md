## Feature 1: Show timer in tmux window
- [x] port from timr

## Feature 3: add pomodoro cycling


## Feature 4: refactor help menus
[4-refactor-help-menus.md](features/4-refactor-help-menus.md)
- [x] 4.1–4.5 `internal/ui/help` package; every screen shows `?: help` and a centered boxed popup with all keybinds
- [ ] 4.6–4.10 follow-ups (see feature file)
## Feature 5: menu update
[5-menu-update.md](features/5-menu-update.md)
- [x] 4.1–4.6 menu trimmed, new quest flow (party → provisions → path → quest)
- [ ] 4.7–4.12 follow-ups (see feature file)
## Feature 6: fix questing save
[6-fix-questing-save.md](features/6-fix-questing-save.md)
- [x] 6.1–6.9 partial-column party/hero saves, stale-hero guard, single-instance lock, max_party_size repair, tests
- [ ] 6.10–6.13 follow-ups (see feature file)




## Feature 7: end of chapter scene
[7-end-of-chapter-scene.md](features/7-end-of-chapter-scene.md)
- [x] 7.1–7.8 end of chapter screen replaces the log when the quest timer ends; continue exploring works
- [ ] 7.10–7.13 follow-ups
- [x] rest scene (feature 8 in that file, 8.1–8.6): rest timer, book of rest encounters, abilities reset, rest alarm
- [ ] rest scene follow-ups (8.7–8.11) and the end of rest scene (feature 9 in that file)

## Feature 7: slim timer view
usable down to a 1x5(?) window

## Feature 8: add alarm to settings
[8-add-alarm.md](features/8-add-alarm.md)
- [x] 8.1–8.8 quest/rest alarm settings with file/folder picker; quest alarm rings when the quest timer ends
- [x] 8.9 the rest alarm rings when a rest ends
- [ ] 8.10–8.13 follow-ups (see feature file)

## Feature 9: class abilities
[9-class-abilities.md](features/9-class-abilities.md)
- [x] 9.1–9.7 one ability per class, used automatically in combat; cooldowns saved with the quest
- [x] 9.8 abilities reset after a rest
- [ ] 9.9–9.12 follow-ups (see feature file)

## Feature 10: add status effects
[10-add-status-effects.md](features/10-add-status-effects.md)
- [x] 10.1–10.8 book of status effects, combat rules, guards, hero card badges
- [x] 10.11 effects are saved with the quest
- [x] 10.9 class abilities apply effects
- [ ] 10.10, 10.12, 10.13 follow-ups (see feature file)



Planned but not connected
- Monster.TargetPrio (internal/app/data_models.go:66) is meant to hold tank, int, dex or lowest_hp, defaulting to tank, but nothing reads it.
- Feature 40 in plan/tasks.0.1.md (book of attacks) gives each attack a prio (e.g. con) and a target (1, or r, which looks like random). It's still unchecked.
