package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Exam mô tả một đề thi mẫu (TOEIC, IELTS, JLPT, HSK,...).
type Exam struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Code          string    `gorm:"size:32;uniqueIndex;not null" json:"code"` // e.g. JLPT-N5-01
	Language      string    `gorm:"size:8;index;not null" json:"language"`    // en | ja | zh
	Level         string    `gorm:"size:32;index" json:"level,omitempty"`     // N5..N1, HSK1..6, A1..C2
	NameVI        string    `json:"name_vi,omitempty"`
	NameEN        string    `json:"name_en,omitempty"`
	NameJA        string    `json:"name_ja,omitempty"`
	NameZH        string    `json:"name_zh,omitempty"`
	DurationMin   int       `json:"duration_min,omitempty"`
	QuestionCount int       `json:"question_count,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (e *Exam) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}
