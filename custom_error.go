package main

import "fmt"

func main() {
	err := saveData("Dontol",nil)

	if err != nil {
		if validationErr, ok := err.(*validationError) ; ok {
			fmt.Println("validation error :", validationErr.Error())
		} else if notFoundErr, ok := err.(*notFoundError) ; ok {
			fmt.Println("not found error:", notFoundErr.Error())
		} else {
			fmt.Println("Unknown Error")
		}
	} else {
			fmt.Println("Success")
	}
}

func saveData(id string, data any) error {
	if id == "" {
		return &validationError{Message: "validation error"}
	} 

	if id != "Arya" {
		return &notFoundError{Message: "not found error"}
	} 

	return nil
}

type validationError struct {
	Message string
}

func (v *validationError) Error() string {
	return v.Message
}

type notFoundError struct {
	Message string
}

func (v *notFoundError) Error() string {
	return v.Message
}