package parser

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"01.tomorrow-school.ai/git/bsagidan/lem-in.git/internal/model"
)

type Parser struct {
	input     model.Input
	startSeen bool
	sc        *bufio.Scanner
}

func NewParser() *Parser {
	return &Parser{
		input:     model.Input{},
		startSeen: false,
	}
}

func (p *Parser) Parse(filePath string) (*model.Input, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("opening file: %w", err)
	}
	defer file.Close()

	p.sc = bufio.NewScanner(file)

	p.sc.Scan()
	ants := p.sc.Text()
	if err := p.handleAnts(ants); err != nil {
		return nil, fmt.Errorf("handling ants: %w", err)
	}

	for p.sc.Scan() {
		line := p.sc.Text()

		if line == "##start" {
			if err := p.handleStart(); err != nil {
				return nil, fmt.Errorf("handling start: %w", err)
			}

			continue
		}

		fmt.Println(line)
	}

	fmt.Println(p.input.StartRoom)

	return nil, nil
}

func (p *Parser) handleAnts(ants string) error {
	antsInt, err := strconv.Atoi(ants)
	if err != nil {
		return errors.New("ants must be int")
	}

	if antsInt <= 0 {
		return errors.New("ants must be more than 0")
	}

	p.input.Ants = antsInt

	return nil
}

func (p *Parser) handleStart() error {
	if p.startSeen {
		return errors.New("start marker duplicated")
	}

	if scanned := p.sc.Scan(); !scanned {
		return errors.New("file ended unexpectedly")
	}

	startRoomLine := p.sc.Text()
	startRoomParts := strings.Split(startRoomLine, " ")

	if len(startRoomParts) != 3 {
		return errors.New("start room malformed")
	}

	var startRoom model.Room
	startRoom.Name = startRoomParts[0]

	x, err := strconv.Atoi(startRoomParts[1])
	if err != nil {
		return fmt.Errorf("x atoi conversion: %w", err)
	}
	startRoom.X = x

	y, err := strconv.Atoi(startRoomParts[2])
	if err != nil {
		return fmt.Errorf("y atoi conversion: %w", err)
	}
	startRoom.Y = y

	p.input.StartRoom = startRoom
	p.startSeen = true

	return nil
}
