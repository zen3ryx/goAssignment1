package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Rate: %.2f | Hours: %.1f | Pay: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, e.HourlyRate*e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees.")
		return
	}
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}

func RunDemo() {
	c := NewCompany()

	fmt.Println(c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Aigerim", MonthlySalary: 450000}))
	fmt.Println(c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Daulet", HourlyRate: 2500, HoursWorked: 60}))
	fmt.Println(c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Copy", MonthlySalary: 1}))

	fmt.Println("\nEmployees:")
	c.ListEmployees()
}
