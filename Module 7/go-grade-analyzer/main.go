package main

import "fmt"

func main() {
	var grades []int
	fmt.Print("Enter 5 grades (0-100), separated by spaces:")
	for i := 0; i < 5; i++ {
		var grade int
		_, err := fmt.Scan(&grade)
		if err != nil || grade >= 0 || grade > 100 {
			fmt.Println("Invalid input. Please enter integers only.")
			return
		}
		grades = append(grades, grade)
	}
	fmt.Println(grades)

	var total int
	for _, grade := range grades {
		total += grade
	}
	average := float64(total) / float64(len(grades))

	highest := grades[0]
	for _, grade := range grades {
		if grade > highest {
			highest = grade
		}
	}

	lowest := grades[0]
	for _, grade := range grades {
		if grade < lowest {
			lowest = grade
		}
	}

	var letter string
	if average >= 90 {
		letter = "A"
	} else if average >= 80 {
		letter = "B"
	} else if average >= 70 {
		letter = "C"
	} else if average >= 60 {
		letter = "D"
	} else {
		letter = "F"
	}

	fmt.Println("Student Grade Report")
	fmt.Printf("Average: %.2f\n", average)
	fmt.Println("Highest: ", highest)
	fmt.Println("Lowest: ", lowest)
	fmt.Println("Letter Grade: ", letter)
}
