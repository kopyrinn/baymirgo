package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// notificationDB represents notification data structure for database operations
type notificationDB struct {
	ID         int64  `db:"id"`
	UserID     int64  `db:"user_id"`
	Type       string `db:"type"`
	Status     string `db:"status"`
	Priority   string `db:"priority"`
	Title      string `db:"title"`
	Message    string `db:"message"`
	EntityType string `db:"entity_type"`
	EntityID   *int64 `db:"entity_id"`
	ActionURL  string `db:"action_url"`
	ActionText string `db:"action_text"`
	Metadata   string `db:"metadata"`
	ExpiresAt  *string `db:"expires_at"`
	ReadAt     *string `db:"read_at"`
	CreatedAt  string `db:"created_at"`
	UpdatedAt  string `db:"updated_at"`
}

// NotificationRepository implements entities.NotificationRepository for PostgreSQL
type NotificationRepository struct {
	db     *sqlx.DB
	logger *logger.Logger
}

// NewNotificationRepository creates a new PostgreSQL notification repository
func NewNotificationRepository(db *sqlx.DB, logger *logger.Logger) *NotificationRepository {
	return &NotificationRepository{
		db:     db,
		logger: logger,
	}
}

// convertToEntity converts notificationDB to entities.Notification
func (r *NotificationRepository) convertToEntity(dbNotification *notificationDB) (*entities.Notification, error) {
	// Parse timestamps
	createdAt, _ := time.Parse(time.RFC3339, dbNotification.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, dbNotification.UpdatedAt)
	
	var expiresAt *time.Time
	if dbNotification.ExpiresAt != nil {
		if t, err := time.Parse(time.RFC3339, *dbNotification.ExpiresAt); err == nil {
			expiresAt = &t
		}
	}
	
	var readAt *time.Time
	if dbNotification.ReadAt != nil {
		if t, err := time.Parse(time.RFC3339, *dbNotification.ReadAt); err == nil {
			readAt = &t
		}
	}

	return &entities.Notification{
		ID:         dbNotification.ID,
		UserID:     dbNotification.UserID,
		Type:       entities.NotificationType(dbNotification.Type),
		Status:     entities.NotificationStatus(dbNotification.Status),
		Priority:   entities.NotificationPriority(dbNotification.Priority),
		Title:      dbNotification.Title,
		Message:    dbNotification.Message,
		EntityType: dbNotification.EntityType,
		EntityID:   dbNotification.EntityID,
		ActionURL:  dbNotification.ActionURL,
		ActionText: dbNotification.ActionText,
		Metadata:   dbNotification.Metadata,
		ExpiresAt:  expiresAt,
		ReadAt:     readAt,
		CreatedAt:  createdAt,
		UpdatedAt:  updatedAt,
	}, nil
}

// Create creates a new notification record
func (r *NotificationRepository) Create(ctx context.Context, notification *entities.Notification) (*entities.Notification, error) {
	query := `
		INSERT INTO notifications (
			user_id, type, status, priority, title, message, entity_type, entity_id,
			action_url, action_text, metadata, expires_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id, created_at, updated_at`

	var createdNotification entities.Notification = *notification
	
	var expiresAtStr *string
	if notification.ExpiresAt != nil {
		str := notification.ExpiresAt.Format(time.RFC3339)
		expiresAtStr = &str
	}

	err := r.db.QueryRowContext(ctx, query,
		notification.UserID, string(notification.Type), string(notification.Status),
		string(notification.Priority), notification.Title, notification.Message,
		notification.EntityType, notification.EntityID, notification.ActionURL,
		notification.ActionText, notification.Metadata, expiresAtStr,
		notification.CreatedAt.Format(time.RFC3339), notification.UpdatedAt.Format(time.RFC3339),
	).Scan(&createdNotification.ID, &createdNotification.CreatedAt, &createdNotification.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to create notification: %v", err)
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	r.logger.Infof("Notification created successfully: ID=%d, UserID=%d, Type=%s", 
		createdNotification.ID, createdNotification.UserID, createdNotification.Type)
	return &createdNotification, nil
}

// GetByID retrieves a notification record by ID
func (r *NotificationRepository) GetByID(ctx context.Context, id int64) (*entities.Notification, error) {
	query := `
		SELECT id, user_id, type, status, priority, title, message, entity_type,
		       entity_id, action_url, action_text, metadata, expires_at, read_at,
		       created_at, updated_at
		FROM notifications 
		WHERE id = $1`

	var dbNotification notificationDB
	err := r.db.GetContext(ctx, &dbNotification, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get notification by ID %d: %v", id, err)
		return nil, fmt.Errorf("failed to get notification by ID: %w", err)
	}

	return r.convertToEntity(&dbNotification)
}

// Update updates an existing notification record
func (r *NotificationRepository) Update(ctx context.Context, notification *entities.Notification) (*entities.Notification, error) {
	query := `
		UPDATE notifications 
		SET user_id = $2, type = $3, status = $4, priority = $5, title = $6,
		    message = $7, entity_type = $8, entity_id = $9, action_url = $10,
		    action_text = $11, metadata = $12, expires_at = $13, read_at = $14,
		    updated_at = $15
		WHERE id = $1
		RETURNING created_at, updated_at`

	var expiresAtStr *string
	if notification.ExpiresAt != nil {
		str := notification.ExpiresAt.Format(time.RFC3339)
		expiresAtStr = &str
	}
	
	var readAtStr *string
	if notification.ReadAt != nil {
		str := notification.ReadAt.Format(time.RFC3339)
		readAtStr = &str
	}

	err := r.db.QueryRowContext(ctx, query,
		notification.ID, notification.UserID, string(notification.Type),
		string(notification.Status), string(notification.Priority), notification.Title,
		notification.Message, notification.EntityType, notification.EntityID,
		notification.ActionURL, notification.ActionText, notification.Metadata,
		expiresAtStr, readAtStr, notification.UpdatedAt.Format(time.RFC3339),
	).Scan(&notification.CreatedAt, &notification.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to update notification %d: %v", notification.ID, err)
		return nil, fmt.Errorf("failed to update notification: %w", err)
	}

	r.logger.Infof("Notification updated successfully: ID=%d", notification.ID)
	return notification, nil
}

// Delete deletes a notification record by ID
func (r *NotificationRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM notifications WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to delete notification %d: %v", id, err)
		return fmt.Errorf("failed to delete notification: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("notification with ID %d not found", id)
	}

	r.logger.Infof("Notification deleted successfully: ID=%d", id)
	return nil
}

// GetByUser retrieves notifications for a specific user
func (r *NotificationRepository) GetByUser(ctx context.Context, userID int64, limit, offset int64) ([]*entities.Notification, error) {
	query := `
		SELECT id, user_id, type, status, priority, title, message, entity_type,
		       entity_id, action_url, action_text, metadata, expires_at, read_at,
		       created_at, updated_at
		FROM notifications 
		WHERE user_id = $1 AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var dbNotifications []notificationDB
	err := r.db.SelectContext(ctx, &dbNotifications, query, userID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get notifications by user %d: %v", userID, err)
		return nil, fmt.Errorf("failed to get notifications by user: %w", err)
	}

	notifications := make([]*entities.Notification, len(dbNotifications))
	for i, dbNotification := range dbNotifications {
		notification, err := r.convertToEntity(&dbNotification)
		if err != nil {
			r.logger.Errorf("Failed to convert notification %d: %v", dbNotification.ID, err)
			continue
		}
		notifications[i] = notification
	}

	return notifications, nil
}

// GetUnreadByUser retrieves unread notifications for a specific user
func (r *NotificationRepository) GetUnreadByUser(ctx context.Context, userID int64, limit, offset int64) ([]*entities.Notification, error) {
	query := `
		SELECT id, user_id, type, status, priority, title, message, entity_type,
		       entity_id, action_url, action_text, metadata, expires_at, read_at,
		       created_at, updated_at
		FROM notifications 
		WHERE user_id = $1 AND status = 'unread' AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY priority DESC, created_at DESC
		LIMIT $2 OFFSET $3`

	var dbNotifications []notificationDB
	err := r.db.SelectContext(ctx, &dbNotifications, query, userID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get unread notifications by user %d: %v", userID, err)
		return nil, fmt.Errorf("failed to get unread notifications by user: %w", err)
	}

	notifications := make([]*entities.Notification, len(dbNotifications))
	for i, dbNotification := range dbNotifications {
		notification, err := r.convertToEntity(&dbNotification)
		if err != nil {
			r.logger.Errorf("Failed to convert notification %d: %v", dbNotification.ID, err)
			continue
		}
		notifications[i] = notification
	}

	return notifications, nil
}

// GetUnreadCount gets the count of unread notifications for a user
func (r *NotificationRepository) GetUnreadCount(ctx context.Context, userID int64) (int64, error) {
	query := `
		SELECT COUNT(*) 
		FROM notifications 
		WHERE user_id = $1 AND status = 'unread' AND (expires_at IS NULL OR expires_at > NOW())`

	var count int64
	err := r.db.GetContext(ctx, &count, query, userID)
	if err != nil {
		r.logger.Errorf("Failed to get unread count for user %d: %v", userID, err)
		return 0, fmt.Errorf("failed to get unread count: %w", err)
	}

	return count, nil
}

// MarkAsRead marks a notification as read
func (r *NotificationRepository) MarkAsRead(ctx context.Context, id int64, userID int64) error {
	query := `
		UPDATE notifications
		SET status = 'read', read_at = $3, updated_at = $4
		WHERE id = $1 AND user_id = $2`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, id, userID, now.Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil {
		r.logger.Errorf("Failed to mark notification as read %d: %v", id, err)
		return fmt.Errorf("failed to mark notification as read: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("notification with ID %d not found or access denied", id)
	}

	r.logger.Infof("Notification marked as read: ID=%d, UserID=%d", id, userID)
	return nil
}

// MarkAsUnread marks a notification as unread
func (r *NotificationRepository) MarkAsUnread(ctx context.Context, id int64, userID int64) error {
	query := `
		UPDATE notifications
		SET status = 'unread', read_at = NULL, updated_at = $3
		WHERE id = $1 AND user_id = $2`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, id, userID, now.Format(time.RFC3339))
	if err != nil {
		r.logger.Errorf("Failed to mark notification as unread %d: %v", id, err)
		return fmt.Errorf("failed to mark notification as unread: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("notification with ID %d not found or access denied", id)
	}

	r.logger.Infof("Notification marked as unread: ID=%d, UserID=%d", id, userID)
	return nil
}

// MarkAllAsRead marks all notifications as read for a user
func (r *NotificationRepository) MarkAllAsRead(ctx context.Context, userID int64) error {
	query := `
		UPDATE notifications
		SET status = 'read', read_at = $2, updated_at = $3
		WHERE user_id = $1 AND status = 'unread'`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, userID, now.Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil {
		r.logger.Errorf("Failed to mark all notifications as read for user %d: %v", userID, err)
		return fmt.Errorf("failed to mark all notifications as read: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	r.logger.Infof("Marked %d notifications as read for user %d", rowsAffected, userID)
	return nil
}

// Hide hides a notification
func (r *NotificationRepository) Hide(ctx context.Context, id int64, userID int64) error {
	query := `
		UPDATE notifications
		SET status = 'hidden', updated_at = $3
		WHERE id = $1 AND user_id = $2`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, id, userID, now.Format(time.RFC3339))
	if err != nil {
		r.logger.Errorf("Failed to hide notification %d: %v", id, err)
		return fmt.Errorf("failed to hide notification: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("notification with ID %d not found or access denied", id)
	}

	r.logger.Infof("Notification hidden: ID=%d, UserID=%d", id, userID)
	return nil
}

// List retrieves notification records with filtering and pagination
func (r *NotificationRepository) List(ctx context.Context, filter entities.NotificationFilter) ([]*entities.Notification, error) {
	query := `
		SELECT id, user_id, type, status, priority, title, message, entity_type,
		       entity_id, action_url, action_text, metadata, expires_at, read_at,
		       created_at, updated_at
		FROM notifications
		WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filter.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, *filter.UserID)
		argIndex++
	}

	if filter.Type != nil {
		query += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, string(*filter.Type))
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, string(*filter.Status))
		argIndex++
	}

	if filter.Priority != nil {
		query += fmt.Sprintf(" AND priority = $%d", argIndex)
		args = append(args, string(*filter.Priority))
		argIndex++
	}

	if filter.EntityType != nil {
		query += fmt.Sprintf(" AND entity_type = $%d", argIndex)
		args = append(args, *filter.EntityType)
		argIndex++
	}

	if filter.EntityID != nil {
		query += fmt.Sprintf(" AND entity_id = $%d", argIndex)
		args = append(args, *filter.EntityID)
		argIndex++
	}

	if filter.DateFrom != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, filter.DateFrom.Format(time.RFC3339))
		argIndex++
	}

	if filter.DateTo != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, filter.DateTo.Format(time.RFC3339))
		argIndex++
	}

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (title ILIKE $%d OR message ILIKE $%d)", argIndex, argIndex+1)
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm, searchTerm)
		argIndex += 2
	}

	// Add ordering and pagination
	query += " ORDER BY priority DESC, created_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
		argIndex++
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filter.Offset)
	}

	var dbNotifications []notificationDB
	err := r.db.SelectContext(ctx, &dbNotifications, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to list notifications: %v", err)
		return nil, fmt.Errorf("failed to list notifications: %w", err)
	}

	notifications := make([]*entities.Notification, len(dbNotifications))
	for i, dbNotification := range dbNotifications {
		notification, err := r.convertToEntity(&dbNotification)
		if err != nil {
			r.logger.Errorf("Failed to convert notification %d: %v", dbNotification.ID, err)
			continue
		}
		notifications[i] = notification
	}

	return notifications, nil
}

// Count counts notification records with filtering
func (r *NotificationRepository) Count(ctx context.Context, filter entities.NotificationFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM notifications WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply same filters as List method
	if filter.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, *filter.UserID)
		argIndex++
	}

	if filter.Type != nil {
		query += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, string(*filter.Type))
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, string(*filter.Status))
		argIndex++
	}

	if filter.Priority != nil {
		query += fmt.Sprintf(" AND priority = $%d", argIndex)
		args = append(args, string(*filter.Priority))
		argIndex++
	}

	if filter.EntityType != nil {
		query += fmt.Sprintf(" AND entity_type = $%d", argIndex)
		args = append(args, *filter.EntityType)
		argIndex++
	}

	if filter.EntityID != nil {
		query += fmt.Sprintf(" AND entity_id = $%d", argIndex)
		args = append(args, *filter.EntityID)
		argIndex++
	}

	if filter.DateFrom != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, filter.DateFrom.Format(time.RFC3339))
		argIndex++
	}

	if filter.DateTo != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, filter.DateTo.Format(time.RFC3339))
		argIndex++
	}

	if filter.Search != "" {
		query += fmt.Sprintf(" AND (title ILIKE $%d OR message ILIKE $%d)", argIndex, argIndex+1)
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm, searchTerm)
	}

	var count int64
	err := r.db.GetContext(ctx, &count, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to count notifications: %v", err)
		return 0, fmt.Errorf("failed to count notifications: %w", err)
	}

	return count, nil
}

// CreateBulk creates multiple notifications in a single transaction
func (r *NotificationRepository) CreateBulk(ctx context.Context, notifications []*entities.Notification) error {
	if len(notifications) == 0 {
		return nil
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	query := `
		INSERT INTO notifications (
			user_id, type, status, priority, title, message, entity_type, entity_id,
			action_url, action_text, metadata, expires_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`

	for _, notification := range notifications {
		var expiresAtStr *string
		if notification.ExpiresAt != nil {
			str := notification.ExpiresAt.Format(time.RFC3339)
			expiresAtStr = &str
		}

		_, err := tx.ExecContext(ctx, query,
			notification.UserID, string(notification.Type), string(notification.Status),
			string(notification.Priority), notification.Title, notification.Message,
			notification.EntityType, notification.EntityID, notification.ActionURL,
			notification.ActionText, notification.Metadata, expiresAtStr,
			notification.CreatedAt.Format(time.RFC3339), notification.UpdatedAt.Format(time.RFC3339),
		)
		if err != nil {
			r.logger.Errorf("Failed to create notification in bulk: %v", err)
			return fmt.Errorf("failed to create notification in bulk: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	r.logger.Infof("Created %d notifications in bulk", len(notifications))
	return nil
}

// DeleteExpired deletes expired notifications
func (r *NotificationRepository) DeleteExpired(ctx context.Context) (int64, error) {
	query := `DELETE FROM notifications WHERE expires_at IS NOT NULL AND expires_at < NOW()`

	result, err := r.db.ExecContext(ctx, query)
	if err != nil {
		r.logger.Errorf("Failed to delete expired notifications: %v", err)
		return 0, fmt.Errorf("failed to delete expired notifications: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected > 0 {
		r.logger.Infof("Deleted %d expired notifications", rowsAffected)
	}

	return rowsAffected, nil
}

// GetNotificationStats gets notification statistics
func (r *NotificationRepository) GetNotificationStats(ctx context.Context, userID *int64) (map[string]interface{}, error) {
	query := `
		SELECT
			COUNT(*) as total_notifications,
			COUNT(CASE WHEN status = 'unread' THEN 1 END) as unread_notifications,
			COUNT(CASE WHEN status = 'read' THEN 1 END) as read_notifications,
			COUNT(CASE WHEN status = 'hidden' THEN 1 END) as hidden_notifications,
			COUNT(CASE WHEN priority = 'low' THEN 1 END) as low_priority,
			COUNT(CASE WHEN priority = 'normal' THEN 1 END) as normal_priority,
			COUNT(CASE WHEN priority = 'high' THEN 1 END) as high_priority,
			COUNT(CASE WHEN priority = 'critical' THEN 1 END) as critical_priority,
			COUNT(CASE WHEN type = 'info' THEN 1 END) as info_notifications,
			COUNT(CASE WHEN type = 'warning' THEN 1 END) as warning_notifications,
			COUNT(CASE WHEN type = 'error' THEN 1 END) as error_notifications,
			COUNT(CASE WHEN type = 'success' THEN 1 END) as success_notifications,
			COUNT(CASE WHEN type = 'request' THEN 1 END) as request_notifications,
			COUNT(CASE WHEN type = 'offer' THEN 1 END) as offer_notifications,
			COUNT(CASE WHEN type = 'message' THEN 1 END) as message_notifications,
			COUNT(CASE WHEN type = 'repair' THEN 1 END) as repair_notifications,
			COUNT(CASE WHEN type = 'system' THEN 1 END) as system_notifications
		FROM notifications
		WHERE (expires_at IS NULL OR expires_at > NOW())`

	args := []interface{}{}
	if userID != nil {
		query += " AND user_id = $1"
		args = append(args, *userID)
	}

	var stats struct {
		TotalNotifications   int64 `db:"total_notifications"`
		UnreadNotifications  int64 `db:"unread_notifications"`
		ReadNotifications    int64 `db:"read_notifications"`
		HiddenNotifications  int64 `db:"hidden_notifications"`
		LowPriority         int64 `db:"low_priority"`
		NormalPriority      int64 `db:"normal_priority"`
		HighPriority        int64 `db:"high_priority"`
		CriticalPriority    int64 `db:"critical_priority"`
		InfoNotifications   int64 `db:"info_notifications"`
		WarningNotifications int64 `db:"warning_notifications"`
		ErrorNotifications  int64 `db:"error_notifications"`
		SuccessNotifications int64 `db:"success_notifications"`
		RequestNotifications int64 `db:"request_notifications"`
		OfferNotifications  int64 `db:"offer_notifications"`
		MessageNotifications int64 `db:"message_notifications"`
		RepairNotifications int64 `db:"repair_notifications"`
		SystemNotifications int64 `db:"system_notifications"`
	}

	err := r.db.GetContext(ctx, &stats, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to get notification stats: %v", err)
		return nil, fmt.Errorf("failed to get notification stats: %w", err)
	}

	result := map[string]interface{}{
		"total_notifications":   stats.TotalNotifications,
		"unread_notifications":  stats.UnreadNotifications,
		"read_notifications":    stats.ReadNotifications,
		"hidden_notifications":  stats.HiddenNotifications,
		"low_priority":         stats.LowPriority,
		"normal_priority":      stats.NormalPriority,
		"high_priority":        stats.HighPriority,
		"critical_priority":    stats.CriticalPriority,
		"info_notifications":   stats.InfoNotifications,
		"warning_notifications": stats.WarningNotifications,
		"error_notifications":  stats.ErrorNotifications,
		"success_notifications": stats.SuccessNotifications,
		"request_notifications": stats.RequestNotifications,
		"offer_notifications":  stats.OfferNotifications,
		"message_notifications": stats.MessageNotifications,
		"repair_notifications": stats.RepairNotifications,
		"system_notifications": stats.SystemNotifications,
	}

	return result, nil
}
