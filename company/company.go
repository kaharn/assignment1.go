package company

import "fmt"

// Employee represents any worker in the company.
type Employee interface {
	GetDetails() string
}

// FullTimeEmployee represents a salaried full-time employee.
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Full-Time] ID: %d | Name: %s | Monthly Salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

// PartTimeEmployee represents an hourly part-time employee.
type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[Part-Time] ID: %d | Name: %s | Hourly Rate: %.2f | Hours: %.1f", p.ID, p.Name, p.HourlyRate, p.HoursWorked)
}

// Company manages employees keyed by their unique uint64 ID.
type Company struct {
	employees map[uint64]Employee
}

// NewCompany creates and initializes a new Company.
func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

// AddEmployee adds an employee to the company. Returns an error if the ID already exists.
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

// ListEmployees prints the details of every employee in the company.
func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees in the company.")
		return
	}
	for _, emp := range c.employees {
		fmt.Println(emp.GetDetails())
	}
}

// RunDemo demonstrates adding and listing different employee types.
func RunDemo() {
	fmt.Println("\n=== Company & Employees ===")
	comp := NewCompany()

	employeesToAdd := []struct {
		id  uint64
		emp Employee
	}{
		{1, FullTimeEmployee{ID: 1, Name: "Alice", MonthlySalary: 4500}},
		{2, PartTimeEmployee{ID: 2, Name: "Bob", HourlyRate: 25, HoursWorked: 80}},
		{1, FullTimeEmployee{ID: 1, Name: "Duplicate", MonthlySalary: 3000}},
	}

	for _, item := range employeesToAdd {
		if err := comp.AddEmployee(item.id, item.emp); err != nil {
			fmt.Printf("Error adding ID %d: %v\n", item.id, err)
		}
	}

	fmt.Println("\nEmployee list:")
	comp.ListEmployees()
}
