# AGENTS.md

This file provides guidance to WARP (warp.dev) when working with code in this repository.

## Quick commands
### Build / run
```bash
# build CLI binary
go build -o werewolf-cli

# run the TUI
./werewolf-cli
```

### Runtime notes (human input flow)
- Press **Space** to advance phases.
- If a human player has an action prompt (Night role actions; Day optional discussion/vote), the UI enters an input mode.
- In input mode:
  - Enter a target **player ID** for actions like attack/protect/investigate/vote.
  - Press **Enter on empty input** to **skip** (discussion/vote are optional; Night actions also allow skipping).
- Night human role prompts are queued and processed in **random order** when multiple human night actions are needed.

### Tests
```bash
# run all package tests
go test ./...

# run tests for a single package
go test ./game

# run a single test (if/when tests exist)
go test ./game -run '^TestName$'
```

### Formatting / basic static checks (no dedicated linter config found)
```bash
# format all Go files
go fmt ./...

# vet all packages
go vet ./...
```

## Runtime requirements
- A Gemini API key is required via environment variable `GEMINI_API_KEY`.
- The `ai` package invokes an external `gemini` CLI binary (via `exec.Command("gemini", "generate", ...)`). Ensure `gemini` is installed and on `PATH` when running the app.

## High-level architecture
This is a Go TUI application (Bubble Tea) that runs a Werewolf game simulation where most players can be AI-controlled (Gemini).

### Package responsibilities
- `main.go`: Application entrypoint and most of the Bubble Tea “screen” logic.
  - Defines the top-level `Model` which delegates input/rendering to a current `viewModel` (screen).
  - Implements `SetupScreen` (collects number of players, role counts, and optional human-player IDs).
  - Implements `GameScreen` (renders the game state and lets you advance phases; also handles interactive input for human players).
- `game/` (`game/game.go`): Core game state machine.
  - Owns `Game` (players, phase/day counters, night/day outcomes, win checks, and a `GameLog` for UI).
  - `AdvancePhase()` moves between Day/Night/End and calls `ProcessNightActions()` / `ProcessDayActions()`.
  - Creates AI players during `NewGame()` for non-human slots.
- `ai/` (`ai/ai.go`): AI decision layer.
  - Defines `AIPlayer` and decision methods (attack/protect/investigate/vote/discussion).
  - Calls Gemini via a shell-out to `gemini generate ...` and parses simple tagged outputs like `TARGET_ID:2` / `VOTE_ID:3`.
  - Has fallbacks (random choices / dummy text) when Gemini calls fail.
- `pkg/common/` (`pkg/common/common.go`): Shared domain types.
  - Role enum (`Villager`, `Werewolf`, `Seer`, `Doctor`), status (`Alive`, `Dead`), and `PlayerInfo` (AI-facing view).
- `ui/` (`ui/components.go`): Styling primitives for the TUI (Lip Gloss styles).

### Data / control flow (big picture)
1. `main.go` starts a Bubble Tea program with `Model`.
2. User proceeds to `SetupScreen`, which emits `SetupCompleteMsg` (number of players, role map, human-player IDs).
3. `Model.Update` receives `SetupCompleteMsg`, constructs `GameScreen`, and `GameScreen` constructs `game.Game` via `game.NewGame()`.
4. Game progression is driven by user input in `GameScreen`:
   - Space bar triggers `gs.game.AdvancePhase()`.
   - If a human action is requested, the UI collects input and sends `MsgHumanActionComplete` back to the top-level model.
5. During `game.ProcessNightActions()` / `game.ProcessDayActions()`, AI players call into `ai.AIPlayer` methods which may call the external `gemini` CLI.

### “Where to change what”
- Add/modify roles or win conditions: `pkg/common/common.go` (types) + `game/game.go` (phase logic) + `ai/ai.go` (AI prompts/parsing) + `main.go` (setup parsing / UI labels).
- Change how the model talks to Gemini (timeouts, model selection, parsing strategy): `ai/ai.go` (`runGeminiCLI`, prompt formats).
- Change TUI layout/styles: `main.go` (screen rendering) and `ui/components.go` (style constants).

## Repo notes
- `go.mod` uses `replace` directives to point `.../ai`, `.../game`, `.../ui` to local directories, so local package edits are picked up without publishing modules.
