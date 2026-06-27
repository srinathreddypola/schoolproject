package service

import (
	"context"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain/coursedomain"
)

type CourseService struct {
}

func NewCourseService() *CourseService {
	return &CourseService{}
}

func (service *CourseService) CreateCourse(ctx context.Context, params *CreateCourseParams) (*coursedomain.Course, error) {
	return nil, nil
}

func (service *CourseService) GetCourseByID(ctx context.Context, id string) (*coursedomain.Course, error) {
	return nil, nil
}

func (service *CourseService) GetCourses(ctx context.Context, params *GetCoursesParams) (*coursedomain.Course, *response.CursorMeta, error) {
	return nil, nil, nil
}

func (service *CourseService) UpdateCourse(ctx context.Context, params *UpdateCourseParams) (*coursedomain.Course, error) {
	return nil, nil
}

func (service *CourseService) UpdateCourseStatus(ctx context.Context, params *UpdateCourseStatusParams) error {
	return nil
}
