package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}

type UserRepo interface {
	List(ctx context.Context) ([]User, error)
	Get(ctx context.Context, id string) (User, error)
	Create(ctx context.Context, name, email string) (User, error)
	Update(ctx context.Context, id, name, email string) (User, error)
	Delete(ctx context.Context, id string) error
}

type userRepo struct{ 
	db *pgxpool.Pool 
}

func NewUserRepo(db *pgxpool.Pool) UserRepo { 
	return &userRepo{db: db} 
}

func (r *userRepo) List(ctx context.Context) ([]User, error) {
	rows, err := r.db.Query(ctx, `select id, name, email, created_at, updated_at from users order by created_at desc`)
	if err != nil { return nil, err }
	defer rows.Close()

	var out []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *userRepo) Get(ctx context.Context, id string) (User, error) {
	var u User
	err := r.db.QueryRow(ctx,
		`select id, name, email, created_at, updated_at from users where id = $1`, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) { return User{}, ErrNotFound }
	return u, err
}

func (r *userRepo) Create(ctx context.Context, name, email string) (User, error) {
	id := uuid.New()
	var u User
	err := r.db.QueryRow(ctx,
		`insert into users (id, name, email) values ($1, $2, $3)
		 returning id, name, email, created_at, updated_at`,
		id, name, email,
	).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

func (r *userRepo) Update(ctx context.Context, id, name, email string) (User, error) {
	var u User
	cmd := `update users set name=$2, email=$3 where id=$1 returning id, name, email, created_at, updated_at`
	err := r.db.QueryRow(ctx, cmd, id, name, email).
		Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) { return User{}, ErrNotFound }
	return u, err
}

func (r *userRepo) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `delete from users where id = $1`, id)
	if err != nil { return err }
	if tag.RowsAffected() == 0 { return ErrNotFound }
	return nil
}
