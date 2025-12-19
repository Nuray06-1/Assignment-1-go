package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Nuray06-1/assignment1go/Employee"
	"github.com/Nuray06-1/assignment1go/Gym"
	"github.com/Nuray06-1/assignment1go/Hotel"
	"github.com/Nuray06-1/assignment1go/Wallet"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== Assignment 1: Go Basics ===")
		fmt.Println("1) Task 1: Hotel Room Reservation System")
		fmt.Println("2) Task 2: Employee & Interfaces")
		fmt.Println("3) Task 3: Gym Membership Management")
		fmt.Println("4) Task 4: Wallet Transaction Simulation")
		fmt.Println("0) Exit")
		fmt.Print("Choose: ")

		choice := readInt(reader)
		switch choice {
		case 1:
			runHotelMenu(reader)
		case 2:
			runEmployeeDemo()
		case 3:
			runGymMenu(reader)
		case 4:
			runWalletMenu(reader)
		case 0:
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func runHotelMenu(reader *bufio.Reader) {
	h := Hotel.NewHotel()

	h.AddRoom("178", "Single", 180)
	h.AddRoom("109", "Single", 900)
	h.AddRoom("871", "Double", 22345)
	h.AddRoom("123", "Suite", 9876)

	for {
		fmt.Println("\n--- Hotel Menu ---")
		fmt.Println("1) Add room")
		fmt.Println("2) Check-in")
		fmt.Println("3) Check-out")
		fmt.Println("4) List vacant rooms")
		fmt.Println("0) Back")
		fmt.Print("Choose: ")

		choice := readInt(reader)
		switch choice {
		case 1:
			fmt.Print("Room number: ")
			roomNum := readLine(reader)

			fmt.Print("Type (Single/Double/Suite): ")
			roomType := readLine(reader)

			fmt.Print("Price per night: ")
			price := readFloat(reader)

			if err := h.AddRoom(roomNum, roomType, price); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Room added.")
			}
		case 2:
			fmt.Print("Room number to check-in: ")
			roomNum := readLine(reader)

			if err := h.CheckIn(roomNum); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Checked in successfully.")
			}
		case 3:
			fmt.Print("Room number to check-out: ")
			roomNum := readLine(reader)

			if err := h.CheckOut(roomNum); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Checked out successfully.")
			}
		case 4:
			vacant := h.ListVacantRooms()
			if len(vacant) == 0 {
				fmt.Println("No vacant rooms.")
			} else {
				fmt.Println("Vacant rooms:")
				for _, r := range vacant {
					fmt.Printf("- #%s | %s | %.2f | occupied=%v\n", r.RoomNumber, r.Type, r.PricePerNight, r.IsOccupied)
				}
			}
		case 0:
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func runEmployeeDemo() {
	fmt.Println("\n--- Employee Demo (Interface + Slice + Loop) ---")

	employees := []Employee.Employee{
		Employee.NewFullTime(350000, 0.12),
		Employee.NewPartTime(2500, 60),
		Employee.NewContractor(150000, 3),
		Employee.NewIntern(7000, 18),
	}

	for i, e := range employees {
		fmt.Printf("\nEmployee #%d: %s\n", i+1, e.GetType())
		fmt.Printf("Work hours: %d\n", e.GetWorkHours())
		fmt.Printf("Bonus: %.2f\n", e.CalculateBonus())
		fmt.Printf("Total salary: %.2f\n", e.CalculateSalary())
	}
}

func runGymMenu(reader *bufio.Reader) {
	g := Gym.NewGym()

	for {
		fmt.Println("\n--- Gym Menu ---")
		fmt.Println("1) Add basic member")
		fmt.Println("2) Add premium member")
		fmt.Println("3) List members")
		fmt.Println("0) Back")
		fmt.Print("Choose: ")

		choice := readInt(reader)
		switch choice {
		case 1:
			fmt.Print("Member ID (uint64): ")
			id := readUint64(reader)

			fmt.Print("Name: ")
			name := readLine(reader)

			fmt.Print("Monthly fee: ")
			fee := readFloat(reader)

			m := Gym.NewBasicMember(name, fee)
			if err := g.AddMember(id, m); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Basic member added.")
			}
		case 2:
			fmt.Print("Member ID (uint64): ")
			id := readUint64(reader)

			fmt.Print("Name: ")
			name := readLine(reader)

			fmt.Print("Monthly fee: ")
			fee := readFloat(reader)

			fmt.Print("Personal trainer included? (yes/no): ")
			ans := strings.ToLower(readLine(reader))
			trainer := ans == "yes" || ans == "y"

			fmt.Print("Freeze days per year: ")
			freeze := readInt(reader)

			m := Gym.NewPremiumMember(name, fee, trainer, freeze)
			if err := g.AddMember(id, m); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Premium member added.")
			}
		case 3:
			g.ListMembers()
		case 0:
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func runWalletMenu(reader *bufio.Reader) {
	w := Wallet.NewWallet()

	for {
		fmt.Println("\n--- Wallet Menu ---")
		fmt.Println("1) Add money")
		fmt.Println("2) Spend money")
		fmt.Println("3) Process sample transactions (slice + loop)")
		fmt.Println("4) Show balance")
		fmt.Println("0) Back")
		fmt.Print("Choose: ")

		choice := readInt(reader)
		switch choice {
		case 1:
			fmt.Print("Amount to add: ")
			amount := readFloat(reader)
			if err := w.AddMoney(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Added. Balance: %.2f\n", w.GetBalance())
			}
		case 2:
			fmt.Print("Amount to spend: ")
			amount := readFloat(reader)
			if err := w.SpendMoney(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Spent. Balance: %.2f\n", w.GetBalance())
			}
		case 3:
			transactions := []Wallet.Transaction{
				{Kind: Wallet.Add, Amount: 5000},
				{Kind: Wallet.Add, Amount: 12000},
				{Kind: Wallet.Spend, Amount: 3000},
				{Kind: Wallet.Spend, Amount: 20000},
				{Kind: Wallet.Add, Amount: 1500},
			}
			w.ProcessTransactions(transactions)
		case 4:
			fmt.Printf("Balance: %.2f\n", w.GetBalance())
			w.PrintHistory()
		case 0:
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func readLine(reader *bufio.Reader) string {
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func readInt(reader *bufio.Reader) int {
	for {
		s := readLine(reader)
		v, err := strconv.Atoi(s)
		if err == nil {
			return v
		}
		fmt.Print("Enter a valid integer: ")
	}
}

func readUint64(reader *bufio.Reader) uint64 {
	for {
		s := readLine(reader)
		v, err := strconv.ParseUint(s, 10, 64)
		if err == nil {
			return v
		}
		fmt.Print("Enter a valid uint64: ")
	}
}

func readFloat(reader *bufio.Reader) float64 {
	for {
		s := readLine(reader)
		v, err := strconv.ParseFloat(s, 64)
		if err == nil {
			return v
		}
		fmt.Print("Enter a valid number: ")
	}
}
