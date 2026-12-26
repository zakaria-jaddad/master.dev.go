package store

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserStore interface {
	GetUsers() ([]User, error)
	CreateUser(user *User) (*User, error)
	GetUserByUsername(username string) (*User, error)
	GetUserToken(scope string, plaintextPassword string) (*User, error)
	UpdateUser(user *User) error
}

type password struct {
	palinText *string
	hash      []byte
}

func (p *password) SetPassword(pwd string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), 12)
	if err != nil {
		return err
	}

	p.palinText = &pwd
	p.hash = hash
	return nil
}

// ComparePassword compares the provided password with the stored hash.
// Returns (true, nil) if they match, or an (false, error) if they don't.
func (p *password) ComparePassword(pwd string) (bool, error) {
	err := bcrypt.CompareHashAndPassword(p.hash, []byte(pwd))
	if err != nil {
		switch {
		case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
			return false, nil
		default:
			return false, err
		}
	}
	return true, nil
}

type User struct {
	ID        int      `json:"id"`
	Username  string   `json:"username"`
	Email     string   `json:"email"`
	Password  password `json:"-"`
	Bio       string   `json:"bio"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

var AnonymousUser = &User{}

func (u *User) IsAnanymous() bool {
	return u == AnonymousUser
}

type PostgresUserStore struct {
	db *sql.DB
}

func NewPostgresUserStore(db *sql.DB) *PostgresUserStore {
	return &PostgresUserStore{db: db}
}

func (pg *PostgresUserStore) GetUsers() ([]User, error) {
	var users []User

	query := `
		SELECT id, username, email, bio, created_at, updated_at
		FROM users
	`
	rows, err := pg.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Bio, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (pg *PostgresUserStore) CreateUser(user *User) (*User, error) {
	var createdUser User

	query := `
	INSERT INTO users (username, email, password_hash, bio)
	VALUES ($1, $2, $3, $4)
	RETURNING id, username, email, bio, created_at, updated_at
	`

	err := pg.db.QueryRow(query,
		user.Username,
		user.Email,
		user.Password.hash,
		user.Bio,
	).Scan(&createdUser.ID, &createdUser.Username, &createdUser.Email, &createdUser.Bio, &createdUser.CreatedAt, &createdUser.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &createdUser, nil
}

func (pg *PostgresUserStore) GetUserByUsername(username string) (*User, error) {
	var user User

	query := `
	SELECT id, username, email, password_hash, bio, created_at, updated_at
  FROM users
  WHERE username = $1
	`

	err := pg.db.QueryRow(query, username).Scan(&user.ID, &user.Username, &user.Email, &user.Password.hash, &user.Bio, &user.CreatedAt, &user.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (pg *PostgresUserStore) UpdateUser(user *User) error {
	query := `
  UPDATE users
  SET username = $1, email = $2, bio = $3, updated_at = CURRENT_TIMESTAMP
  WHERE id = $4
  RETURNING updated_at
  `

	result, err := pg.db.Exec(query, user.Username, user.Email, user.Bio, user.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (pg *PostgresUserStore) GetUserToken(scope string, plaintextPassword string) (*User, error) {
	tokenHash := sha256.Sum256([]byte(plaintextPassword))

	query := `
  SELECT u.id, u.username, u.email, u.password_hash, u.bio, u.created_at, u.updated_at
  FROM users u
  INNER JOIN tokens t ON t.user_id = u.id
  WHERE t.hash = $1 AND t.scope = $2 and t.expiry > $3
  `

	user := &User{
		Password: password{},
	}

	err := pg.db.QueryRow(query, tokenHash[:], scope, time.Now()).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password.hash,
		&user.Bio,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}
