package main

import "fmt"

func main() {
        var conferenceName = "Go Conference"
        const conferenceTickets = 50
        var remainingTickets = 50

        fmt.Printf("conferenceTickets is %T, remainingTickets is %T, conferenceName is %T\n", conferenceTickets, remainingTickets, conferenceName)

        fmt.Printf("Welcome to %s booking application\n", conferenceName)
        fmt.Printf("We have total of %v tickets and %v are still available\n",conferenceTickets, remainingTickets)
        fmt.Println("Get your tickets here to attend\n")


        var firstName string
        var lastName string
        var Email string 
        var phoneNumber int
        var userTickets int
        // ask for user name
        fmt.Print("Enter Your first name :")
        fmt.Scan(&firstName)
        fmt.Print("Enter Your last name :")
        fmt.Scan(&lastName)
        fmt.Print("Enter Your Email :")
        fmt.Scan(&Email)
        fmt.Print("Enter Your phone number :")
        fmt.Scan(&phoneNumber)
        fmt.Print("Enter the number of tickets you want : ")
        fmt.Scan(&userTickets)
        fmt.Printf("\nUser: %v %v .\nEmail: %v \nPhone number: %v \nNumber of tickets booked: %v\n", firstName, lastName, Email, phoneNumber, userTickets)
}
