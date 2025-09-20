package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"github.com/Olzzhas/baimir-go/internal/config"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// MongoDB wraps mongo.Client with additional functionality
type MongoDB struct {
	client   *mongo.Client
	database *mongo.Database
	logger   *logger.Logger
}

// NewMongoConnection creates a new MongoDB connection
func NewMongoConnection(cfg *config.MongoConfig, logger *logger.Logger) (*MongoDB, error) {
	logger.Infof("Connecting to MongoDB at %s", cfg.URI)

	// Set client options
	clientOptions := options.Client().ApplyURI(cfg.URI)
	
	// Set timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Test the connection
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		client.Disconnect(ctx)
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database := client.Database(cfg.Database)

	logger.Info("Successfully connected to MongoDB")

	return &MongoDB{
		client:   client,
		database: database,
		logger:   logger,
	}, nil
}

// GetDatabase returns the MongoDB database instance
func (m *MongoDB) GetDatabase() *mongo.Database {
	return m.database
}

// GetClient returns the MongoDB client instance
func (m *MongoDB) GetClient() *mongo.Client {
	return m.client
}

// GetCollection returns a MongoDB collection
func (m *MongoDB) GetCollection(name string) *mongo.Collection {
	return m.database.Collection(name)
}

// HealthCheck performs a health check on MongoDB
func (m *MongoDB) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := m.client.Ping(ctx, readpref.Primary())
	if err != nil {
		m.logger.Errorf("MongoDB health check failed: %v", err)
		return fmt.Errorf("MongoDB health check failed: %w", err)
	}

	return nil
}

// Close closes the MongoDB connection
func (m *MongoDB) Close(ctx context.Context) error {
	m.logger.Info("Closing MongoDB connection")
	return m.client.Disconnect(ctx)
}

// LogEntry represents a log entry structure for MongoDB
type LogEntry struct {
	Timestamp time.Time              `bson:"timestamp"`
	Level     string                 `bson:"level"`
	Message   string                 `bson:"message"`
	Service   string                 `bson:"service"`
	UserID    *int64                 `bson:"user_id,omitempty"`
	RequestID string                 `bson:"request_id,omitempty"`
	Method    string                 `bson:"method,omitempty"`
	Path      string                 `bson:"path,omitempty"`
	Status    int                    `bson:"status,omitempty"`
	Duration  time.Duration          `bson:"duration,omitempty"`
	Error     string                 `bson:"error,omitempty"`
	Metadata  map[string]interface{} `bson:"metadata,omitempty"`
}

// LogRequest logs an HTTP request to MongoDB
func (m *MongoDB) LogRequest(ctx context.Context, entry LogEntry) error {
	collection := m.GetCollection("request_logs")
	
	entry.Timestamp = time.Now().UTC()
	entry.Service = "baimir-api"
	
	_, err := collection.InsertOne(ctx, entry)
	if err != nil {
		m.logger.Errorf("Failed to log request to MongoDB: %v", err)
		return err
	}
	
	return nil
}

// LogError logs an error to MongoDB
func (m *MongoDB) LogError(ctx context.Context, entry LogEntry) error {
	collection := m.GetCollection("error_logs")
	
	entry.Timestamp = time.Now().UTC()
	entry.Service = "baimir-api"
	entry.Level = "error"
	
	_, err := collection.InsertOne(ctx, entry)
	if err != nil {
		m.logger.Errorf("Failed to log error to MongoDB: %v", err)
		return err
	}
	
	return nil
}

// LogActivity logs user activity to MongoDB
func (m *MongoDB) LogActivity(ctx context.Context, entry LogEntry) error {
	collection := m.GetCollection("activity_logs")
	
	entry.Timestamp = time.Now().UTC()
	entry.Service = "baimir-api"
	
	_, err := collection.InsertOne(ctx, entry)
	if err != nil {
		m.logger.Errorf("Failed to log activity to MongoDB: %v", err)
		return err
	}
	
	return nil
}
