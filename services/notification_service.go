package services

import (
	"time"

	"go-microservice/utils"
)

type Notification struct {
	Timestamp time.Time `json:"timestamp"`
	Channel   string    `json:"channel"`
	Message   string    `json:"message"`
	RequestID string    `json:"requestId"`
}

type NotificationService struct {
	logger utils.Logger
	ch     chan Notification
	done   chan struct{}
}

func NewNotificationService(logger utils.Logger) *NotificationService {
	s := &NotificationService{
		logger: logger,
		ch:     make(chan Notification, 10_000),
		done:   make(chan struct{}),
	}
	go s.worker()
	return s
}

func (s *NotificationService) Send(n Notification) {
	select {
	case s.ch <- n:
	default:
		s.logger.Warnf("notification channel full; dropping notification channel=%s requestId=%s", n.Channel, n.RequestID)
	}
}

func (s *NotificationService) worker() {
	defer close(s.done)
	for n := range s.ch {
		s.logger.Infof("NOTIFY channel=%s requestId=%s msg=%s", n.Channel, n.RequestID, n.Message)
	}
}

func (s *NotificationService) Close() {
	close(s.ch)
	<-s.done
}
