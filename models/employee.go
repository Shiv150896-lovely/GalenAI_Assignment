package models

import "time"

type Employee struct {
	ID        int       `json:"id" db:"id"`
	FullName  string    `json:"full_name" db:"full_name"`
	JobTitle  string    `json:"job_title" db:"job_title"`
	Country   string    `json:"country" db:"country"`
	Salary    float64   `json:"salary" db:"salary"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type CreateEmployeeRequest struct {
	FullName string  `json:"full_name" binding:"required"`
	JobTitle string  `json:"job_title" binding:"required"`
	Country  string  `json:"country" binding:"required"`
	Salary   float64 `json:"salary" binding:"required,gt=0"`
}

type UpdateEmployeeRequest struct {
	FullName string  `json:"full_name" binding:"required"`
	JobTitle string  `json:"job_title" binding:"required"`
	Country  string  `json:"country" binding:"required"`
	Salary   float64 `json:"salary" binding:"required,gt=0"`
}

type EmployeeListResponse struct {
	Data  []Employee `json:"data"`
	Total int        `json:"total"`
	Page  int        `json:"page"`
	Limit int        `json:"limit"`
}

type SalaryCalculationResponse struct {
	EmployeeID      int     `json:"employee_id"`
	Country         string  `json:"country"`
	GrossSalary     float64 `json:"gross_salary"`
	TaxRate         int     `json:"tax_rate"`
	DeductionAmount float64 `json:"deduction_amount"`
	NetSalary       float64 `json:"net_salary"`
}

type CountrySalaryMetricsResponse struct {
	Country       string  `json:"country"`
	MinimumSalary float64 `json:"minimum_salary"`
	MaximumSalary float64 `json:"maximum_salary"`
	AverageSalary float64 `json:"average_salary"`
	EmployeeCount int     `json:"employee_count"`
}

type JobTitleSalaryMetricsResponse struct {
	JobTitle      string  `json:"job_title"`
	AverageSalary float64 `json:"average_salary"`
	EmployeeCount int     `json:"employee_count"`
}
