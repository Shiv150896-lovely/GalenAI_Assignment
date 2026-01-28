package service

import (
	"errors"

	"galenai-assignment/models"
	"galenai-assignment/repository"
)

type SalaryService struct {
	employeeRepo *repository.EmployeeRepository
}

func NewSalaryService(employeeRepo *repository.EmployeeRepository) *SalaryService {
	return &SalaryService{
		employeeRepo: employeeRepo,
	}
}

func (s *SalaryService) CalculateNetSalary(employeeID int) (*models.SalaryCalculationResponse, error) {
	employee, err := s.employeeRepo.GetEmployeeByID(employeeID)
	if err != nil {
		return nil, errors.New("employee not found")
	}

	// Determine tax rate based on country
	var taxRate int
	switch employee.Country {
	case "India":
		taxRate = 10
	case "United States":
		taxRate = 12
	default:
		taxRate = 0
	}

	// Calculate deduction and net salary
	deductionAmount := employee.Salary * float64(taxRate) / 100
	netSalary := employee.Salary - deductionAmount

	return &models.SalaryCalculationResponse{
		EmployeeID:      employee.ID,
		Country:         employee.Country,
		GrossSalary:     employee.Salary,
		TaxRate:         taxRate,
		DeductionAmount: deductionAmount,
		NetSalary:       netSalary,
	}, nil
}

func (s *SalaryService) GetCountrySalaryMetrics(country string) (*models.CountrySalaryMetricsResponse, error) {
	metrics, err := s.employeeRepo.GetCountrySalaryMetrics(country)
	if err != nil {
		return nil, err
	}
	return metrics, nil
}

func (s *SalaryService) GetJobTitleSalaryMetrics(jobTitle string) (*models.JobTitleSalaryMetricsResponse, error) {
	metrics, err := s.employeeRepo.GetJobTitleSalaryMetrics(jobTitle)
	if err != nil {
		return nil, err
	}
	return metrics, nil
}
