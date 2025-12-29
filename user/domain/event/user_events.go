package event

import "time"

// DomainEvent 领域事件接口
type DomainEvent interface {
	// OccurredOn 事件发生时间
	OccurredOn() time.Time
	// EventType 事件类型
	EventType() string
}

// UserRegisteredEvent 用户注册事件
type UserRegisteredEvent struct {
	UserID    string
	Username  string
	Email     string
	Timestamp time.Time
}

func NewUserRegisteredEvent(userID, username, email string) *UserRegisteredEvent {
	return &UserRegisteredEvent{
		UserID:    userID,
		Username:  username,
		Email:     email,
		Timestamp: time.Now(),
	}
}

func (e *UserRegisteredEvent) OccurredOn() time.Time {
	return e.Timestamp
}

func (e *UserRegisteredEvent) EventType() string {
	return "user.registered"
}

// UserActivatedEvent 用户激活事件
type UserActivatedEvent struct {
	UserID    string
	Timestamp time.Time
}

func NewUserActivatedEvent(userID string) *UserActivatedEvent {
	return &UserActivatedEvent{
		UserID:    userID,
		Timestamp: time.Now(),
	}
}

func (e *UserActivatedEvent) OccurredOn() time.Time {
	return e.Timestamp
}

func (e *UserActivatedEvent) EventType() string {
	return "user.activated"
}

// UserBlockedEvent 用户封禁事件
type UserBlockedEvent struct {
	UserID    string
	Reason    string
	Timestamp time.Time
}

func NewUserBlockedEvent(userID, reason string) *UserBlockedEvent {
	return &UserBlockedEvent{
		UserID:    userID,
		Reason:    reason,
		Timestamp: time.Now(),
	}
}

func (e *UserBlockedEvent) OccurredOn() time.Time {
	return e.Timestamp
}

func (e *UserBlockedEvent) EventType() string {
	return "user.blocked"
}
