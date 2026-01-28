package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"galenai-assignment/service"
)

type SalaryHandler struct {
	salaryService *service.SalaryService
}

func NewSalaryHandler(salaryService *service.SalaryService) *SalaryHandler {
	return &SalaryHandler{
		salaryService: salaryService,
	}
}

func (h *SalaryHandler) CalculateNetSalary(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid employee ID"})
		return
	}

	response, err := h.salaryService.CalculateNetSalary(id)
	if err != nil {
		if err.Error() == "employee not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate salary"})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *SalaryHandler) GetCountrySalaryMetrics(c *gin.Context) {
	country := c.Param("country")
	if country == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Country parameter is required"})
		return
	}

	response, err := h.salaryService.GetCountrySalaryMetrics(country)
	if err != nil {
		if err.Error() == "no employees found for country" {
			c.JSON(http.StatusNotFound, gin.H{"error": "No employees found for country: " + country})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get country metrics"})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *SalaryHandler) GetJobTitleSalaryMetrics(c *gin.Context) {
	jobTitle := c.Param("jobTitle")
	if jobTitle == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Job title parameter is required"})
		return
	}

	response, err := h.salaryService.GetJobTitleSalaryMetrics(jobTitle)
	if err != nil {
		if err.Error() == "no employees found for job title" {
			c.JSON(http.StatusNotFound, gin.H{"error": "No employees found for job title: " + jobTitle})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get job title metrics"})
		return
	}

	c.JSON(http.StatusOK, response)
}
