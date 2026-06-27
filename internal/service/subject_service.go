package service

import (
	"context"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain/subjectdomain"
)

type SubjectService struct {
}

func NewSubjectService() *SubjectService {
	return &SubjectService{}
}

func (srevice *SubjectService) CreateSubject(ctx context.Context, params *CreateSubjectParams) (*subjectdomain.Subject, error) {
	return nil, nil
}

func (srevice *SubjectService) GetSubjectByID(ctx context.Context, id string) (*subjectdomain.Subject, error) {
	return nil, nil
}

func (srevice *SubjectService) GetSubjects(ctx context.Context, params *GetSubjectsParams) (*subjectdomain.Subject, *response.CursorMeta, error) {
	return nil, nil, nil
}

func (srevice *SubjectService) UpdateSubject(ctx context.Context, params *UpdateSubjectParams) (*subjectdomain.Subject, error) {
	return nil, nil
}

func (srevice *SubjectService) UpdateSubjectStatus(ctx context.Context, params *UpdateSubjectStatusParams) error {
	return nil
}
