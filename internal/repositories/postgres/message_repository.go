package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Olzzhas/baimir-go/internal/entities"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/jmoiron/sqlx"
)

// messageDB represents message data structure for database operations
type messageDB struct {
	ID          int64   `db:"id"`
	RequestID   int64   `db:"request_id"`
	SenderID    int64   `db:"sender_id"`
	ReceiverID  *int64  `db:"receiver_id"`
	Type        string  `db:"type"`
	Content     string  `db:"content"`
	Attachments string  `db:"attachments"` // JSON string
	IsRead      bool    `db:"is_read"`
	ReadAt      *string `db:"read_at"`
	CreatedAt   string  `db:"created_at"`
	UpdatedAt   string  `db:"updated_at"`
}

// MessageRepository implements entities.MessageRepository for PostgreSQL
type MessageRepository struct {
	db     *sqlx.DB
	logger *logger.Logger
}

// NewMessageRepository creates a new PostgreSQL message repository
func NewMessageRepository(db *sqlx.DB, logger *logger.Logger) *MessageRepository {
	return &MessageRepository{
		db:     db,
		logger: logger,
	}
}

// convertToEntity converts messageDB to entities.Message
func (r *MessageRepository) convertToEntity(dbMessage *messageDB) (*entities.Message, error) {
	var attachments []string
	if dbMessage.Attachments != "" {
		if err := json.Unmarshal([]byte(dbMessage.Attachments), &attachments); err != nil {
			r.logger.Warnf("Failed to unmarshal attachments for message %d: %v", dbMessage.ID, err)
			attachments = []string{} // Default to empty array
		}
	}

	// Parse timestamps
	createdAt, _ := time.Parse(time.RFC3339, dbMessage.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, dbMessage.UpdatedAt)

	// Parse read_at if present
	var readAt *time.Time
	if dbMessage.ReadAt != nil && *dbMessage.ReadAt != "" {
		if parsed, err := time.Parse(time.RFC3339, *dbMessage.ReadAt); err == nil {
			readAt = &parsed
		}
	}

	return &entities.Message{
		ID:          dbMessage.ID,
		RequestID:   dbMessage.RequestID,
		SenderID:    dbMessage.SenderID,
		ReceiverID:  dbMessage.ReceiverID,
		Type:        entities.MessageType(dbMessage.Type),
		Content:     dbMessage.Content,
		Attachments: attachments,
		IsRead:      dbMessage.IsRead,
		ReadAt:      readAt,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}

// Create creates a new message
func (r *MessageRepository) Create(ctx context.Context, message *entities.Message) (*entities.Message, error) {
	query := `
		INSERT INTO messages (request_id, sender_id, receiver_id, type, content, attachments, is_read, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at`

	var createdMessage entities.Message = *message

	// Convert attachments to JSON
	attachmentsJSON, err := json.Marshal(message.Attachments)
	if err != nil {
		r.logger.Errorf("Failed to marshal attachments: %v", err)
		return nil, fmt.Errorf("failed to marshal attachments: %w", err)
	}

	err = r.db.QueryRowContext(ctx, query,
		message.RequestID, message.SenderID, message.ReceiverID, message.Type,
		message.Content, string(attachmentsJSON), message.IsRead,
		message.CreatedAt, message.UpdatedAt,
	).Scan(&createdMessage.ID, &createdMessage.CreatedAt, &createdMessage.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to create message: %v", err)
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	r.logger.Infof("Message created successfully: ID=%d, RequestID=%d, SenderID=%d",
		createdMessage.ID, createdMessage.RequestID, createdMessage.SenderID)
	return &createdMessage, nil
}

// GetByID retrieves a message by ID
func (r *MessageRepository) GetByID(ctx context.Context, id int64) (*entities.Message, error) {
	query := `
		SELECT id, request_id, sender_id, receiver_id, type, content, attachments, is_read, read_at, created_at, updated_at
		FROM messages 
		WHERE id = $1`

	var dbMessage messageDB
	err := r.db.GetContext(ctx, &dbMessage, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get message by ID %d: %v", id, err)
		return nil, fmt.Errorf("failed to get message by ID: %w", err)
	}

	return r.convertToEntity(&dbMessage)
}

// Update updates an existing message
func (r *MessageRepository) Update(ctx context.Context, message *entities.Message) (*entities.Message, error) {
	query := `
		UPDATE messages 
		SET request_id = $2, sender_id = $3, receiver_id = $4, type = $5, content = $6, 
		    attachments = $7, is_read = $8, read_at = $9, updated_at = $10
		WHERE id = $1
		RETURNING created_at, updated_at`

	// Convert attachments to JSON
	attachmentsJSON, err := json.Marshal(message.Attachments)
	if err != nil {
		r.logger.Errorf("Failed to marshal attachments: %v", err)
		return nil, fmt.Errorf("failed to marshal attachments: %w", err)
	}

	// Convert read_at to string if present
	var readAtStr *string
	if message.ReadAt != nil {
		str := message.ReadAt.Format(time.RFC3339)
		readAtStr = &str
	}

	err = r.db.QueryRowContext(ctx, query,
		message.ID, message.RequestID, message.SenderID, message.ReceiverID,
		message.Type, message.Content, string(attachmentsJSON),
		message.IsRead, readAtStr, message.UpdatedAt,
	).Scan(&message.CreatedAt, &message.UpdatedAt)

	if err != nil {
		r.logger.Errorf("Failed to update message %d: %v", message.ID, err)
		return nil, fmt.Errorf("failed to update message: %w", err)
	}

	r.logger.Infof("Message updated successfully: ID=%d", message.ID)
	return message, nil
}

// Delete deletes a message by ID
func (r *MessageRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM messages WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.Errorf("Failed to delete message %d: %v", id, err)
		return fmt.Errorf("failed to delete message: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("message with ID %d not found", id)
	}

	r.logger.Infof("Message deleted successfully: ID=%d", id)
	return nil
}

// List retrieves messages with filtering and pagination
func (r *MessageRepository) List(ctx context.Context, filter entities.MessageFilter) ([]*entities.Message, error) {
	query := `
		SELECT id, request_id, sender_id, receiver_id, type, content, attachments, is_read, read_at, created_at, updated_at
		FROM messages 
		WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply filters
	if filter.RequestID != nil {
		query += fmt.Sprintf(" AND request_id = $%d", argIndex)
		args = append(args, *filter.RequestID)
		argIndex++
	}

	if filter.SenderID != nil {
		query += fmt.Sprintf(" AND sender_id = $%d", argIndex)
		args = append(args, *filter.SenderID)
		argIndex++
	}

	if filter.ReceiverID != nil {
		query += fmt.Sprintf(" AND receiver_id = $%d", argIndex)
		args = append(args, *filter.ReceiverID)
		argIndex++
	}

	if filter.Type != nil {
		query += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, string(*filter.Type))
		argIndex++
	}

	if filter.IsRead != nil {
		query += fmt.Sprintf(" AND is_read = $%d", argIndex)
		args = append(args, *filter.IsRead)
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
		query += fmt.Sprintf(" AND content ILIKE $%d", argIndex)
		args = append(args, "%"+filter.Search+"%")
		argIndex++
	}

	// Add ordering and pagination
	query += " ORDER BY created_at ASC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filter.Limit)
		argIndex++
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, filter.Offset)
	}

	var dbMessages []messageDB
	err := r.db.SelectContext(ctx, &dbMessages, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to list messages: %v", err)
		return nil, fmt.Errorf("failed to list messages: %w", err)
	}

	messages := make([]*entities.Message, len(dbMessages))
	for i, dbMessage := range dbMessages {
		message, err := r.convertToEntity(&dbMessage)
		if err != nil {
			r.logger.Errorf("Failed to convert message %d: %v", dbMessage.ID, err)
			continue
		}
		messages[i] = message
	}

	return messages, nil
}

// Count counts messages with filtering
func (r *MessageRepository) Count(ctx context.Context, filter entities.MessageFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM messages WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	// Apply same filters as List method
	if filter.RequestID != nil {
		query += fmt.Sprintf(" AND request_id = $%d", argIndex)
		args = append(args, *filter.RequestID)
		argIndex++
	}

	if filter.SenderID != nil {
		query += fmt.Sprintf(" AND sender_id = $%d", argIndex)
		args = append(args, *filter.SenderID)
		argIndex++
	}

	if filter.ReceiverID != nil {
		query += fmt.Sprintf(" AND receiver_id = $%d", argIndex)
		args = append(args, *filter.ReceiverID)
		argIndex++
	}

	if filter.Type != nil {
		query += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, string(*filter.Type))
		argIndex++
	}

	if filter.IsRead != nil {
		query += fmt.Sprintf(" AND is_read = $%d", argIndex)
		args = append(args, *filter.IsRead)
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
		query += fmt.Sprintf(" AND content ILIKE $%d", argIndex)
		args = append(args, "%"+filter.Search+"%")
	}

	var count int64
	err := r.db.GetContext(ctx, &count, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to count messages: %v", err)
		return 0, fmt.Errorf("failed to count messages: %w", err)
	}

	return count, nil
}

// GetByRequestID retrieves messages for a specific request
func (r *MessageRepository) GetByRequestID(ctx context.Context, requestID int64, limit, offset int64) ([]*entities.Message, error) {
	query := `
		SELECT id, request_id, sender_id, receiver_id, type, content, attachments, is_read, read_at, created_at, updated_at
		FROM messages
		WHERE request_id = $1
		ORDER BY created_at ASC
		LIMIT $2 OFFSET $3`

	var dbMessages []messageDB
	err := r.db.SelectContext(ctx, &dbMessages, query, requestID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get messages by request ID %d: %v", requestID, err)
		return nil, fmt.Errorf("failed to get messages by request ID: %w", err)
	}

	messages := make([]*entities.Message, len(dbMessages))
	for i, dbMessage := range dbMessages {
		message, err := r.convertToEntity(&dbMessage)
		if err != nil {
			r.logger.Errorf("Failed to convert message %d: %v", dbMessage.ID, err)
			continue
		}
		messages[i] = message
	}

	return messages, nil
}

// GetConversation retrieves conversation between two users for a request
func (r *MessageRepository) GetConversation(ctx context.Context, requestID int64, userID1, userID2 int64, limit, offset int64) ([]*entities.Message, error) {
	query := `
		SELECT id, request_id, sender_id, receiver_id, type, content, attachments, is_read, read_at, created_at, updated_at
		FROM messages
		WHERE request_id = $1
		AND ((sender_id = $2 AND receiver_id = $3) OR (sender_id = $3 AND receiver_id = $2) OR type = 'system')
		ORDER BY created_at ASC
		LIMIT $4 OFFSET $5`

	var dbMessages []messageDB
	err := r.db.SelectContext(ctx, &dbMessages, query, requestID, userID1, userID2, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get conversation for request %d between users %d and %d: %v", requestID, userID1, userID2, err)
		return nil, fmt.Errorf("failed to get conversation: %w", err)
	}

	messages := make([]*entities.Message, len(dbMessages))
	for i, dbMessage := range dbMessages {
		message, err := r.convertToEntity(&dbMessage)
		if err != nil {
			r.logger.Errorf("Failed to convert message %d: %v", dbMessage.ID, err)
			continue
		}
		messages[i] = message
	}

	return messages, nil
}

// MarkAsRead marks a specific message as read by a user
func (r *MessageRepository) MarkAsRead(ctx context.Context, messageID int64, userID int64) error {
	query := `
		UPDATE messages
		SET is_read = true, read_at = $3, updated_at = $4
		WHERE id = $1 AND (receiver_id = $2 OR receiver_id IS NULL)
		AND is_read = false`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, messageID, userID, now, now)
	if err != nil {
		r.logger.Errorf("Failed to mark message %d as read by user %d: %v", messageID, userID, err)
		return fmt.Errorf("failed to mark message as read: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected > 0 {
		r.logger.Infof("Message %d marked as read by user %d", messageID, userID)
	}

	return nil
}

// MarkAllAsRead marks all messages in a request as read by a user
func (r *MessageRepository) MarkAllAsRead(ctx context.Context, requestID int64, userID int64) error {
	query := `
		UPDATE messages
		SET is_read = true, read_at = $4, updated_at = $5
		WHERE request_id = $1 AND (receiver_id = $2 OR receiver_id IS NULL)
		AND sender_id != $3 AND is_read = false`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, requestID, userID, userID, now, now)
	if err != nil {
		r.logger.Errorf("Failed to mark all messages as read for request %d by user %d: %v", requestID, userID, err)
		return fmt.Errorf("failed to mark all messages as read: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	r.logger.Infof("Marked %d messages as read for request %d by user %d", rowsAffected, requestID, userID)
	return nil
}

// GetUnreadCount gets count of unread messages for a user in a request
func (r *MessageRepository) GetUnreadCount(ctx context.Context, requestID int64, userID int64) (int64, error) {
	query := `
		SELECT COUNT(*)
		FROM messages
		WHERE request_id = $1 AND (receiver_id = $2 OR receiver_id IS NULL)
		AND sender_id != $3 AND is_read = false`

	var count int64
	err := r.db.GetContext(ctx, &count, query, requestID, userID, userID)
	if err != nil {
		r.logger.Errorf("Failed to get unread count for request %d by user %d: %v", requestID, userID, err)
		return 0, fmt.Errorf("failed to get unread count: %w", err)
	}

	return count, nil
}

// GetUnreadMessages gets unread messages for a user
func (r *MessageRepository) GetUnreadMessages(ctx context.Context, userID int64, limit, offset int64) ([]*entities.Message, error) {
	query := `
		SELECT id, request_id, sender_id, receiver_id, type, content, attachments, is_read, read_at, created_at, updated_at
		FROM messages
		WHERE (receiver_id = $1 OR receiver_id IS NULL) AND sender_id != $2 AND is_read = false
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4`

	var dbMessages []messageDB
	err := r.db.SelectContext(ctx, &dbMessages, query, userID, userID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get unread messages for user %d: %v", userID, err)
		return nil, fmt.Errorf("failed to get unread messages: %w", err)
	}

	messages := make([]*entities.Message, len(dbMessages))
	for i, dbMessage := range dbMessages {
		message, err := r.convertToEntity(&dbMessage)
		if err != nil {
			r.logger.Errorf("Failed to convert message %d: %v", dbMessage.ID, err)
			continue
		}
		messages[i] = message
	}

	return messages, nil
}

// GetMessageStats gets message statistics
func (r *MessageRepository) GetMessageStats(ctx context.Context, requestID *int64, userID *int64) (map[string]int64, error) {
	query := `
		SELECT
			COUNT(*) as total,
			COUNT(CASE WHEN is_read = true THEN 1 END) as read,
			COUNT(CASE WHEN is_read = false THEN 1 END) as unread,
			COUNT(CASE WHEN type = 'system' THEN 1 END) as system_messages
		FROM messages
		WHERE 1=1`

	args := []interface{}{}
	argIndex := 1

	if requestID != nil {
		query += fmt.Sprintf(" AND request_id = $%d", argIndex)
		args = append(args, *requestID)
		argIndex++
	}

	if userID != nil {
		query += fmt.Sprintf(" AND (sender_id = $%d OR receiver_id = $%d)", argIndex, argIndex+1)
		args = append(args, *userID, *userID)
	}

	var stats struct {
		Total          int64 `db:"total"`
		Read           int64 `db:"read"`
		Unread         int64 `db:"unread"`
		SystemMessages int64 `db:"system_messages"`
	}

	err := r.db.GetContext(ctx, &stats, query, args...)
	if err != nil {
		r.logger.Errorf("Failed to get message stats: %v", err)
		return nil, fmt.Errorf("failed to get message stats: %w", err)
	}

	result := map[string]int64{
		"total":           stats.Total,
		"read":            stats.Read,
		"unread":          stats.Unread,
		"system_messages": stats.SystemMessages,
	}

	return result, nil
}

// GetLastMessage gets the last message for a request
func (r *MessageRepository) GetLastMessage(ctx context.Context, requestID int64) (*entities.Message, error) {
	query := `
		SELECT id, request_id, sender_id, receiver_id, type, content, attachments, is_read, read_at, created_at, updated_at
		FROM messages
		WHERE request_id = $1
		ORDER BY created_at DESC
		LIMIT 1`

	var dbMessage messageDB
	err := r.db.GetContext(ctx, &dbMessage, query, requestID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.Errorf("Failed to get last message for request %d: %v", requestID, err)
		return nil, fmt.Errorf("failed to get last message: %w", err)
	}

	return r.convertToEntity(&dbMessage)
}

// GetUserConversations gets all conversations for a user
func (r *MessageRepository) GetUserConversations(ctx context.Context, userID int64, limit, offset int64) ([]*entities.Conversation, error) {
	query := `
		WITH conversation_data AS (
			SELECT
				m.request_id,
				r.title as request_title,
				CASE
					WHEN m.sender_id = $1 AND m.receiver_id IS NOT NULL THEN m.receiver_id
					WHEN m.receiver_id = $1 AND m.sender_id != 0 THEN m.sender_id
					ELSE NULL
				END as interlocutor_id,
				MAX(m.created_at) as last_message_time
			FROM messages m
			JOIN requests r ON m.request_id = r.id
			WHERE (m.sender_id = $1 OR m.receiver_id = $1)
			AND (
				(m.sender_id = $1 AND m.receiver_id IS NOT NULL) OR
				(m.receiver_id = $1 AND m.sender_id != 0)
			)
			GROUP BY m.request_id, r.title,
				CASE
					WHEN m.sender_id = $1 AND m.receiver_id IS NOT NULL THEN m.receiver_id
					WHEN m.receiver_id = $1 AND m.sender_id != 0 THEN m.sender_id
					ELSE NULL
				END
			HAVING CASE
					WHEN m.sender_id = $1 AND m.receiver_id IS NOT NULL THEN m.receiver_id
					WHEN m.receiver_id = $1 AND m.sender_id != 0 THEN m.sender_id
					ELSE NULL
				END IS NOT NULL
		),
		conversation_with_users AS (
			SELECT
				cd.request_id,
				cd.request_title,
				cd.interlocutor_id,
				cd.last_message_time,
				u.name || ' ' || u.surname as interlocutor_name,
				u.role as interlocutor_role
			FROM conversation_data cd
			JOIN users u ON cd.interlocutor_id = u.id
		)
		SELECT
			cwu.request_id,
			cwu.request_title,
			cwu.interlocutor_id,
			cwu.interlocutor_name,
			cwu.interlocutor_role,
			cwu.last_message_time,
			(SELECT COUNT(*) FROM messages m2
			 WHERE m2.request_id = cwu.request_id
			 AND m2.receiver_id = $2
			 AND m2.sender_id = cwu.interlocutor_id
			 AND m2.is_read = false) as unread_count
		FROM conversation_with_users cwu
		ORDER BY cwu.last_message_time DESC
		LIMIT $3 OFFSET $4`

	rows, err := r.db.QueryContext(ctx, query, userID, userID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get conversations for user %d: %v", userID, err)
		return nil, fmt.Errorf("failed to get conversations: %w", err)
	}
	defer rows.Close()

	var conversations []*entities.Conversation
	for rows.Next() {
		var conv entities.Conversation
		var lastMessageTime string

		err := rows.Scan(
			&conv.RequestID,
			&conv.RequestTitle,
			&conv.InterlocutorID,
			&conv.InterlocutorName,
			&conv.InterlocutorRole,
			&lastMessageTime,
			&conv.UnreadCount,
		)
		if err != nil {
			r.logger.Errorf("Failed to scan conversation: %v", err)
			continue
		}

		// Parse last message time
		if parsedTime, err := time.Parse(time.RFC3339, lastMessageTime); err == nil {
			conv.UpdatedAt = parsedTime
		}

		// Get last message for this conversation
		lastMessage, err := r.GetLastMessage(ctx, conv.RequestID)
		if err == nil && lastMessage != nil {
			conv.LastMessage = lastMessage
		}

		conversations = append(conversations, &conv)
	}

	if err = rows.Err(); err != nil {
		r.logger.Errorf("Error iterating conversations: %v", err)
		return nil, fmt.Errorf("error iterating conversations: %w", err)
	}

	return conversations, nil
}

// GetConversationMessages gets messages between user and interlocutor for a specific request
func (r *MessageRepository) GetConversationMessages(ctx context.Context, requestID int64, userID int64, interlocutorID int64, limit, offset int64) ([]*entities.Message, error) {
	query := `
		SELECT id, request_id, sender_id, receiver_id, type, content, attachments, is_read, read_at, created_at, updated_at
		FROM messages
		WHERE request_id = $1
		AND (
			(sender_id = $2 AND receiver_id = $3) OR
			(sender_id = $3 AND receiver_id = $2) OR
			type = 'system'
		)
		ORDER BY created_at ASC
		LIMIT $4 OFFSET $5`

	var dbMessages []messageDB
	err := r.db.SelectContext(ctx, &dbMessages, query, requestID, userID, interlocutorID, limit, offset)
	if err != nil {
		r.logger.Errorf("Failed to get conversation messages for request %d between users %d and %d: %v", requestID, userID, interlocutorID, err)
		return nil, fmt.Errorf("failed to get conversation messages: %w", err)
	}

	messages := make([]*entities.Message, 0, len(dbMessages))
	for _, dbMessage := range dbMessages {
		message, err := r.convertToEntity(&dbMessage)
		if err != nil {
			r.logger.Errorf("Failed to convert message: %v", err)
			continue
		}
		messages = append(messages, message)
	}

	return messages, nil
}
