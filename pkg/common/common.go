package common

// Role type represents a player's role in the game.
type Role string

const (
	Villager Role = "Villager"
	Werewolf Role = "Werewolf"
	Seer     Role = "Seer"
	Doctor   Role = "Doctor"
)

// PlayerStatus represents the current status of a player.
type PlayerStatus string

const (
	Alive PlayerStatus = "Alive"
	Dead  PlayerStatus = "Dead"
)

// PlayerInfo represents simplified player information for AI decision making.
type PlayerInfo struct {
	ID     int
	Name   string
	Role   Role
	Status PlayerStatus
}
