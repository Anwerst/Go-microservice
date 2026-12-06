package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go-microservice/utils"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type AuditEvent struct {
	Timestamp time.Time `json:"timestamp"`
	Action    string    `json:"action"`
	UserID    int       `json:"userId"`
	RequestID string    `json:"requestId"`
	Details   any       `json:"details,omitempty"`
}

type AuditService struct {
	logger utils.Logger
	cfg    utils.Config

	ch   chan AuditEvent
	done chan struct{}

	minio *minio.Client
}

func NewAuditService(logger utils.Logger, cfg utils.Config) *AuditService {
	s := &AuditService{
		logger: logger,
		cfg:    cfg,
		ch:     make(chan AuditEvent, 10_000),
		done:   make(chan struct{}),
	}

	if cfg.MinioEndpoint != "" && cfg.MinioAccessKey != "" && cfg.MinioSecretKey != "" && cfg.MinioBucket != "" {
		client, err := minio.New(cfg.MinioEndpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
			Secure: cfg.MinioUseSSL,
		})
		if err != nil {
			logger.Errorf("minio init failed: %v (audit will log to stdout only)", err)
		} else {
			s.minio = client
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			exists, err := client.BucketExists(ctx, cfg.MinioBucket)
			if err == nil && !exists {
				if err := client.MakeBucket(ctx, cfg.MinioBucket, minio.MakeBucketOptions{}); err != nil {
					logger.Errorf("minio make bucket failed: %v (audit will log to stdout only)", err)
					s.minio = nil
				}
			}
		}
	}

	go s.worker()
	return s
}

func (s *AuditService) Emit(e AuditEvent) {
	select {
	case s.ch <- e:
	default:
		s.logger.Warnf("audit channel full; dropping audit event action=%s userId=%d requestId=%s", e.Action, e.UserID, e.RequestID)
	}
}

func (s *AuditService) worker() {
	defer close(s.done)
	for e := range s.ch {
		b, _ := json.Marshal(e)
		s.logger.Infof("AUDIT %s", string(b))

		if s.minio != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			objName := fmt.Sprintf("audit/%s_%s_%d.json", e.Timestamp.UTC().Format("20060102T150405.000Z"), e.Action, e.UserID)
			_, err := s.minio.PutObject(ctx, s.cfg.MinioBucket, objName, bytes.NewReader(b), int64(len(b)), minio.PutObjectOptions{
				ContentType: "application/json",
			})
			cancel()
			if err != nil {
				s.logger.Errorf("minio putobject failed: %v", err)
			}
		}
	}
}

func (s *AuditService) Close() {
	close(s.ch)
	<-s.done
}
