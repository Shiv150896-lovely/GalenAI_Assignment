# Entity Relationship Diagram (ERD)

## Database Schema Overview

The database consists of two main tables: `users` and `employees`. These tables are independent with no foreign key relationships.

## Entity Relationship Diagram

```
┌─────────────────────────────────┐
│            users                │
├─────────────────────────────────┤
│ PK │ id              │ SERIAL   │
│    │ email           │ VARCHAR  │ (UNIQUE, NOT NULL)
│    │ password_hash   │ VARCHAR  │ (NOT NULL)
│    │ created_at      │ TIMESTAMP│
│    │ updated_at      │ TIMESTAMP│
└─────────────────────────────────┘

┌─────────────────────────────────┐
│          employees              │
├─────────────────────────────────┤
│ PK │ id              │ SERIAL   │
│    │ full_name        │ VARCHAR  │ (NOT NULL)
│    │ job_title        │ VARCHAR  │ (NOT NULL)
│    │ country          │ VARCHAR  │ (NOT NULL)
│    │ salary           │ DECIMAL  │ (NOT NULL, CHECK > 0)
│    │ created_at       │ TIMESTAMP│
│    │ updated_at       │ TIMESTAMP│
└─────────────────────────────────┘
```

## Table Details

### users Table
- **Primary Key**: `id` (SERIAL, auto-incrementing)
- **Unique Constraint**: `email` (ensures no duplicate emails)
- **Not Null Constraints**: `email`, `password_hash`
- **Relationships**: None (standalone table for authentication)

### employees Table
- **Primary Key**: `id` (SERIAL, auto-incrementing)
- **Not Null Constraints**: `full_name`, `job_title`, `country`, `salary`
- **Check Constraint**: `salary > 0` (ensures positive salary values)
- **Relationships**: None (standalone table for employee data)

## Key Constraints Summary

1. **Primary Keys**:
   - `users.id` - Primary key for users table
   - `employees.id` - Primary key for employees table

2. **Unique Constraints**:
   - `users.email` - Ensures unique email addresses

3. **Check Constraints**:
   - `employees.salary > 0` - Ensures salary is always positive

4. **Not Null Constraints**:
   - `users.email`, `users.password_hash`
   - `employees.full_name`, `employees.job_title`, `employees.country`, `employees.salary`

## Relationships

- **No Foreign Key Relationships**: The current schema does not establish foreign key relationships between tables. Users and employees are independent entities.
- **Future Consideration**: If needed, a relationship could be added (e.g., `employees.user_id` → `users.id`) to track which user created each employee record, but this is not required by the current assignment.

## Data Types

- **SERIAL**: Auto-incrementing integer (PostgreSQL)
- **VARCHAR(255)**: Variable-length string up to 255 characters
- **DECIMAL(12, 2)**: Fixed-point decimal number with 12 total digits and 2 decimal places
- **TIMESTAMP**: Date and time value
