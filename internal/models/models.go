package models

import (
	"gorm.io/gorm"
	"time"
)

// UserRole represents user roles
type UserRole string

const (
	RoleAdmin    UserRole = "admin"
	RoleManager  UserRole = "manager"
	RoleEmployee UserRole = "employee"
)

// User represents system users
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Email     string    `json:"email" gorm:"uniqueIndex;not null"`
	Password  string    `json:"-" gorm:"not null"` // Hidden from JSON
	Name      string    `json:"name" gorm:"not null"`
	Role      UserRole  `json:"role" gorm:"type:varchar(20);not null;default:'employee'"`
	CompanyID *uint     `json:"company_id" gorm:"index"`
	Company   *Company  `json:"company,omitempty" gorm:"foreignKey:CompanyID"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// Company represents a tenant/company
type Company struct {
	ID          uint         `json:"id" gorm:"primaryKey"`
	Name        string       `json:"name" gorm:"not null"`
	Description string       `json:"description"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Departments []Department `json:"departments,omitempty" gorm:"foreignKey:CompanyID"`
	Employees   []Employee   `json:"employees,omitempty" gorm:"foreignKey:CompanyID"`
}

// Department represents a department within a company
type Department struct {
	ID          uint         `json:"id" gorm:"primaryKey"`
	Name        string       `json:"name" gorm:"not null"`
	Description string       `json:"description"`
	CompanyID   uint         `json:"company_id" gorm:"index;not null"`
	Company     Company      `json:"company,omitempty" gorm:"foreignKey:CompanyID"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	Employees   []Employee   `json:"employees,omitempty" gorm:"foreignKey:DepartmentID"`
}

// Employee represents an employee
type Employee struct {
	ID           uint         `json:"id" gorm:"primaryKey"`
	FirstName    string       `json:"first_name" gorm:"not null"`
	LastName     string       `json:"last_name" gorm:"not null"`
	Email        string       `json:"email" gorm:"uniqueIndex;not null"`
	Phone        string       `json:"phone"`
	Position     string       `json:"position" gorm:"not null"`
	Salary       float64      `json:"salary"`
	HireDate     time.Time    `json:"hire_date" gorm:"not null"`
	CompanyID    uint         `json:"company_id" gorm:"index;not null"`
	Company      Company      `json:"company,omitempty" gorm:"foreignKey:CompanyID"`
	DepartmentID uint         `json:"department_id" gorm:"index"`
	Department   *Department  `json:"department,omitempty" gorm:"foreignKey:DepartmentID"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

// AuditLog represents audit trail
type AuditLog struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     *uint     `json:"user_id"`
	User       *User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Action     string    `json:"action" gorm:"not null"` // CREATE, UPDATE, DELETE, READ
	Resource   string    `json:"resource" gorm:"not null"` // employee, department, company, user
	ResourceID uint      `json:"resource_id"`
	Details    string    `json:"details" gorm:"type:text"` // JSON string of changes
	IPAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
	CreatedAt  time.Time `json:"created_at"`
}
