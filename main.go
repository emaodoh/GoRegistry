package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	userRegistry, err := openRegister()
	if err != nil {
		fmt.Println(err)
		return
	}
	var userInput string

	for {
		fmt.Println()
		fmt.Println("1.Add User\n2.find user\n3.Delete user\n4.show all users\n5.exit")
		fmt.Print("Enter opration: ")
		fmt.Scan(&userInput)
		userInput = strings.ToLower(userInput)
		numUserInput, err := strconv.Atoi(userInput)
		if err != nil {
			fmt.Printf("%s is not a number select the number of the operation and press enter", userInput)
		}

		if numUserInput == 5 {
			break
		}

		switch numUserInput {
		case 1:
			var userNameToAdd string
			fmt.Print("Enter user name to add: ")
			fmt.Scan(&userNameToAdd)
			userNameToAdd = strings.ToLower(userNameToAdd)

			age, avaliable := userRegistry[userNameToAdd]

			if avaliable {
				fmt.Printf("user alread exited with Age %v", age)
			} else {
				var userAgeToAdd string
				fmt.Print("Enter the Age of the user: ")
				fmt.Scan(&userAgeToAdd)
				vUserAgeToAdd, err := strconv.Atoi(userAgeToAdd)

				if err != nil {
					fmt.Printf("%v is not a number\n", err)
				}
				userRegistry[userNameToAdd] = vUserAgeToAdd
			}

		case 2:
			var userNameToCheck string
			fmt.Print("Enter user name to check: ")

			fmt.Scan(&userNameToCheck)
			userNameToCheck = strings.ToLower(userNameToCheck)

			age, avaliable := userRegistry[userNameToCheck]

			if avaliable {
				fmt.Printf("%v's age is %v\n", userNameToCheck, age)
			} else {
				fmt.Printf("%v's is not found\n", userNameToCheck)

			}
		case 3:
			fmt.Print("Enter user name to delete: ")
			var userNameToDelete string
			fmt.Scan(&userNameToDelete)
			userNameToDelete = strings.ToLower(userNameToDelete)
			_, avaliable := userRegistry[userNameToDelete]
			if avaliable {
				delete(userRegistry, userNameToDelete)
				fmt.Println("User deleted successfully")
			} else {
				fmt.Printf("%v is not in the list you can select 1 to Add\n", userNameToDelete)
			}

		case 4:
			for names, age := range userRegistry {
				fmt.Printf("Name: %v  Age %v\n", names, age)
			}

		}
	}
	var b strings.Builder
	for names, age := range userRegistry {
		num := strconv.Itoa(age)
		data := names + "," + num
		b.WriteString(data)
		b.WriteString("\n")
	}

	bb := b.String()
	errWrite := os.WriteFile("list.txt", []byte(bb), 0666)
	if errWrite != nil {
		fmt.Println(errWrite)
		return
	}

}
