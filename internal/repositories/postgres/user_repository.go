package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// UserRepository implements entities.UserRepository for PostgreSQL
type UserRepository struct {
	db     *sqlx.DB
	logger *logger.Logger
}

// NewUserRepository creates a new PostgreSQL user repository
func NewUserRepository(db *sqlx.DB, logger *logger.Logger) *UserRepository {
	return &UserRepository{
		db:     db,
		logger: logger,
	}
}

// Create creates a new user
func (r *UserRepository) Create(ctx context.Context, user *entities.User) (*entities.User, error) {
	query := `
		INSERT INTO users (
			name, surname, email, phone, role, company_name, experience_years,
			specialization, primary_equipment, work_types, known_machines,
			password_hash, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id, created_at, updated_at`

	var createdUser entities.User = *user
	
	err := r.db.QueryRowContext(ctx, query,
		user.Name, user.Surname, user.Email, user.Phone, user.Role,
		user.CompanyName, user.ExperienceYears, user.Specialization,
		user.PrimaryEquipment, user.WorkTypes, user.KnownMachines,
		user.PasswordHash, user.CreatedAt, user.UpdatedAt,
	).Scan(&createdUser.ID, &createdUser.CreatedAt, &createdUser.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to create user: %v", err)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	r.logger.Infof("User created successfully: ID=%d, Email=%s", createdUser.ID, createdUser.Email)
	return &createdUser, nil
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(ctx context.Context, id int64) (*entities.User, error) {
	query := `
		SELECT id, name, surname, email, phone, role, company_name, experience_years,
		       specialization, primary_equipment, work_types, known_machines,
		       password_hash, created_at, updated_at
		FROM users 
		WHERE id = $1`

	var user entities.User
	err := r.db.GetContext(ctx, &user, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get user by ID %d: %v", id, err)
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	return &user, nil
}

// GetByEmail retrieves a user by email
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	query := `
		SELECT id, name, surname, email, phone, role, company_name, experience_years,
		       specialization, primary_equipment, work_types, known_machines,
		       password_hash, created_at, updated_at
		FROM users 
		WHERE email = $1`

	var user entities.User
	err := r.db.GetContext(ctx, &user, query, email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get user by email %s: %v", email, err)
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return &user, nil
}

// Update updates an existing user
func (r *UserRepository) Update(ctx context.Context, user *entities.User) (*entities.User, error) {
	query := `
		UPDATE users 
		SET name = $2, surname = $3, email = $4, phone = $5, role = $6,
		    company_name = $7, experience_years = $8, specialization = $9,
		    primary_equipment = $10, work_types = $11, known_machines = $12,
		    password_hash = $13, updated_at = $14
		WHERE id = $1
		RETURNING created_at, updated_at`

	err := r.db.QueryRowContext(ctx, query,
		user.ID, user.Name, user.Surname, user.Email, user.Phone, user.Role,
		user.CompanyName, user.ExperienceYears, user.Specialization,
		user.PrimaryEquipment, user.WorkTypes, user.KnownMachines,
		user.PasswordHash, user.UpdatedAt,
	).Scan(&user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user with ID %d not found", user.ID)
		}
		r.logger.Errorf("Failed to update user %d: %v", user.ID, err)
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	r.logger.Infof("User updated successfully: ID=%d", user.ID)
	return user, nil
}

// Delete deletes a user by ID
func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to delete user %d: %v", id, err)
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user with ID %d not found", id)
	}

	r.logger.Infof("User deleted successfully: ID=%d", id)
	return nil
}

// List retrieves users with pagination and filtering
func (r *UserRepository) List(ctx context.Context, filter entities.UserFilter) ([]*entities.User, error) {
	query := `
		SELECT id, name, surname, email, phone, role, company_name, experience_years,
		       specialization, primary_equipment, work_types, known_machines,
		       password_hash, created_at, updated_at
		FROM users 
		WHERE 1=1`
	
	args := []interface{}{}
	argIndex := 1

	// Add filters
	if filter.Role != "" {
		query += fmt.Sprintf(" AND role = $%d", argIndex)
		args = append(args, filter.Role)
		argIndex++
	}

	if filter.Email != "" {
		query += fmt.Sprintf(" AND email ILIKE $%d", argIndex)
		args = append(args, "%"+filter.Email+"%")
		argIndex++
	}

	if filter.Name != "" {
		query += fmt.Sprintf(" AND (name ILIKE $%d OR surname ILIKE $%d)", argIndex, argIndex)
		args = append(args, "%"+filter.Name+"%")
		argIndex++
	}

	// Add ordering
	query += " ORDER BY created_at DESC"

	// Add pagination
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
		argIndex++
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filter.Offset)
		argIndex++
	}

	var users []*entities.User
	err := r.db.SelectContext(ctx, &users, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to list users: %v", err)
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return users, nil
}

// Count returns total number of users matching the filter
func (r *UserRepository) Count(ctx context.Context, filter entities.UserFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM users WHERE 1=1`
	
	args := []interface{}{}
	argIndex := 1

	// Add filters (same as in List method)
	if filter.Role != "" {
		query += fmt.Sprintf(" AND role = $%d", argIndex)
		args = append(args, filter.Role)
		argIndex++
	}

	if filter.Email != "" {
		query += fmt.Sprintf(" AND email ILIKE $%d", argIndex)
		args = append(args, "%"+filter.Email+"%")
		argIndex++
	}

	if filter.Name != "" {
		query += fmt.Sprintf(" AND (name ILIKE $%d OR surname ILIKE $%d)", argIndex, argIndex)
		args = append(args, "%"+filter.Name+"%")
		argIndex++
	}

	var count int64
	err := r.db.GetContext(ctx, &count, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to count users: %v", err)
		return 0, fmt.Errorf("failed to count users: %w", err)
	}

	return count, nil
}

// GetByRole retrieves users by role
func (r *UserRepository) GetByRole(ctx context.Context, role string) ([]*entities.User, error) {
	query := `
		SELECT id, name, surname, email, phone, role, company_name, experience_years,
		       specialization, primary_equipment, work_types, known_machines,
		       password_hash, created_at, updated_at
		FROM users 
		WHERE role = $1
		ORDER BY created_at DESC`

	var users []*entities.User
	err := r.db.SelectContext(ctx, &users, query, role)
	if err != nil {
		r.logger.Errorf("Failed to get users by role %s: %v", role, err)
		return nil, fmt.Errorf("failed to get users by role: %w", err)
	}

	return users, nil
}
