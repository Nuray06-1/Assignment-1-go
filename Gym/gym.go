package Gym

import (
	"errors"
	"fmt"
	"sort"
)

type Member interface {
	GetDetails() string
}

type BasicMember struct {
	Name       string
	MonthlyFee float64
}

func NewBasicMember(name string, monthlyFee float64) BasicMember {
	return BasicMember{Name: name, MonthlyFee: monthlyFee}
}

func (b BasicMember) GetDetails() string {
	return fmt.Sprintf("BasicMember: %s | fee=%.2f", b.Name, b.MonthlyFee)
}

type PremiumMember struct {
	Name                  string
	MonthlyFee            float64
	PersonalTrainer       bool
	FreezeDaysPerYear     int
}

func NewPremiumMember(name string, monthlyFee float64, trainer bool, freezeDays int) PremiumMember {
	return PremiumMember{
		Name:              name,
		MonthlyFee:        monthlyFee,
		PersonalTrainer:   trainer,
		FreezeDaysPerYear: freezeDays,
	}
}

func (p PremiumMember) GetDetails() string {
	return fmt.Sprintf("PremiumMember: %s | fee=%.2f | trainer=%v | freezeDays=%d",
		p.Name, p.MonthlyFee, p.PersonalTrainer, p.FreezeDaysPerYear)
}

type Gym struct {
	Members map[uint64]Member
}

func NewGym() *Gym {
	return &Gym{Members: make(map[uint64]Member)}
}

func (g *Gym) AddMember(id uint64, m Member) error {
	if id == 0 {
		return errors.New("member id cannot be 0")
	}
	if _, exists := g.Members[id]; exists {
		return fmt.Errorf("member id %d already exists", id)
	}
	g.Members[id] = m
	return nil
}

func (g *Gym) ListMembers() {
	if len(g.Members) == 0 {
		fmt.Println("No members yet.")
		return
	}

	ids := make([]uint64, 0, len(g.Members))
	for id := range g.Members {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	fmt.Println("Members list:")
	for _, id := range ids {
		fmt.Printf("- ID=%d | %s\n", id, g.Members[id].GetDetails())
	}
}
