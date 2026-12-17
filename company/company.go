package company

import (
	"errors"
	"fmt"
)

// с1
type Employee interface {
	GetDetails() string
}

// с2
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"Full-Time Employee | ID: %d | Name: %s | Monthly Salary: %.2f",
		e.ID,
		e.Name,
		e.MonthlySalary,
	)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"Part-Time Employee | ID: %d | Name: %s | Hourly Rate: %.2f | Hours Worked: %.2f | Total Payment: %.2f",
		e.ID,
		e.Name,
		e.HourlyRate,
		e.HoursWorked,
		e.HourlyRate*e.HoursWorked,
	)
}

// с3
type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

// с4
func (c *Company) AddEmployee(id uint64, e Employee) error {
	_, exists := c.Employees[id]

	if exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.Employees[id] = e

	return nil
}

// с5
func (c *Company) ListEmployees() {

	if len(c.Employees) == 0 {
		fmt.Println("No employees found.")
		return
	}

	fmt.Println("=== Employee List ===")

	for _, employee := range c.Employees {
		fmt.Println(employee.GetDetails())
	}
}

func RunMenu() {
	company := NewCompany()

	fullTime := FullTimeEmployee{
		ID:            1,
		Name:          "Alice",
		MonthlySalary: 500000,
	}

	err := company.AddEmployee(1, fullTime)

	if err != nil {
		fmt.Println("Error:", err)
	}

	partTime := PartTimeEmployee{
		ID:          2,
		Name:        "Bob",
		HourlyRate:  3000,
		HoursWorked: 40,
	}

	err = company.AddEmployee(2, partTime)

	if err != nil {
		fmt.Println("Error:", err)
	}
	duplicate := FullTimeEmployee{
		ID:            1,
		Name:          "Charlie",
		MonthlySalary: 600000,
	}

	err = company.AddEmployee(1, duplicate)

	if err != nil {
		fmt.Println("Error:", err)
	}
	company.ListEmployees()
}

var _ = errors.New
