package main

import "fmt"

// Application contants
const (
	CompanyName = "Google"
	EmployeeID  = "EMP008"
	BonusRate   = 10.0
	TaxRate     = 12.0
)

// returns employee infomation
func employeeInfo() (string, string, string) {
	var (
		name       = "Alex"
		department = "Backend Engineering"
		position   = "Junior Backend Developer"
	)
	return name, department, position
}

// returns employee experience
func employeeExperience() (int, float64) {
	var (
		experiance = 2
		baseSalary = 1200.0
	)
	return experiance, baseSalary
}

// returns calculated salary
func calculateSalary(baseSalary float64) (float64, float64, float64, float64) {
	bonusAmount := baseSalary * BonusRate / 100
	salaryWithBonus := baseSalary + bonusAmount
	taxAmount := salaryWithBonus * TaxRate / 100
	netSalary := salaryWithBonus - taxAmount

	return bonusAmount, salaryWithBonus, taxAmount, netSalary
}

func main() {

	// get employee infomation
	name, department, position := employeeInfo()

	// get employee experience
	experiance, baseSalary := employeeExperience()

	// get calculated salary
	bonusAmount, salaryWithBonus, taxAmount, netSalary := calculateSalary(baseSalary)

	// Print report
	fmt.Println("====================================")
	fmt.Println("     EMPLOYEE SALARY REPORT")
	fmt.Println("====================================")

	fmt.Println("Company       :", CompanyName)
	fmt.Println("Employee ID   :", EmployeeID)
	fmt.Println("Name          :", name)
	fmt.Println("Department    :", department)
	fmt.Println("Position      :", position)
	fmt.Println("Experience    :", experiance, "Years")

	fmt.Println("------------------------------------")

	fmt.Println("Base Salary   : $", baseSalary)
	fmt.Println("Bonus Rate    :", BonusRate, "%")
	fmt.Println("Tax Rate      :", TaxRate, "%")

	fmt.Println("------------------------------------")

	fmt.Println("Bonus Amount  : $", bonusAmount)
	fmt.Println("Salary + Bonus: $", salaryWithBonus)
	fmt.Println("Tax Amount    : $", taxAmount)
	fmt.Println("Net Salary    : $", netSalary)

	fmt.Println("====================================")

}
