package service

import (
	"galenai-assignment/models"
	"galenai-assignment/repository"
)

type EmployeeService struct {
	employeeRepo *repository.EmployeeRepository
}

func NewEmployeeService(employeeRepo *repository.EmployeeRepository) *EmployeeService {
	return &EmployeeService{
		employeeRepo: employeeRepo,
	}
}

func (s *EmployeeService) CreateEmployee(req *models.CreateEmployeeRequest) (*models.Employee, error) {
	employee := &models.Employee{
		FullName: req.FullName,
		JobTitle: req.JobTitle,
		Country:  req.Country,
		Salary:   req.Salary,
	}

	return s.employeeRepo.CreateEmployee(employee)
}

func (s *EmployeeService) GetEmployeeByID(id int) (*models.Employee, error) {
	return s.employeeRepo.GetEmployeeByID(id)
}

func (s *EmployeeService) GetAllEmployees(page, limit int) (*models.EmployeeListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	employees, total, err := s.employeeRepo.GetAllEmployees(page, limit)
	if err != nil {
		return nil, err
	}

	return &models.EmployeeListResponse{
		Data:  employees,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (s *EmployeeService) UpdateEmployee(id int, req *models.UpdateEmployeeRequest) (*models.Employee, error) {
	employee := &models.Employee{
		FullName: req.FullName,
		JobTitle: req.JobTitle,
		Country:  req.Country,
		Salary:   req.Salary,
	}

	return s.employeeRepo.UpdateEmployee(id, employee)
}

func (s *EmployeeService) DeleteEmployee(id int) error {
	return s.employeeRepo.DeleteEmployee(id)
}
