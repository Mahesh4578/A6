package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/leelamahesh/A6/backend/internal/models"
)

type PostgresPaymentRepository struct {
	DB *sql.DB
}

func NewPostgresPaymentRepository(db *sql.DB) PaymentRepository {
	return &PostgresPaymentRepository{DB: db}
}

func (r *PostgresPaymentRepository) CreatePayment(payment *models.CreatePaymentRequest) (*models.Payment, error) {
	query := `
		INSERT INTO payments (order_id, razorpay_payment_id, stripe_payment_id, amount, status, created_at) 
		VALUES ($1, $2, $3, $4, $5, $6) 
		RETURNING id, created_at`

	now := time.Now()
	var p models.Payment
	
	// Get order details to determine amount
	var orderAmount float64
	err := r.DB.QueryRow("SELECT total FROM orders WHERE id = $1", payment.OrderID).Scan(&orderAmount)
	if err != nil {
		return nil, fmt.Errorf("failed to get order details: %v", err)
	}

	err = r.DB.QueryRow(
		query,
		payment.OrderID,
		payment.RazorpayPaymentID,
		payment.StripePaymentID,
		orderAmount,
		models.PaymentStatusPending,
		now,
	).Scan(&p.ID, &p.CreatedAt)

	if err != nil {
		return nil, err
	}

	// Fill in the rest of the fields
	p.OrderID = payment.OrderID
	p.RazorpayPaymentID = payment.RazorpayPaymentID
	p.StripePaymentID = payment.StripePaymentID
	p.Amount = orderAmount
	p.Status = models.PaymentStatusPending

	return &p, nil
}

func (r *PostgresPaymentRepository) GetPaymentByID(id int) (*models.Payment, error) {
	query := `
		SELECT id, order_id, razorpay_payment_id, stripe_payment_id, amount, status, created_at 
		FROM payments 
		WHERE id = $1`

	var p models.Payment
	err := r.DB.QueryRow(query, id).Scan(
		&p.ID, &p.OrderID, &p.RazorpayPaymentID, &p.StripePaymentID, 
		&p.Amount, &p.Status, &p.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *PostgresPaymentRepository) GetPaymentsByOrderID(orderID int) ([]models.Payment, error) {
	query := `
		SELECT id, order_id, razorpay_payment_id, stripe_payment_id, amount, status, created_at 
		FROM payments 
		WHERE order_id = $1 
		ORDER BY created_at DESC`

	rows, err := r.DB.Query(query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []models.Payment
	for rows.Next() {
		var p models.Payment
		err := rows.Scan(
			&p.ID, &p.OrderID, &p.RazorpayPaymentID, &p.StripePaymentID, 
			&p.Amount, &p.Status, &p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}

	return payments, nil
}

func (r *PostgresPaymentRepository) UpdatePaymentStatus(id int, status string) error {
	query := `UPDATE payments SET status = $1 WHERE id = $2`
	result, err := r.DB.Exec(query, status, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment with id %d not found", id)
	}

	return nil
}

func (r *PostgresPaymentRepository) GetPaymentsByUserID(userID int, page, limit int) ([]models.Payment, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	query := `
		SELECT p.id, p.order_id, p.razorpay_payment_id, p.stripe_payment_id, 
			   p.amount, p.status, p.created_at
		FROM payments p
		JOIN orders o ON p.order_id = o.id
		WHERE o.user_id = $1
		ORDER BY p.created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.DB.Query(query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []models.Payment
	for rows.Next() {
		var p models.Payment
		err := rows.Scan(
			&p.ID, &p.OrderID, &p.RazorpayPaymentID, &p.StripePaymentID, 
			&p.Amount, &p.Status, &p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}

	return payments, nil
}

// Additional utility methods

func (r *PostgresPaymentRepository) GetPaymentByRazorpayID(razorpayPaymentID string) (*models.Payment, error) {
	query := `
		SELECT id, order_id, razorpay_payment_id, stripe_payment_id, amount, status, created_at 
		FROM payments 
		WHERE razorpay_payment_id = $1`

	var p models.Payment
	err := r.DB.QueryRow(query, razorpayPaymentID).Scan(
		&p.ID, &p.OrderID, &p.RazorpayPaymentID, &p.StripePaymentID, 
		&p.Amount, &p.Status, &p.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *PostgresPaymentRepository) GetPaymentByStripeID(stripePaymentID string) (*models.Payment, error) {
	query := `
		SELECT id, order_id, razorpay_payment_id, stripe_payment_id, amount, status, created_at 
		FROM payments 
		WHERE stripe_payment_id = $1`

	var p models.Payment
	err := r.DB.QueryRow(query, stripePaymentID).Scan(
		&p.ID, &p.OrderID, &p.RazorpayPaymentID, &p.StripePaymentID, 
		&p.Amount, &p.Status, &p.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (r *PostgresPaymentRepository) GetPaymentStats(userID *int) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	
	// Base query conditions
	whereClause := ""
	joinClause := ""
	args := []interface{}{}
	
	if userID != nil {
		whereClause = "WHERE o.user_id = $1"
		joinClause = "JOIN orders o ON p.order_id = o.id"
		args = append(args, *userID)
	}

	// Total payments
	var totalPayments int
	totalQuery := fmt.Sprintf("SELECT COUNT(*) FROM payments p %s %s", joinClause, whereClause)
	err := r.DB.QueryRow(totalQuery, args...).Scan(&totalPayments)
	if err != nil {
		return nil, err
	}
	stats["total_payments"] = totalPayments

	// Total amount
	var totalAmount float64
	amountQuery := fmt.Sprintf("SELECT COALESCE(SUM(p.amount), 0) FROM payments p %s %s", joinClause, whereClause)
	err = r.DB.QueryRow(amountQuery, args...).Scan(&totalAmount)
	if err != nil {
		return nil, err
	}
	stats["total_amount"] = totalAmount

	// Payments by status
	statusQuery := fmt.Sprintf(`
		SELECT p.status, COUNT(*), COALESCE(SUM(p.amount), 0)
		FROM payments p %s %s 
		GROUP BY p.status`, joinClause, whereClause)
	
	rows, err := r.DB.Query(statusQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	paymentsByStatus := make(map[string]map[string]interface{})
	for rows.Next() {
		var status string
		var count int
		var amount float64
		err := rows.Scan(&status, &count, &amount)
		if err != nil {
			continue
		}
		paymentsByStatus[status] = map[string]interface{}{
			"count":  count,
			"amount": amount,
		}
	}
	stats["payments_by_status"] = paymentsByStatus

	// Payment methods
	methodQuery := fmt.Sprintf(`
		SELECT 
			CASE 
				WHEN p.razorpay_payment_id IS NOT NULL THEN 'razorpay'
				WHEN p.stripe_payment_id IS NOT NULL THEN 'stripe'
				ELSE 'unknown'
			END as method,
			COUNT(*), 
			COALESCE(SUM(p.amount), 0)
		FROM payments p %s %s 
		GROUP BY method`, joinClause, whereClause)
	
	methodRows, err := r.DB.Query(methodQuery, args...)
	if err != nil {
		return nil, err
	}
	defer methodRows.Close()

	paymentMethods := make(map[string]map[string]interface{})
	for methodRows.Next() {
		var method string
		var count int
		var amount float64
		err := methodRows.Scan(&method, &count, &amount)
		if err != nil {
			continue
		}
		paymentMethods[method] = map[string]interface{}{
			"count":  count,
			"amount": amount,
		}
	}
	stats["payment_methods"] = paymentMethods

	return stats, nil
}

func (r *PostgresPaymentRepository) GetRecentPayments(limit int, userID *int) ([]models.Payment, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	whereClause := ""
	joinClause := ""
	args := []interface{}{limit}
	
	if userID != nil {
		whereClause = "WHERE o.user_id = $2"
		joinClause = "JOIN orders o ON p.order_id = o.id"
		args = append(args, *userID)
	}

	query := fmt.Sprintf(`
		SELECT p.id, p.order_id, p.razorpay_payment_id, p.stripe_payment_id, 
			   p.amount, p.status, p.created_at
		FROM payments p %s %s
		ORDER BY p.created_at DESC
		LIMIT $1`, joinClause, whereClause)

	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []models.Payment
	for rows.Next() {
		var p models.Payment
		err := rows.Scan(
			&p.ID, &p.OrderID, &p.RazorpayPaymentID, &p.StripePaymentID, 
			&p.Amount, &p.Status, &p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}

	return payments, nil
}

func (r *PostgresPaymentRepository) UpdatePaymentByRazorpayID(razorpayPaymentID string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return fmt.Errorf("no updates provided")
	}

	// Build dynamic query
	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	for field, value := range updates {
		switch field {
		case "status", "amount", "updated_at":
			setParts = append(setParts, fmt.Sprintf("%s = $%d", field, argIndex))
			args = append(args, value)
			argIndex++
		}
	}

	if len(setParts) == 0 {
		return fmt.Errorf("no valid fields to update")
	}

	query := fmt.Sprintf("UPDATE payments SET %s WHERE razorpay_payment_id = $%d", 
		strings.Join(setParts, ", "), argIndex)
	args = append(args, razorpayPaymentID)

	result, err := r.DB.Exec(query, args...)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment with razorpay ID %s not found", razorpayPaymentID)
	}

	return nil
}

func (r *PostgresPaymentRepository) UpdatePaymentByStripeID(stripePaymentID string, status string) error {
	query := `UPDATE payments SET status = $1 WHERE stripe_payment_id = $2`
	result, err := r.DB.Exec(query, status, stripePaymentID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payment with stripe ID %s not found", stripePaymentID)
	}

	return nil
}