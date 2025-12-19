package Hotel

import (
	"errors"
	"fmt"
	"sort"
)

type Room struct {
	RoomNumber    string
	Type          string
	PricePerNight float64
	IsOccupied    bool
}

type Hotel struct {
	Rooms map[string]Room
}

func NewHotel() *Hotel {
	return &Hotel{Rooms: make(map[string]Room)}
}

func (h *Hotel) AddRoom(roomNumber, roomType string, pricePerNight float64) error {
	if roomNumber == "" {
		return errors.New("room number cannot be empty")
	}
	if pricePerNight <= 0 {
		return errors.New("price must be > 0")
	}
	if _, exists := h.Rooms[roomNumber]; exists {
		return fmt.Errorf("room %s already exists", roomNumber)
	}

	h.Rooms[roomNumber] = Room{
		RoomNumber:    roomNumber,
		Type:          roomType,
		PricePerNight: pricePerNight,
		IsOccupied:    false,
	}
	return nil
}

func (h *Hotel) CheckIn(roomNumber string) error {
	room, ok := h.Rooms[roomNumber]
	if !ok {
		return fmt.Errorf("room %s not found", roomNumber)
	}
	if room.IsOccupied {
		return fmt.Errorf("room %s is already occupied", roomNumber)
	}
	room.IsOccupied = true
	h.Rooms[roomNumber] = room
	return nil
}

func (h *Hotel) CheckOut(roomNumber string) error {
	room, ok := h.Rooms[roomNumber]
	if !ok {
		return fmt.Errorf("room %s not found", roomNumber)
	}
	if !room.IsOccupied {
		return fmt.Errorf("room %s is not occupied", roomNumber)
	}
	room.IsOccupied = false
	h.Rooms[roomNumber] = room
	return nil
}

func (h *Hotel) ListVacantRooms() []Room {
	var vacant []Room
	for _, room := range h.Rooms {
		if !room.IsOccupied {
			vacant = append(vacant, room)
		}
	}

	sort.Slice(vacant, func(i, j int) bool {
		return vacant[i].RoomNumber < vacant[j].RoomNumber
	})

	return vacant
}
