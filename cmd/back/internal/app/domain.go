package app

import (
	"time"

	"github.com/gofrs/uuid/v5"
)

type Note struct {
	Id        uuid.UUID
	Text      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
