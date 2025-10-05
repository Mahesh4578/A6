package repository

import (
	"database/sql"

	"github.com/leelamahesh/A6/backend/internal/models"
)

type PostgresUserRepository struct {
	DB *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{DB: db}
}

func (r *PostgresUserRepository) CreateUser(user *models.User) (*models.User, error) {
	// Set default role if not specified
	if user.Role == "" {
		user.Role = "customer"
	}
	query := "INSERT INTO users (email, password, role) VALUES ($1, $2, $3) RETURNING id"
	err := r.DB.QueryRow(query, user.Email, user.Password, user.Role).Scan(&user.ID)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *PostgresUserRepository) GetUserByEmail(email string) (*models.User, error) {
	query := "SELECT id, email, password, role FROM users WHERE email = $1"
	user := &models.User{}
	err := r.DB.QueryRow(query, email).Scan(&user.ID, &user.Email, &user.Password, &user.Role)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *PostgresUserRepository) GetUserByID(id int) (*models.User, error) {
	query := "SELECT id, email, password, role FROM users WHERE id = $1"
	user := &models.User{}
	err := r.DB.QueryRow(query, id).Scan(&user.ID, &user.Email, &user.Password, &user.Role)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *PostgresUserRepository) UpdateUser(id int, updates *models.UpdateUserRequest) (*models.User, error) {
	// Basic implementation - can be expanded later
	query := `UPDATE users SET 
		first_name = COALESCE($1, first_name),
		last_name = COALESCE($2, last_name),
		phone = COALESCE($3, phone),
		updated_at = CURRENT_TIMESTAMP
		WHERE id = $4`
	_, err := r.DB.Exec(query, updates.FirstName, updates.LastName, updates.Phone, id)
	if err != nil {
		return nil, err
	}
	return r.GetUserByID(id)
}

func (r *PostgresUserRepository) DeleteUser(id int) error {
	query := "DELETE FROM users WHERE id = $1"
	_, err := r.DB.Exec(query, id)
	return err
}

func (r *PostgresUserRepository) SetEmailVerified(id int, verified bool) error {
	query := "UPDATE users SET email_verified = $1 WHERE id = $2"
	_, err := r.DB.Exec(query, verified, id)
	return err
}

func (r *PostgresUserRepository) SetResetPasswordToken(email string, token string) error {
	query := "UPDATE users SET reset_password_token = $1 WHERE email = $2"
	_, err := r.DB.Exec(query, token, email)
	return err
}

func (r *PostgresUserRepository) GetUserByResetToken(token string) (*models.User, error) {
	query := "SELECT id, email, password, role FROM users WHERE reset_password_token = $1"
	user := &models.User{}
	err := r.DB.QueryRow(query, token).Scan(&user.ID, &user.Email, &user.Password, &user.Role)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *PostgresUserRepository) ClearResetPasswordToken(id int) error {
	query := "UPDATE users SET reset_password_token = NULL WHERE id = $1"
	_, err := r.DB.Exec(query, id)
	return err
}
