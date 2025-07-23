package command

import (
	"code.haedhutner.dev/mvv/LastMUD/services/game/internal/game/data"
	"code.haedhutner.dev/mvv/LastMUD/services/game/internal/gameutils"
	"strings"
)

type commandParser = func(tokens []data.Token) (matches bool, args data.ArgsMap)

var parsers = map[data.Command]commandParser{
	data.CommandSay: func(tokens []data.Token) (matches bool, args data.ArgsMap) {
		matches = len(tokens) > 1
		matches = matches && gameutils.OneOf(tokens[0].Lexeme, "say", "lc", "localchat")

		if !matches {
			return
		}

		var lexemes []string

		for _, t := range tokens[1:] {
			lexemes = append(lexemes, t.Lexeme)
		}

		args = data.ArgsMap{
			data.ArgMessageContent: {Value: strings.Join(lexemes, " ")},
		}

		return
	},
	data.CommandQuit: func(tokens []data.Token) (matches bool, args data.ArgsMap) {
		matches = len(tokens) >= 1
		matches = matches && gameutils.OneOf(tokens[0].Lexeme, "quit", "disconnect", "q", "leave")

		return
	},
	data.CommandRegister: func(tokens []data.Token) (matches bool, args data.ArgsMap) {
		matches = len(tokens) >= 3
		matches = matches && gameutils.OneOf(tokens[0].Lexeme, "register", "signup")

		if !matches {
			return
		}

		accountName := tokens[1].Lexeme
		accountPassword := tokens[2].Lexeme

		args = data.ArgsMap{
			data.ArgAccountName:     {Value: accountName},
			data.ArgAccountPassword: {Value: accountPassword},
		}

		return
	},
	data.CommandLogin: func(tokens []data.Token) (matches bool, args data.ArgsMap) {
		matches = len(tokens) >= 3
		matches = matches && gameutils.OneOf(tokens[0].Lexeme, "login", "signin")

		if !matches {
			return
		}

		accountName := tokens[1].Lexeme
		accountPassword := tokens[2].Lexeme

		args = data.ArgsMap{
			data.ArgAccountName:     {Value: accountName},
			data.ArgAccountPassword: {Value: accountPassword},
		}

		return
	},
	data.CommandLook: func(tokens []data.Token) (matches bool, args data.ArgsMap) {
		matches = len(tokens) >= 1
		matches = matches && gameutils.OneOf(tokens[0].Lexeme, "look")

		return
	},
	data.CommandMove: func(tokens []data.Token) (matches bool, args data.ArgsMap) {
		matches = len(tokens) >= 1
		matches = matches && gameutils.OneOf(tokens[0].Lexeme, "move", "walk", "run", "go")

		if !matches {
			return
		}

		dirName := tokens[1].Lexeme
		var direction data.Direction

		switch dirName {
		case "e", "east":
			direction = data.DirectionEast
		case "w", "west":
			direction = data.DirectionWest
		case "n", "north":
			direction = data.DirectionNorth
		case "s", "south":
			direction = data.DirectionSouth
		case "u", "up":
			direction = data.DirectionUp
		case "d", "down":
			direction = data.DirectionDown
		default:
			return false, args
		}

		args = data.ArgsMap{
			data.ArgDirection: {Value: direction},
		}

		return
	},
}

func ParseCommand(tokens ...data.Token) (cmd data.Command, args data.ArgsMap, ok bool) {
	for cmd, parser := range parsers {
		match, args := parser(tokens)

		if !match {
			continue
		}

		return cmd, args, true
	}

	return data.CommandNoOp, nil, false
}
