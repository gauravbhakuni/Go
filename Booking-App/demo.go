package main

import "fmt"

func main() {

	// Variables and Constants
	// var conferenceName string = "Go Conference" // variable declaration with type
	// var conferenceName = "Go Conference"        // variable declaration without type, type inferred
	//  conferenceName := "Go Conference"           // short variable declaration, only inside functions
	conferenceName := "Go Conference" // variable declaration, can't do this with const only with var
	const conferenceTickets = 50      // constant value
	var remainingTickets uint = 50    // unsigned integer to avoid negative values

	// fmt.Println("Welcome to", conferenceName, "booking application")
	// fmt.Println("We have a total of", conferenceTickets, "tickets and", remainingTickets, "are still available.")
	// fmt.Println("Get your tickets here to attend")

	// using Printf to format output
	fmt.Printf("Welcome to %v booking application\n", conferenceName)
	fmt.Printf("We have a total of %v tickets and %v are still available.\n", conferenceTickets, remainingTickets)
	fmt.Printf("Get your tickets here to attend\n")

	//conferenceTickets = 30 // This will cause a compile-time error because conferenceTickets is a constant

	// Data types
	// var userName string
	// var userTickets int
	// userName = "Alice"
	// userTickets = 2
	// fmt.Printf("User %v booked %v tickets\n", userName, userTickets)

	// User input
	// var userName string
	// var userTickets uint
	// fmt.Println("Enter your name:")
	// fmt.Scan(&userName)
	// fmt.Println("Enter number of tickets:")
	// fmt.Scan(&userTickets)
	// fmt.Printf("Thank you %v for booking %v tickets.\n", userName, userTickets)

	// Arrays
	// var bookings [50]string // array to hold 50 string values
	// bookings[0] = "Alice"
	// bookings[1] = "Bob"
	// fmt.Printf("Array: %v\n", bookings)
	// fmt.Printf("Array length: %v\n", len(bookings))

	// Slices
	// var bookings []string // slice to hold string values
	// bookings = append(bookings, "Alice")
	// bookings = append(bookings, "Bob")
	// fmt.Printf("Slice: %v\n", bookings)
	// fmt.Printf("Slice length: %v\n", len(bookings))

	// Loops only have for loop
	// for i := 0; i < 5; i++ {
	// 	fmt.Printf("Iteration %v\n", i)
	// }

	// for ever loop, provides index and value for each element
	// booking := []string{"john", "alice", "bob"}
	// for index, name := range booking {
	// 	fmt.Printf("Booking %v: %v\n", index+1, name)
	// }

	// while loop using for
	// var i int = 0
	// for i < 5 {
	// 	fmt.Printf("Iteration %v\n", i)
	// 	i++
	// }

	// ticket booking logic
	bookings := []string{}
	for {
		var firstName string
		var lastName string
		var userTickets uint
		var email string

		fmt.Println("Enter your first name:")
		fmt.Scan(&firstName)
		fmt.Println("Enter your last name:")
		fmt.Scan(&lastName)
		fmt.Println("Enter your email address:")
		fmt.Scan(&email)
		fmt.Println("Enter number of tickets:")
		fmt.Scan(&userTickets)

		if userTickets > remainingTickets {
			fmt.Printf("We only have %v tickets remaining, so you can't book %v tickets\n", remainingTickets, userTickets)
			continue
		}

		remainingTickets = remainingTickets - userTickets
		bookings = append(bookings, firstName+" "+lastName)

		fmt.Printf("Thank you %v %v for booking %v tickets. You will receive a confirmation email at %v\n", firstName, lastName, userTickets, email)
		fmt.Printf("%v tickets remaining for %v\n", remainingTickets, conferenceName)
		fmt.Printf("Current bookings: %v\n", bookings)

		if remainingTickets == 0 {
			fmt.Println("Our conference is booked out. Come back next year.")
			break
		}
	}
}
