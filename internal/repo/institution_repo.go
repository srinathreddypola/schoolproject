package repo

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"imsdemo/internal/domain"
	"imsdemo/internal/domain/institutiondomain"
	"imsdemo/internal/platform/database"
)

type InstitutionRepo struct{}

func NewInstitutionRepo() *InstitutionRepo {
	return &InstitutionRepo{}
}

func (repo *InstitutionRepo) Create(ctx context.Context, db database.DBTX, params CreateInstitutionRepoParams) (*institutiondomain.Institution, error) {
	query := `
		INSERT INTO institutions (
			code, name, type, email, phone,
			address_line1, address_line2, city, state,
			country, pincode, logo_url, status, metadata
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, 'pending', $13
		)
		RETURNING
			id, code, name, type, email, phone,
			address_line1, address_line2, city, state,
			country, pincode, logo_url, status, metadata,
			created_at, updated_at, deleted_at`

	row := db.QueryRow(ctx, query,
		params.Code,
		params.Name,
		params.Type,
		params.Email,
		params.Phone,
		params.Address.Lane1,
		params.Address.Lane2,
		params.Address.City,
		params.Address.State,
		params.Address.Country,
		params.Address.Pincode,
		params.LogoURL,
		params.Metadata,
	)

	return scanInstitution(row)
}

func (repo *InstitutionRepo) GetByID(ctx context.Context, db database.DBTX, id uuid.UUID) (*institutiondomain.Institution, error) {
	query := `
		SELECT
			id, code, name, type, email, phone,
			address_line1, address_line2, city, state,
			country, pincode, logo_url, status, metadata,
			created_at, updated_at, deleted_at
		FROM institutions
		WHERE id = $1
		AND deleted_at IS NULL`

	row := db.QueryRow(ctx, query, id)
	inst, err := scanInstitution(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, institutiondomain.ErrInstitutionNotFound
		}
		return nil, err
	}

	return inst, nil
}

func (repo *InstitutionRepo) GetByFilters(ctx context.Context, db database.DBTX, params GetInstitutionsRepoParams) ([]*institutiondomain.Institution, error) {
	query := `
		SELECT
			id, code, name, type, email, phone,
			address_line1, address_line2, city, state,
			country, pincode, logo_url, status, metadata,
			created_at, updated_at, deleted_at
		FROM institutions
		WHERE deleted_at IS NULL`

	args := []interface{}{}
	argIdx := 1

	if params.Status != nil {
		query += ` AND status = $` + itoa(argIdx)
		args = append(args, *params.Status)
		argIdx++
	}

	if params.Type != nil {
		query += ` AND type = $` + itoa(argIdx)
		args = append(args, *params.Type)
		argIdx++
	}

	if params.City != nil {
		query += ` AND city = $` + itoa(argIdx)
		args = append(args, *params.City)
		argIdx++
	}

	// cursor
	if params.Cursor != nil {
		if params.Direction == "next" {
			query += ` AND (created_at, id) < ($` + itoa(argIdx) + `, $` + itoa(argIdx+1) + `)`
		} else {
			query += ` AND (created_at, id) > ($` + itoa(argIdx) + `, $` + itoa(argIdx+1) + `)`
		}
		args = append(args, params.Cursor.CreatedAt, params.Cursor.ID)
		argIdx += 2
	}

	query += ` ORDER BY created_at DESC, id DESC`
	query += ` LIMIT $` + itoa(argIdx)
	args = append(args, params.Limit+1) // fetch one extra to check has_next

	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	institutions := make([]*institutiondomain.Institution, 0, params.Limit)
	for rows.Next() {
		inst, err := scanInstitutionRows(rows)
		if err != nil {
			return nil, err
		}
		institutions = append(institutions, inst)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return institutions, nil
}

func (repo *InstitutionRepo) Update(ctx context.Context, db database.DBTX, params UpdateInstitutionRepoParams) (*institutiondomain.Institution, error) {
	query := `
		UPDATE institutions SET
			name         = $1,
			type         = $2,
			email        = $3,
			phone        = $4,
			address_line1 = $5,
			address_line2 = $6,
			city         = $7,
			state        = $8,
			country      = $9,
			pincode      = $10,
			logo_url     = $11,
			metadata     = $12
		WHERE id = $13
		AND deleted_at IS NULL
		RETURNING
			id, code, name, type, email, phone,
			address_line1, address_line2, city, state,
			country, pincode, logo_url, status, metadata,
			created_at, updated_at, deleted_at`

	row := db.QueryRow(ctx, query,
		params.Name,
		params.Type,
		params.Email,
		params.Phone,
		params.Address.Lane1,
		params.Address.Lane2,
		params.Address.City,
		params.Address.State,
		params.Address.Country,
		params.Address.Pincode,
		params.LogoURL,
		params.Metadata,
		params.ID,
	)

	inst, err := scanInstitution(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, institutiondomain.ErrInstitutionNotFound
		}
		return nil, err
	}

	return inst, nil
}

func (repo *InstitutionRepo) UpdateStatus(ctx context.Context, db database.DBTX, id uuid.UUID, status institutiondomain.InstitutionStatus) error {
	query := `
		UPDATE institutions
		SET status = $1
		WHERE id = $2
		AND deleted_at IS NULL`

	cmd, err := db.Exec(ctx, query, status, id)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return institutiondomain.ErrInstitutionNotFound
	}

	return nil
}

func (repo *InstitutionRepo) SoftDelete(ctx context.Context, db database.DBTX, id uuid.UUID) error {
	query := `
		UPDATE institutions
		SET deleted_at = NOW(), status = 'deleted'
		WHERE id = $1
		AND deleted_at IS NULL`

	cmd, err := db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return institutiondomain.ErrInstitutionNotFound
	}

	return nil
}

// -------- Repo Params --------

type CreateInstitutionRepoParams struct {
	Code     string
	Name     string
	Type     institutiondomain.InstitutionType
	Email    string
	Phone    string
	Address  domain.Address
	LogoURL  string
	Metadata map[string]interface{}
}

type UpdateInstitutionRepoParams struct {
	ID       uuid.UUID
	Name     string
	Type     institutiondomain.InstitutionType
	Email    string
	Phone    string
	Address  domain.Address
	LogoURL  string
	Metadata map[string]interface{}
}

type InstitutionCursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

type GetInstitutionsRepoParams struct {
	Status    *institutiondomain.InstitutionStatus
	Type      *institutiondomain.InstitutionType
	City      *string
	Cursor    *InstitutionCursor
	Limit     int
	Direction string
}

// -------- Scanner --------

func scanInstitution(row pgx.Row) (*institutiondomain.Institution, error) {
	var inst institutiondomain.Institution
	var metadata []byte

	err := row.Scan(
		&inst.ID,
		&inst.Code,
		&inst.Name,
		&inst.Type,
		&inst.Email,
		&inst.Phone,
		&inst.Address.Lane1,
		&inst.Address.Lane2,
		&inst.Address.City,
		&inst.Address.State,
		&inst.Address.Country,
		&inst.Address.Pincode,
		&inst.LogoURL,
		&inst.Status,
		&metadata,
		&inst.CreatedAt,
		&inst.UpdatedAt,
		&inst.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &inst.Metadata); err != nil {
			return nil, err
		}
	}

	return &inst, nil
}

func scanInstitutionRows(rows pgx.Rows) (*institutiondomain.Institution, error) {
	var inst institutiondomain.Institution
	var metadata []byte

	err := rows.Scan(
		&inst.ID,
		&inst.Code,
		&inst.Name,
		&inst.Type,
		&inst.Email,
		&inst.Phone,
		&inst.Address.Lane1,
		&inst.Address.Lane2,
		&inst.Address.City,
		&inst.Address.State,
		&inst.Address.Country,
		&inst.Address.Pincode,
		&inst.LogoURL,
		&inst.Status,
		&metadata,
		&inst.CreatedAt,
		&inst.UpdatedAt,
		&inst.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &inst.Metadata); err != nil {
			return nil, err
		}
	}

	return &inst, nil
}

func itoa(i int) string {
	return strconv.Itoa(i)
}
