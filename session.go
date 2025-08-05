package kattie

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

var (
	ErrSessionNotFound    = errors.New("session not found")
	ErrRedisNotConfigured = errors.New("redis client not configured")
)

// SessionManager manages chat sessions
type SessionManager struct {
	redis  *redis.Client
	config SessionConfig
	logger *zap.Logger
}

// SessionData represents session data stored in Redis
type SessionData struct {
	SessionID string                 `json:"session_id"`
	Messages  Messages               `json:"messages"`
	Metadata  map[string]interface{} `json:"metadata"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// NewSessionManager creates a new session manager
func NewSessionManager(redisClient *redis.Client, config SessionConfig, logger *zap.Logger) *SessionManager {
	return &SessionManager{
		redis:  redisClient,
		config: config,
		logger: logger,
	}
}

// CreateSession creates a new session
func (k *Kattie) CreateSession(ctx context.Context, sessionID string) error {
	if k.redisClient == nil {
		return ErrRedisNotConfigured
	}

	sessionData := SessionData{
		SessionID: sessionID,
		Messages:  make(Messages, 0),
		Metadata:  make(map[string]interface{}),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	data, err := json.Marshal(sessionData)
	if err != nil {
		k.logger.Error("failed to marshal session data", zap.Error(err))
		return fmt.Errorf("failed to marshal session data: %w", err)
	}

	key := k.getSessionKey(sessionID)
	err = k.redisClient.Set(ctx, key, data, k.config.Session.TTL).Err()
	if err != nil {
		k.logger.Error("failed to create session", zap.String("session_id", sessionID), zap.Error(err))
		return fmt.Errorf("failed to create session: %w", err)
	}

	k.logger.Info("session created", zap.String("session_id", sessionID))
	return nil
}

// GetSession retrieves a session from Redis
func (k *Kattie) GetSession(ctx context.Context, sessionID string) (*SessionData, error) {
	if k.redisClient == nil {
		return nil, ErrRedisNotConfigured
	}

	key := k.getSessionKey(sessionID)
	data, err := k.redisClient.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrSessionNotFound
		}
		k.logger.Error("failed to get session", zap.String("session_id", sessionID), zap.Error(err))
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	var sessionData SessionData
	err = json.Unmarshal([]byte(data), &sessionData)
	if err != nil {
		k.logger.Error("failed to unmarshal session data", zap.String("session_id", sessionID), zap.Error(err))
		return nil, fmt.Errorf("failed to unmarshal session data: %w", err)
	}

	return &sessionData, nil
}

// AddMessage adds a message to a session
func (k *Kattie) AddMessage(ctx context.Context, sessionID string, message Message) error {
	if k.redisClient == nil {
		return ErrRedisNotConfigured
	}

	// Get existing session or create new one
	sessionData, err := k.GetSession(ctx, sessionID)
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			// Create new session
			err = k.CreateSession(ctx, sessionID)
			if err != nil {
				return err
			}
			sessionData = &SessionData{
				SessionID: sessionID,
				Messages:  make(Messages, 0),
				Metadata:  make(map[string]interface{}),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
		} else {
			return err
		}
	}

	// Add message to session
	sessionData.Messages.Add(message)
	sessionData.UpdatedAt = time.Now()

	// Limit messages if max_messages is set
	if k.config.Session.MaxMessages > 0 && len(sessionData.Messages) > k.config.Session.MaxMessages {
		// Keep only the latest messages
		start := len(sessionData.Messages) - k.config.Session.MaxMessages
		sessionData.Messages = sessionData.Messages[start:]
	}

	// Save updated session
	data, err := json.Marshal(sessionData)
	if err != nil {
		k.logger.Error("failed to marshal session data", zap.Error(err))
		return fmt.Errorf("failed to marshal session data: %w", err)
	}

	key := k.getSessionKey(sessionID)
	err = k.redisClient.Set(ctx, key, data, k.config.Session.TTL).Err()
	if err != nil {
		k.logger.Error("failed to update session", zap.String("session_id", sessionID), zap.Error(err))
		return fmt.Errorf("failed to update session: %w", err)
	}

	k.logger.Debug("message added to session",
		zap.String("session_id", sessionID),
		zap.String("message_id", message.ID),
		zap.String("role", string(message.Role)))

	return nil
}

// GetMessages retrieves all messages from a session
func (k *Kattie) GetMessages(ctx context.Context, sessionID string) (Messages, error) {
	sessionData, err := k.GetSession(ctx, sessionID)
	if err != nil {
		if errors.Is(err, ErrSessionNotFound) {
			return make(Messages, 0), nil // Return empty messages for new session
		}
		return nil, err
	}

	return sessionData.Messages, nil
}

// DeleteSession deletes a session from Redis
func (k *Kattie) DeleteSession(ctx context.Context, sessionID string) error {
	if k.redisClient == nil {
		return ErrRedisNotConfigured
	}

	key := k.getSessionKey(sessionID)
	err := k.redisClient.Del(ctx, key).Err()
	if err != nil {
		k.logger.Error("failed to delete session", zap.String("session_id", sessionID), zap.Error(err))
		return fmt.Errorf("failed to delete session: %w", err)
	}

	k.logger.Info("session deleted", zap.String("session_id", sessionID))
	return nil
}

// UpdateSessionTTL updates the TTL of a session
func (k *Kattie) UpdateSessionTTL(ctx context.Context, sessionID string) error {
	if k.redisClient == nil {
		return ErrRedisNotConfigured
	}

	key := k.getSessionKey(sessionID)
	err := k.redisClient.Expire(ctx, key, k.config.Session.TTL).Err()
	if err != nil {
		k.logger.Error("failed to update session TTL", zap.String("session_id", sessionID), zap.Error(err))
		return fmt.Errorf("failed to update session TTL: %w", err)
	}

	return nil
}

// getSessionKey generates Redis key for session
func (k *Kattie) getSessionKey(sessionID string) string {
	return k.config.Session.Prefix + sessionID
}

// ListSessions lists all session IDs (for debugging purposes)
func (k *Kattie) ListSessions(ctx context.Context) ([]string, error) {
	if k.redisClient == nil {
		return nil, ErrRedisNotConfigured
	}

	pattern := k.config.Session.Prefix + "*"
	keys, err := k.redisClient.Keys(ctx, pattern).Result()
	if err != nil {
		k.logger.Error("failed to list sessions", zap.Error(err))
		return nil, fmt.Errorf("failed to list sessions: %w", err)
	}

	// Remove prefix from keys
	sessions := make([]string, len(keys))
	prefixLen := len(k.config.Session.Prefix)
	for i, key := range keys {
		sessions[i] = key[prefixLen:]
	}

	return sessions, nil
}
