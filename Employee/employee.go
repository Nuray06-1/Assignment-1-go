package Employee

type Employee interface {
	CalculateSalary() float64
	CalculateBonus() float64
	GetWorkHours() int
	GetType() string
}

type FullTime struct {
	monthlySalary float64
	bonusRate     float64
}

func NewFullTime(monthlySalary, bonusRate float64) FullTime {
	return FullTime{monthlySalary: monthlySalary, bonusRate: bonusRate}
}

func (f FullTime) CalculateBonus() float64 {
	bonus := f.monthlySalary * f.bonusRate
	if bonus > 80000 {
		bonus = 80000
	}
	return bonus
}

func (f FullTime) CalculateSalary() float64 {
	return f.monthlySalary + f.CalculateBonus()
}

func (f FullTime) GetWorkHours() int {
	return 160
}

func (f FullTime) GetType() string {
	return "FullTime"
}

type PartTime struct {
	hourlyRate  float64
	hoursWorked int
}

func NewPartTime(hourlyRate float64, hoursWorked int) PartTime {
	return PartTime{hourlyRate: hourlyRate, hoursWorked: hoursWorked}
}

func (p PartTime) CalculateBonus() float64 {
	if p.hoursWorked >= 80 {
		return float64(p.hoursWorked) * p.hourlyRate * 0.05
	}
	return 0
}

func (p PartTime) CalculateSalary() float64 {
	return float64(p.hoursWorked)*p.hourlyRate + p.CalculateBonus()
}

func (p PartTime) GetWorkHours() int {
	return p.hoursWorked
}

func (p PartTime) GetType() string {
	return "PartTime"
}

type Contractor struct {
	projectRate       float64
	projectsCompleted int
}

func NewContractor(projectRate float64, projectsCompleted int) Contractor {
	return Contractor{projectRate: projectRate, projectsCompleted: projectsCompleted}
}

func (c Contractor) CalculateBonus() float64 {
	if c.projectsCompleted >= 3 {
		return c.projectRate * 0.1
	}
	return 0
}

func (c Contractor) CalculateSalary() float64 {
	return float64(c.projectsCompleted)*c.projectRate + c.CalculateBonus()
}

func (c Contractor) GetWorkHours() int {
	return c.projectsCompleted * 40
}

func (c Contractor) GetType() string {
	return "Contractor"
}

type Intern struct {
	dailyRate  float64
	daysWorked int
}

func NewIntern(dailyRate float64, daysWorked int) Intern {
	return Intern{dailyRate: dailyRate, daysWorked: daysWorked}
}

func (in Intern) CalculateBonus() float64 {
	if in.daysWorked >= 20 {
		return 10000
	}
	return 0
}

func (in Intern) CalculateSalary() float64 {
	return float64(in.daysWorked)*in.dailyRate + in.CalculateBonus()
}

func (in Intern) GetWorkHours() int {
	return in.daysWorked * 6
}

func (in Intern) GetType() string {
	return "Intern"
}
