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
	sc        *bufio.Scanner
	startSeen bool
	endSeen   bool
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
				return nil, fmt.Errorf("handling start room: %w", err)
			}
			continue
		}

		if line == "##end" {
			if err := p.handleEnd(); err != nil {
				return nil, fmt.Errorf("handling end room: %w", err)
			}
			continue
		}

		fmt.Println(line)
	}

	fmt.Println(p.input.EndRoom)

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

	line := p.sc.Text()
	startRoom, err := parseRoom(line)
	if err != nil {
		return fmt.Errorf("parsing room: %w", err)
	}

	p.input.StartRoom = startRoom
	p.startSeen = true

	return nil
}

func (p *Parser) handleEnd() error {
	if p.endSeen {
		return errors.New("end marker duplicated")
	}

	if scanned := p.sc.Scan(); !scanned {
		return errors.New("file ended unexpectedly")
	}

	line := p.sc.Text()
	endRoom, err := parseRoom(line)
	if err != nil {
		return fmt.Errorf("parsing room: %w", err)
	}

	p.input.EndRoom = endRoom
	p.endSeen = true

	return nil
}

func parseRoom(line string) (*model.Room, error) {
	roomParts := strings.Split(line, " ")

	if len(roomParts) != 3 {
		return nil, errors.New("room malformed")
	}

	x, err := strconv.Atoi(roomParts[1])
	if err != nil {
		return nil, fmt.Errorf("x atoi conversion: %w", err)
	}

	y, err := strconv.Atoi(roomParts[2])
	if err != nil {
		return nil, fmt.Errorf("y atoi conversion: %w", err)
	}

	return &model.Room{
		Name: roomParts[0],
		X:    x,
		Y:    y,
	}, nil
}
