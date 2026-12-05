package repositories

import (
	"context"
	"errors"
	"time"

	"humanica-back/entities"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email already used")
)

type EmployeeRepository struct {
	db *pgxpool.Pool
}

func NewEmployeeRepository(db *pgxpool.Pool) *EmployeeRepository {
	return &EmployeeRepository{db: db}
}

// querier is satisfied by both the pool and a transaction.
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

const selectEmployee = `
	SELECT e.id, e.first_name, e.last_name, e.email, e.password_hash, e.phone, e.address, e.photo_path,
	       COALESCE((SELECT array_agg(s.skill_id ORDER BY s.skill_id) FROM employee_skills s WHERE s.employee_id = e.id), '{}')
	FROM employees e`

func scanEmployee(row pgx.Row) (*entities.Employee, error) {
	var e entities.Employee
	err := row.Scan(&e.ID, &e.FirstName, &e.LastName, &e.Email, &e.PasswordHash, &e.Phone, &e.Address, &e.PhotoPath, &e.Skills)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &e, err
}

func (r *EmployeeRepository) FindByEmail(ctx context.Context, email string) (*entities.Employee, error) {
	return scanEmployee(r.db.QueryRow(ctx, selectEmployee+` WHERE lower(e.email) = lower($1)`, email))
}

func (r *EmployeeRepository) FindByID(ctx context.Context, id int) (*entities.Employee, error) {
	return findByID(ctx, r.db, id, false)
}

func findByID(ctx context.Context, q querier, id int, forUpdate bool) (*entities.Employee, error) {
	sql := selectEmployee + ` WHERE e.id = $1`
	if forUpdate {
		sql += ` FOR UPDATE OF e`
	}
	return scanEmployee(q.QueryRow(ctx, sql, id))
}

func (r *EmployeeRepository) SkillOptions(ctx context.Context) ([]entities.SkillOption, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name FROM skill_options ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[entities.SkillOption])
}

func (r *EmployeeRepository) History(ctx context.Context, employeeID int, since time.Time) ([]entities.HistoryEntry, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, field, old_value, new_value, changed_at
		FROM profile_changes
		WHERE employee_id = $1 AND changed_at >= $2
		ORDER BY changed_at DESC, id DESC`, employeeID, since)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[entities.HistoryEntry])
}

// Update locks the employee row, lets diff decide the new values and the changed fields,
// then saves them and one profile_changes row per change, all in one transaction.
func (r *EmployeeRepository) Update(
	ctx context.Context,
	id int,
	diff func(current entities.Employee) (entities.Employee, []entities.Change, error),
) (*entities.Employee, []entities.Change, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	current, err := findByID(ctx, tx, id, true)
	if err != nil {
		return nil, nil, err
	}
	next, changes, err := diff(*current)
	if err != nil || len(changes) == 0 {
		return current, nil, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE employees SET phone = $2, email = $3, address = $4, photo_path = $5, updated_at = now()
		WHERE id = $1`, id, next.Phone, next.Email, next.Address, next.PhotoPath)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil, nil, ErrEmailTaken
	}
	if err != nil {
		return nil, nil, err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM employee_skills WHERE employee_id = $1`, id); err != nil {
		return nil, nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO employee_skills (employee_id, skill_id) SELECT $1, unnest($2::int[])`, id, next.Skills); err != nil {
		return nil, nil, err
	}

	for _, c := range changes {
		if _, err := tx.Exec(ctx, `
			INSERT INTO profile_changes (employee_id, field, old_value, new_value) VALUES ($1, $2, $3, $4)`,
			id, c.Field, c.OldValue, c.NewValue); err != nil {
			return nil, nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}
	return &next, changes, nil
}
