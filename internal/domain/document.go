package domain

import (
	"time"

	"github.com/google/uuid"
)

type DocumentType string

const (
	DocumentTypeCodingStyle  DocumentType = "coding_style"
	DocumentTypeArchitecture DocumentType = "architecture"
	DocumentTypeParadigm     DocumentType = "paradigm"
	DocumentTypePattern      DocumentType = "pattern"
	DocumentTypeGeneral      DocumentType = "general"
)

func (t DocumentType) Valid() bool {
	switch t {
	case DocumentTypeCodingStyle, DocumentTypeArchitecture, DocumentTypeParadigm,
		DocumentTypePattern, DocumentTypeGeneral:
		return true
	}
	return false
}

type Document struct {
	ID        uuid.UUID    `json:"id"`
	ProjectID uuid.UUID    `json:"project_id"`
	Type      DocumentType `json:"type"`
	Title     string       `json:"title"`
	Content   string       `json:"content"`
	Tags      []string     `json:"tags"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

type CreateDocumentInput struct {
	Type    DocumentType `json:"type"    validate:"required"`
	Title   string       `json:"title"   validate:"required"`
	Content string       `json:"content"`
	Tags    []string     `json:"tags"`
}

type UpdateDocumentInput struct {
	Type    DocumentType `json:"type"    validate:"required"`
	Title   string       `json:"title"   validate:"required"`
	Content string       `json:"content"`
	Tags    []string     `json:"tags"`
}
