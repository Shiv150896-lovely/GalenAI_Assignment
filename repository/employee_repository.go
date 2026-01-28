package repository

import (
	"database/sql"
	"errors"
	"time"

	"galenai-assignment/database"
	"galenai-assignment/models"
)

type EmployeeRepository struct{}

func NewEmployeeRepository() *EmployeeRepository {
	return &EmployeeRepository{}
}

func (r *EmployeeRepository) CreateEmployee(employee *models.Employee) (*models.Employee, error) {
	query := `
		INSERT INTO employees (full_name, job_title, country, salary, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, full_name, job_title, country, salary, created_at, updated_at
	`

	now := time.Now()
	err := database.DB.QueryRow(
		query,
		employee.FullName,
		employee.JobTitle,
		employee.Country,
		employee.Salary,
		now,
		now,
	).Scan(
		&employee.ID,
		&employee.FullName,
		&employee.JobTitle,
		&employee.Country,
		&employee.Salary,
		&employee.CreatedAt,
		&employee.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return employee, nil
}

func (r *EmployeeRepository) GetEmployeeByID(id int) (*models.Employee, error) {
	query := `
		SELECT id, full_name, job_title, country, salary, created_at, updated_at
		FROM employees
		WHERE id = $1
	`

	employee := &models.Employee{}
	err := database.DB.QueryRow(query, id).Scan(
		&employee.ID,
		&employee.FullName,
		&employee.JobTitle,
		&employee.Country,
		&employee.Salary,
		&employee.CreatedAt,
		&employee.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("employee not found")
		}
		return nil, err
	}

	return employee, nil
}

func (r *EmployeeRepository) GetAllEmployees(page, limit int) ([]models.Employee, int, error) {
	offset := (page - 1) * limit

	// Get total count
	countQuery := `SELECT COUNT(*) FROM employees`
	var total int
	err := database.DB.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get employees with pagination
	query := `
		SELECT id, full_name, job_title, country, salary, created_at, updated_at
		FROM employees
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := database.DB.Query(query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var employee models.Employee
		err := rows.Scan(
			&employee.ID,
			&employee.FullName,
			&employee.JobTitle,
			&employee.Country,
			&employee.Salary,
			&employee.CreatedAt,
			&employee.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		employees = append(employees, employee)
	}

	return employees, total, nil
}

func (r *EmployeeRepository) UpdateEmployee(id int, employee *models.Employee) (*models.Employee, error) {
	query := `
		UPDATE employees
		SET full_name = $1, job_title = $2, country = $3, salary = $4, updated_at = $5
		WHERE id = $6
		RETURNING id, full_name, job_title, country, salary, created_at, updated_at
	`

	now := time.Now()
	err := database.DB.QueryRow(
		query,
		employee.FullName,
		employee.JobTitle,
		employee.Country,
		employee.Salary,
		now,
		id,
	).Scan(
		&employee.ID,
		&employee.FullName,
		&employee.JobTitle,
		&employee.Country,
		&employee.Salary,
		&employee.CreatedAt,
		&employee.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("employee not found")
		}
		return nil, err
	}

	return employee, nil
}

func (r *EmployeeRepository) DeleteEmployee(id int) error {
	query := `DELETE FROM employees WHERE id = $1`
	result, err := database.DB.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("employee not found")
	}

	return nil
}

func (r *EmployeeRepository) GetCountrySalaryMetrics(country string) (*models.CountrySalaryMetricsResponse, error) {
	query := `
		SELECT 
			MIN(salary) as minimum_salary,
			MAX(salary) as maximum_salary,
			AVG(salary) as average_salary,
			COUNT(*) as employee_count
		FROM employees
		WHERE country = $1
	`

	var metrics models.CountrySalaryMetricsResponse
	metrics.Country = country

	var minSalary sql.NullFloat64
	var maxSalary sql.NullFloat64
	var avgSalary sql.NullFloat64

	err := database.DB.QueryRow(query, country).Scan(
		&minSalary,
		&maxSalary,
		&avgSalary,
		&metrics.EmployeeCount,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("no employees found for country")
		}
		return nil, err
	}

	if metrics.EmployeeCount == 0 {
		return nil, errors.New("no employees found for country")
	}

	// COUNT > 0 implies aggregates are non-NULL, but be defensive.
	if minSalary.Valid {
		metrics.MinimumSalary = minSalary.Float64
	}
	if maxSalary.Valid {
		metrics.MaximumSalary = maxSalary.Float64
	}
	if avgSalary.Valid {
		metrics.AverageSalary = avgSalary.Float64
	}

	return &metrics, nil
}

func (r *EmployeeRepository) GetJobTitleSalaryMetrics(jobTitle string) (*models.JobTitleSalaryMetricsResponse, error) {
	query := `
		SELECT 
			AVG(salary) as average_salary,
			COUNT(*) as employee_count
		FROM employees
		WHERE job_title = $1
	`

	var metrics models.JobTitleSalaryMetricsResponse
	metrics.JobTitle = jobTitle

	var avgSalary sql.NullFloat64

	err := database.DB.QueryRow(query, jobTitle).Scan(
		&avgSalary,
		&metrics.EmployeeCount,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("no employees found for job title")
		}
		return nil, err
	}

	if metrics.EmployeeCount == 0 {
		return nil, errors.New("no employees found for job title")
	}

	if avgSalary.Valid {
		metrics.AverageSalary = avgSalary.Float64
	}

	return &metrics, nil
}
