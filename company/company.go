package company

import (
	"errors"
	"fmt"
	"sort"
)

// Employee is implemented by every kind of employee.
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
	return fmt.Sprintf("Full-time #%d %s, monthly salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time #%d %s, rate: %.2f, hours: %.1f, pay: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, e.HourlyRate*e.HoursWorked)
}

// Company keeps employees of any kind in one map.
type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

// AddEmployee refuses an ID that already exists.
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	if e == nil {
		return errors.New("employee is nil")
	}
	c.employees[id] = e
	return nil
}

// ListEmployees prints the details of every employee, ordered by ID.
func (c *Company) ListEmployees() {
	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}

// Run shows the company with both kinds of employees.
func Run() {
	c := NewCompany()
	list := []struct {
		id uint64
		e  Employee
	}{
		{1, FullTimeEmployee{ID: 1, Name: "Amina", MonthlySalary: 450000}},
		{2, PartTimeEmployee{ID: 2, Name: "Timur", HourlyRate: 2500, HoursWorked: 60}},
		{1, FullTimeEmployee{ID: 1, Name: "Duplicate", MonthlySalary: 1}},
	}
	for _, item := range list {
		if err := c.AddEmployee(item.id, item.e); err != nil {
			fmt.Println("Error:", err)
		}
	}
	c.ListEmployees()
}
