package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Welcome to the Bison Up Conference!")
	tickets := 50
	fmt.Println("Available tickets: ", tickets)

	bookings := []string{}
	ticketsSold := 0
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Enter your first name: ")
		if !scanner.Scan() {
			return
		}
		firstName := strings.TrimSpace(scanner.Text())

		fmt.Print("Enter your last name: ")
		if !scanner.Scan() {
			return
		}
		lastName := strings.TrimSpace(scanner.Text())

		fullName := firstName + " " + lastName

		fmt.Print("Enter your email: ")
		if !scanner.Scan() {
			return
		}
		email := strings.TrimSpace(scanner.Text())

		fmt.Print("Enter number of tickets: ")
		if !scanner.Scan() {
			return
		}
		quantity, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))

		if firstName == "" || lastName == "" || email == "" || err != nil || quantity <= 0 || quantity > tickets {
			fmt.Println("Invalid input.")
			return
		}

		tickets -= quantity
		ticketsSold += quantity
		booking := fullName + " - " + strconv.Itoa(quantity) + " tickets\n"
		bookings = append(bookings, booking)

		fmt.Printf("Thanks %s for requesting %d tickets.\n", fullName, quantity)
		fmt.Println("Confirmation email address: ", email)
		fmt.Println(tickets, " tickets remaining for Bison Up Conference")

		fmt.Println("Current Bookings:")
		for i, booking := range bookings {
			fmt.Printf("%d. %s", i+1, booking)
		}

		fmt.Print("Book another reservation? (y/n): ")
		if !scanner.Scan() {
			return
		}
		response := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if response != "y" {
			fmt.Println("Total bookings: ", len(bookings))
			fmt.Printf("Tickets sold: %d\nTickets remaining: %d", ticketsSold, tickets)
			break
		}
	}
}
