package demo

import (
	"errors"
	"strings"
)

type BU struct {
	ID   int
	Name string
}

type Employee struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	BU       BU     `json:"bu"`
	IsActive bool   `json:"is_active"`
}

var TIBCO_BU = BU{
	ID:   2,
	Name: "TIBCO Software",
}

var employees []Employee = []Employee{
	{
		ID:       123321,
		Name:     "Vijay Nalawade",
		BU:       TIBCO_BU,
		IsActive: true,
	},
	{
		ID:       123298,
		Name:     "Ashutosh Bhide",
		BU:       TIBCO_BU,
		IsActive: true,
	},
	{
		ID:       123634,
		Name:     "Tracy Li",
		BU:       TIBCO_BU,
		IsActive: false,
	},
	{
		ID:       156125,
		Name:     "Abhijit Wakchaure",
		BU:       TIBCO_BU,
		IsActive: true,
	},
	{
		ID:       163629,
		Name:     "Sagar Patil",
		BU:       TIBCO_BU,
		IsActive: true,
	},
}

func LookupEmployeeByName(name string) ([]Employee, error) {
	if len(name) == 0 {
		return nil, errors.New("Name is required")
	}
	var output []Employee
	for _, emp := range employees {
		if strings.Contains(strings.ToLower(emp.Name), strings.ToLower(name)) {
			output = append(output, emp)
		}
	}
	if len(output) == 0 {
		return nil, errors.New("Could not find employee with given name")
	}
	return output, nil
}

func IsActive(employeeID int) (bool, error) {
	if employeeID < 0 {
		return false, errors.New("Employee ID cannot be negative number")
	}
	for _, emp := range employees {
		if employeeID == emp.ID {
			return emp.IsActive, nil
		}
	}
	return false, errors.New("Could not find employee with given ID")
}
