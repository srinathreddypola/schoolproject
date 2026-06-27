package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"imsdemo/internal/domain/institutiondomain"
	"imsdemo/internal/platform/database"
	"imsdemo/internal/repo"
)

type InstitutionService struct {
	db              *database.Manager
	institutionRepo *repo.InstitutionRepo
}

func NewInstitutionService(db *database.Manager, institutionRepo *repo.InstitutionRepo) *InstitutionService {
	return &InstitutionService{
		db:              db,
		institutionRepo: institutionRepo,
	}
}

func (service *InstitutionService) CreateInstitution(ctx context.Context, params CreateInstitutionParams) (*institutiondomain.Institution, error) {
	repoParams := repo.CreateInstitutionRepoParams{
		Code:     strings.TrimSpace(params.Code),
		Name:     strings.TrimSpace(params.Name),
		Type:     params.Type,
		Email:    strings.ToLower(strings.TrimSpace(params.Email)),
		Phone:    strings.TrimSpace(params.Phone),
		Address:  params.Address,
		LogoURL:  params.LogoURL,
		Metadata: params.Metadata,
	}

	institution, err := service.institutionRepo.Create(ctx, service.db.DB(), repoParams)
	if err != nil {
		return nil, err
	}

	return institution, nil
}

func (service *InstitutionService) GetInstitution(ctx context.Context, id uuid.UUID) (*institutiondomain.Institution, error) {
	institution, err := service.institutionRepo.GetByID(ctx, service.db.DB(), id)
	if err != nil {
		return nil, err
	}

	return institution, nil
}

func (service *InstitutionService) GetInstitutions(ctx context.Context, params GetInstitutionsParams) ([]*institutiondomain.Institution, *CursorResult, error) {
	repoParams := repo.GetInstitutionsRepoParams{
		Status:    params.Status,
		Type:      params.Type,
		City:      params.City,
		Limit:     params.Pagination.Limit,
		Direction: string(params.Pagination.Direction),
	}

	// decode cursor if provided
	if params.Pagination.Cursor != nil && *params.Pagination.Cursor != "" {
		cursor, err := decodeInstitutionCursor(*params.Pagination.Cursor)
		if err != nil {
			return nil, nil, institutiondomain.ErrInvalidCursorToken
		}
		repoParams.Cursor = cursor
	}

	institutions, err := service.institutionRepo.GetByFilters(ctx, service.db.DB(), repoParams)
	if err != nil {
		return nil, nil, err
	}

	// build cursor meta
	limit := params.Pagination.Limit
	hasNext := len(institutions) > limit
	if hasNext {
		institutions = institutions[:limit] // trim extra
	}

	cursorResult := &CursorResult{
		HasNext: hasNext,
		HasPrev: params.Pagination.Cursor != nil,
		Limit:   limit,
	}

	if hasNext && len(institutions) > 0 {
		last := institutions[len(institutions)-1]
		next := encodeInstitutionCursor(last.CreatedAt, last.ID)
		cursorResult.NextCursor = &next
	}

	if params.Pagination.Cursor != nil && len(institutions) > 0 {
		first := institutions[0]
		prev := encodeInstitutionCursor(first.CreatedAt, first.ID)
		cursorResult.PrevCursor = &prev
	}

	return institutions, cursorResult, nil
}

func (service *InstitutionService) UpdateInstitution(ctx context.Context, params UpdateInstitutionParams) (*institutiondomain.Institution, error) {
	// verify exists
	_, err := service.institutionRepo.GetByID(ctx, service.db.DB(), params.ID)
	if err != nil {
		return nil, err
	}

	repoParams := repo.UpdateInstitutionRepoParams{
		ID:       params.ID,
		Name:     strings.TrimSpace(params.Name),
		Type:     params.Type,
		Email:    strings.ToLower(strings.TrimSpace(params.Email)),
		Phone:    strings.TrimSpace(params.Phone),
		Address:  params.Address,
		LogoURL:  params.LogoURL,
		Metadata: params.Metadata,
	}

	institution, err := service.institutionRepo.Update(ctx, service.db.DB(), repoParams)
	if err != nil {
		return nil, err
	}

	return institution, nil
}

func (service *InstitutionService) UpdateInstitutionStatus(ctx context.Context, params UpdateInstitutionStatusParams) error {
	// verify exists
	inst, err := service.institutionRepo.GetByID(ctx, service.db.DB(), params.ID)
	if err != nil {
		return err
	}

	// guard — can't change status of deleted institution
	if inst.IsDeleted() {
		return institutiondomain.ErrInstitutionDeleted
	}

	return service.institutionRepo.UpdateStatus(ctx, service.db.DB(), params.ID, params.Status)
}

func (service *InstitutionService) DeleteInstitution(ctx context.Context, id uuid.UUID) error {
	// verify exists
	inst, err := service.institutionRepo.GetByID(ctx, service.db.DB(), id)
	if err != nil {
		return err
	}

	if inst.IsDeleted() {
		return institutiondomain.ErrInstitutionDeleted
	}

	return service.institutionRepo.SoftDelete(ctx, service.db.DB(), id)
}

// -------- Cursor Helpers --------

type CursorResult struct {
	NextCursor *string
	PrevCursor *string
	HasNext    bool
	HasPrev    bool
	Limit      int
}

func encodeInstitutionCursor(createdAt time.Time, id uuid.UUID) string {
	raw := fmt.Sprintf("%s,%s", createdAt.UTC().Format(time.RFC3339Nano), id.String())
	return base64.StdEncoding.EncodeToString([]byte(raw))
}

func decodeInstitutionCursor(cursor string) (*repo.InstitutionCursor, error) {
	b, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return nil, err
	}

	parts := strings.SplitN(string(b), ",", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid cursor format")
	}

	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return nil, err
	}

	id, err := uuid.Parse(parts[1])
	if err != nil {
		return nil, err
	}

	return &repo.InstitutionCursor{CreatedAt: t, ID: id}, nil
}

// keep _ import for json
var _ = json.Marshal
