package service

import (
	"context"
	"imsdemo/internal/api/response"
	"imsdemo/internal/domain/branchdomain"
	"imsdemo/internal/repo"
)

type BranchService struct {
	branchRepo *repo.BranchRepo
}

func NewBranchService(br_repo *repo.BranchRepo) *BranchService {
	return &BranchService{branchRepo: br_repo}
}

func (service *BranchService) CreateBranch(ctx context.Context, params *CreateBranchParams) (*branchdomain.Branch, error) {
	return nil, nil
}

func (service *BranchService) GetBranchById(ctx context.Context, id string) (*branchdomain.Branch, error) {
	return nil, nil
}

func (srevice *BranchService) GetBranches(ctx context.Context, params GetBranchesParams) (*branchdomain.Branch, *response.CursorMeta, error) {
	return nil, nil, nil
}

func (service *BranchService) UpdateBranch(ctx context.Context, params *UpdateBranchParams) (*branchdomain.Branch, error) {
	return nil, nil
}

func (service *BranchService) UpdateBranchStatus(ctx context.Context, params *UpdateBranchStatusParams) error {
	return nil
}

func (service *BranchService) DeleteBranch(ctx context.Context, params *DeleteBranchParams) error {
	return nil
}
