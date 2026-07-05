package ops

import (
	"gophprofile/internal/shared/broker"
	"gophprofile/internal/shared/db/conn"
	"gophprofile/internal/shared/s3"
	"log/slog"
)

type Handler struct {
	db     *conn.DB
	s3     *s3.Client
	broker *broker.Broker
	log    *slog.Logger
}
type Prop struct {
	DB     *conn.DB
	S3     *s3.Client
	Broker *broker.Broker
	Logger *slog.Logger
}

func NewHandler(prop Prop) *Handler {
	return &Handler{
		db:     prop.DB,
		s3:     prop.S3,
		broker: prop.Broker,
		log:    prop.Logger,
	}
}
