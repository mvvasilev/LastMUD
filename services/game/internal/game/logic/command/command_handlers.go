package command

import (
	"code.haedhutner.dev/mvv/LastMUD/services/game/internal/ecs"
	"code.haedhutner.dev/mvv/LastMUD/services/game/internal/game/data"
	"code.haedhutner.dev/mvv/LastMUD/services/game/internal/game/logic/world"
	"code.haedhutner.dev/mvv/LastMUD/shared/log"
	"golang.org/x/crypto/bcrypt"
	"regexp"
	"time"
)

type handler func(w *ecs.World, delta time.Duration, player ecs.Entity, args map[string]data.Arg) (err error)

var handlers = map[data.Command]handler{
	data.CommandSay:      handleSay,
	data.CommandQuit:     handleQuit,
	data.CommandRegister: handleRegister,
	data.CommandLogin:    handleLogin,
	data.CommandLook:     handleLook,
	data.CommandMove:     handleMove,
}

func handleSay(w *ecs.World, _ time.Duration, player ecs.Entity, args data.ArgsMap) (err error) {
	playerRoom, ok := ecs.GetComponent[data.InRoomComponent](w, player)

	if !ok {
		return createCommandError("You aren't in a room!")
	}

	playerName, ok := ecs.GetComponent[data.NameComponent](w, player)

	if !ok {
		return createCommandError("You have no name!")
	}

	allPlayersInRoom := ecs.QueryEntitiesWithComponent(w, func(comp data.InRoomComponent) bool {
		return comp.Room == playerRoom.Room
	})

	message, err := arg[string](args, data.ArgMessageContent)

	if err != nil {
		return err
	}

	if message == "" {
		return nil
	}

	for p := range allPlayersInRoom {
		world.SendMessageToPlayer(w, p, playerName.Name+": "+message)
	}

	return
}

func handleQuit(w *ecs.World, _ time.Duration, player ecs.Entity, _ data.ArgsMap) (err error) {
	connId, ok := ecs.GetComponent[data.ConnectionIdComponent](w, player)

	if !ok {
		return createCommandError("No ConnectionId associated with player", player.AsUUID().String())
	}

	world.CreateClosingGameOutput(w, connId.ConnectionId, []byte("Goodbye!"))

	return
}

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,16}$`)
var passwordRegex = regexp.MustCompile(`^[a-zA-Z0-9!@#$%^&*()_+\-=\[\]{}|;:',.<>/?]{6,12}$`)

func handleRegister(w *ecs.World, delta time.Duration, player ecs.Entity, args data.ArgsMap) (err error) {
	accountName, err := arg[string](args, data.ArgAccountName)

	if err != nil {
		return err
	}

	if !usernameRegex.MatchString(accountName) {
		world.SendMessageToPlayer(w, player, "Registration: Username must only contain letters, numbers, dashes (-) and underscores (_), and be at most 16 characters in length.")
		return
	}

	accountPassword, err := arg[string](args, data.ArgAccountPassword)

	if err != nil {
		return err
	}

	if !passwordRegex.MatchString(accountPassword) {
		world.SendMessageToPlayer(w, player, "Registration: Password must be between 6 and 12 characters in length")
		return
	}

	// TODO: Validate username doesn't exist already ( Need auth service, gRPC etc. )

	encryptedPassword, err := bcrypt.GenerateFromPassword([]byte(accountPassword), bcrypt.DefaultCost)

	if err != nil {
		return err
	}

	account := world.CreateAccount(w, accountName, encryptedPassword)

	ecs.SetComponent(w, player, data.ParentComponent{Entity: account})

	world.SendMessageToPlayer(w, player, "Account created successfully! Welcome to LastMUD!")

	defaultRoom, err := ecs.GetResource[ecs.Entity](w, data.ResourceDefaultRoom)

	if err != nil {
		log.Error("Unable to locate default room")
		world.SendMessageToPlayer(w, player, "Welcome to LastMUD! Your account was created, but you could not be joined to a room. Please try again later!")
		return
	}

	ecs.SetComponent(w, player, data.NameComponent{Name: accountName})
	ecs.SetComponent(w, player, data.InRoomComponent{Room: defaultRoom})
	ecs.SetComponent(w, player, data.PlayerStateComponent{State: data.PlayerStatePlaying})

	return
}

func handleLogin(w *ecs.World, delta time.Duration, player ecs.Entity, args data.ArgsMap) (err error) {
	// TODO: Need auth service ( gRPC, etc. )
	return
}

func handleLook(w *ecs.World, delta time.Duration, player ecs.Entity, args data.ArgsMap) (err error) {
	room, ok := ecs.GetComponent[data.InRoomComponent](w, player)

	if !ok {
		world.SendMessageToPlayer(w, player, "You are not currently in any room")
		return
	}

	roomName, _ := ecs.GetComponent[data.NameComponent](w, room.Room)
	roomDesc, _ := ecs.GetComponent[data.DescriptionComponent](w, room.Room)

	world.SendMessageToPlayer(w, player, "Current Room: "+roomName.Name)
	world.SendMessageToPlayer(w, player, "Description: "+roomDesc.Description)

	return
}

func handleMove(w *ecs.World, delta time.Duration, player ecs.Entity, args data.ArgsMap) (err error) {
	direction, ok := args[data.ArgDirection]

	if !ok {
		return createCommandError("No valid direction provided")
	}

	room, ok := ecs.GetComponent[data.InRoomComponent](w, player)

	if !ok {
		world.SendMessageToPlayer(w, player, "You are not currently in any room")
		return
	}

	roomNeighbors, ok := ecs.GetComponent[data.NeighborsComponent](w, room.Room)

	if !ok {
		world.SendMessageToPlayer(w, player, "Looking around, you realize that there is no direction you can move in. You are stuck here.")
		return
	}

	// TODO: This is stupid, replace with a map
	switch direction.Value {
	case data.DirectionUp:
		if roomNeighbors.Up == ecs.NilEntity() {
			world.SendMessageToPlayer(w, player, "That way is blocked!")
			return
		} else {
			world.MovePlayerToRoom(w, player, roomNeighbors.Up)
		}
	case data.DirectionDown:
		if roomNeighbors.Down == ecs.NilEntity() {
			world.SendMessageToPlayer(w, player, "That way is blocked!")
			return
		} else {
			world.MovePlayerToRoom(w, player, roomNeighbors.Down)
		}
	case data.DirectionWest:
		if roomNeighbors.West == ecs.NilEntity() {
			world.SendMessageToPlayer(w, player, "That way is blocked!")
			return
		} else {
			world.MovePlayerToRoom(w, player, roomNeighbors.West)
		}
	case data.DirectionEast:
		if roomNeighbors.East == ecs.NilEntity() {
			world.SendMessageToPlayer(w, player, "That way is blocked!")
			return
		} else {
			world.MovePlayerToRoom(w, player, roomNeighbors.East)
		}
	case data.DirectionNorth:
		if roomNeighbors.North == ecs.NilEntity() {
			world.SendMessageToPlayer(w, player, "That way is blocked!")
			return
		} else {
			world.MovePlayerToRoom(w, player, roomNeighbors.North)
		}
	case data.DirectionSouth:
		if roomNeighbors.South == ecs.NilEntity() {
			world.SendMessageToPlayer(w, player, "That way is blocked!")
			return
		} else {
			world.MovePlayerToRoom(w, player, roomNeighbors.South)
		}
	default:
		world.SendMessageToPlayer(w, player, "You can't move there!")
	}

	return
}
