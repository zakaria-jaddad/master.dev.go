package store

import "database/sql"

type UserStore interface {
	CreateUser(user *User) (*User, error)
	GetUserByUsername(username string) (*User, error)
	UpdateUser(user *User) error
}

type password struct {
	palinText *string
	hash      []byte
}

type User struct {
	ID        int      `json:"id"`
	Username  string   `json:"username"`
	Email     string   `json:"email"`
	Password  password `json:"-"`
	Bio       string   `json:"bio"`
	CreatedAt string   `json:"created_at"`
	UpadedAt  string   `json:"updated_at"`
}

type PostgresUserStore struct {
	db *sql.DB
}

func NewPostgresUserStore(db *sql.DB) *PostgresUserStore {
	return &PostgresUserStore{db: db}
}

func (pg *PostgresUserStore) CreateUser(user *User) (*User, error) {
	var createdUser User

	query := `
	INSERT INTO users (username, email, password_hash, bio)
	VALUES ($1, $2, $3, $4)
	RETURNING id, created_at, updated_at
	`

	err := pg.db.QueryRow(query, user.Username, user.Email, user.Password.hash, user.Bio).Scan(&createdUser.ID, &createdUser.CreatedAt, &createdUser.UpadedAt)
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

	err := pg.db.QueryRow(query, username).Scan(&user.ID, &user.Username, &user.Email, &user.Password.hash, &user.Bio, &user.CreatedAt, &user.UpadedAt)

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
