package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

var ErrCredentials = errors.New("invalid email or password")
var ErrAccount = errors.New("invalid account details")
var ErrDuplicateEmail = errors.New("an account with this email already exists")

// SessionLifetime bounds how long a stolen cookie stays useful.
const SessionLifetime = 12 * time.Hour

type User struct {
	ID          int64
	Email       string
	DisplayName string
	Role        string
	Active      bool
	CreatedAt   time.Time
	Devices     int
}

func (u User) IsAdmin() bool { return u.Role == "admin" }

// Session is the authenticated request context loaded from PostgreSQL.
type Session struct {
	User      User
	CSRF      string
	ExpiresAt time.Time
}

// NormalizeEmail lowercases and validates a plain address (no display name).
func NormalizeEmail(email string) (string, bool) {
	email = strings.ToLower(strings.TrimSpace(email))
	parsed, err := mail.ParseAddress(email)
	return email, err == nil && parsed.Address == email && len(email) <= 254
}

// ValidPassword keeps within bcrypt's 72-byte input limit.
func ValidPassword(password string) bool {
	return len(password) >= 10 && len(password) <= 72
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(hash), err
}

// A fixed hash lets failed lookups spend the same bcrypt time as real accounts,
// so response timing does not reveal which emails are registered.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("sismulnet-timing-equalizer"), 12)

func validDisplayName(name string) bool {
	return name != "" && len([]rune(name)) <= 100 && strings.IndexFunc(name, unicode.IsControl) < 0
}

// CreateUser stores a bcrypt hash, never the password itself.
func (s *Store) CreateUser(ctx context.Context, actorID int64, email, displayName, password, role string) (User, error) {
	email, ok := NormalizeEmail(email)
	displayName = strings.TrimSpace(displayName)
	if !ok || !validDisplayName(displayName) || !ValidPassword(password) || (role != "user" && role != "admin") {
		return User{}, ErrAccount
	}
	hash, err := hashPassword(password)
	if err != nil {
		return User{}, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	u := User{Email: email, DisplayName: displayName, Role: role, Active: true}
	err = tx.QueryRowContext(ctx, `INSERT INTO users(email,display_name,password_hash,role) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING RETURNING id,created_at`, email, displayName, hash, role).Scan(&u.ID, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrDuplicateEmail
	}
	if err != nil {
		return User{}, err
	}
	if err = audit(ctx, tx, actorID, 0, "user_created", email, role); err != nil {
		return User{}, err
	}
	return u, tx.Commit()
}

// BootstrapAdmin gives the version 1 operator (owner of existing devices) a login.
// If that account was already claimed, a separate admin is created instead.
func (s *Store) BootstrapAdmin(ctx context.Context, email, displayName, password string) (User, error) {
	email, ok := NormalizeEmail(email)
	if !ok || !validDisplayName(displayName) || !ValidPassword(password) {
		return User{}, ErrAccount
	}
	hash, err := hashPassword(password)
	if err != nil {
		return User{}, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	u := User{Email: email, DisplayName: displayName, Role: "admin", Active: true}
	err = tx.QueryRowContext(ctx, `UPDATE users SET email=$1,display_name=$2,password_hash=$3,role='admin',active=true
		WHERE id=1 AND email IS NULL AND password_hash IS NULL RETURNING id`, email, displayName, hash).Scan(&u.ID)
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, `INSERT INTO users(email,display_name,password_hash,role) VALUES($1,$2,$3,'admin') ON CONFLICT DO NOTHING RETURNING id`, email, displayName, hash).Scan(&u.ID)
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrDuplicateEmail
		}
	}
	if err != nil {
		return User{}, err
	}
	if err = audit(ctx, tx, u.ID, 0, "admin_bootstrap", email, "command line"); err != nil {
		return User{}, err
	}
	return u, tx.Commit()
}

// Authenticate checks the password with bcrypt and refuses deactivated accounts.
func (s *Store) Authenticate(ctx context.Context, email, password string) (User, error) {
	email, _ = NormalizeEmail(email)
	var u User
	var hash sql.NullString
	err := s.DB.QueryRowContext(ctx, `SELECT id,email,display_name,role,active,password_hash FROM users WHERE lower(email)=$1`, email).
		Scan(&u.ID, &u.Email, &u.DisplayName, &u.Role, &u.Active, &hash)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !hash.Valid {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return User{}, ErrCredentials
	}
	if err != nil {
		return User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash.String), []byte(password)) != nil || !u.Active {
		return User{}, ErrCredentials
	}
	return u, nil
}

// ChangePassword requires the current password and ends the user's other sessions.
func (s *Store) ChangePassword(ctx context.Context, userID int64, current, next string, keepToken []byte) error {
	var email string
	if err := s.DB.QueryRowContext(ctx, `SELECT email FROM users WHERE id=$1`, userID).Scan(&email); err != nil {
		return err
	}
	if _, err := s.Authenticate(ctx, email, current); err != nil {
		return ErrCredentials
	}
	if !ValidPassword(next) {
		return ErrAccount
	}
	hash, err := hashPassword(next)
	if err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `UPDATE users SET password_hash=$2 WHERE id=$1`, userID, hash); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id=$1 AND token_hash<>$2`, userID, tokenHash(keepToken)); err != nil {
		return err
	}
	if err = audit(ctx, tx, userID, 0, "password_changed", email, ""); err != nil {
		return err
	}
	return tx.Commit()
}

// ResetPassword is the command-line recovery path: no current password is needed,
// so it is not exposed over HTTP. Every session of the account is ended.
func (s *Store) ResetPassword(ctx context.Context, email, password string) error {
	email, ok := NormalizeEmail(email)
	if !ok || !ValidPassword(password) {
		return ErrAccount
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `UPDATE users SET password_hash=$2 WHERE lower(email)=$1 RETURNING id`, email, hash).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAccount
	}
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id=$1`, id); err != nil {
		return err
	}
	if err = audit(ctx, tx, id, 0, "password_reset", email, "command line"); err != nil {
		return err
	}
	return tx.Commit()
}

func tokenHash(token []byte) []byte {
	sum := sha256.Sum256(token)
	return sum[:]
}

// CreateSession stores only a SHA-256 of the cookie token, so a database leak
// does not reveal usable session cookies.
func (s *Store) CreateSession(ctx context.Context, userID int64, token []byte, csrf string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at < now()`); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO sessions(token_hash,user_id,csrf,expires_at) VALUES($1,$2,$3,$4)`, tokenHash(token), userID, csrf, time.Now().Add(SessionLifetime)); err != nil {
		return err
	}
	if err = audit(ctx, tx, userID, 0, "login", "", ""); err != nil {
		return err
	}
	return tx.Commit()
}

// SessionByToken returns sql.ErrNoRows for unknown, expired or deactivated sessions.
func (s *Store) SessionByToken(ctx context.Context, token []byte) (Session, error) {
	var session Session
	u := &session.User
	err := s.DB.QueryRowContext(ctx, `SELECT u.id,u.email,u.display_name,u.role,u.active,s.csrf,s.expires_at FROM sessions s JOIN users u ON u.id=s.user_id
		WHERE s.token_hash=$1 AND s.expires_at>now() AND u.active`, tokenHash(token)).
		Scan(&u.ID, &u.Email, &u.DisplayName, &u.Role, &u.Active, &session.CSRF, &session.ExpiresAt)
	return session, err
}

func (s *Store) DeleteSession(ctx context.Context, token []byte, userID int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash=$1`, tokenHash(token)); err != nil {
		return err
	}
	if err = audit(ctx, tx, userID, 0, "logout", "", ""); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Users(ctx context.Context) ([]User, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT u.id,coalesce(u.email,''),u.display_name,u.role,u.active,u.created_at,
		(SELECT count(*) FROM devices d JOIN peers p ON p.device_id=d.id WHERE d.owner_id=u.id AND p.state<>'revoked')
		FROM users u ORDER BY u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []User{}
	for rows.Next() {
		var u User
		if err = rows.Scan(&u.ID, &u.Email, &u.DisplayName, &u.Role, &u.Active, &u.CreatedAt, &u.Devices); err != nil {
			return nil, err
		}
		result = append(result, u)
	}
	return result, rows.Err()
}

// SetUserActive keeps account history. Deactivation ends sessions and moves the
// user's live peers to revoking; the reconcilers then remove them from the nodes.
// It returns the nodes whose reconcilers should be woken.
func (s *Store) SetUserActive(ctx context.Context, actorID, userID int64, active bool) ([]string, error) {
	if actorID == userID && !active {
		return nil, ErrAccount
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var email string
	err = tx.QueryRowContext(ctx, `UPDATE users SET active=$2,deactivated_at=CASE WHEN $2 THEN NULL ELSE now() END WHERE id=$1 RETURNING coalesce(email,display_name)`, userID, active).Scan(&email)
	if err != nil {
		return nil, err
	}
	event := "user_reactivated"
	nodes := []string{}
	if !active {
		event = "user_deactivated"
		if _, err = tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id=$1`, userID); err != nil {
			return nil, err
		}
		rows, err := tx.QueryContext(ctx, `UPDATE peers p SET state='revoking',last_error='' FROM devices d
			WHERE d.id=p.device_id AND d.owner_id=$1 AND p.state IN ('pending','active') RETURNING p.device_id,p.node_id`, userID)
		if err != nil {
			return nil, err
		}
		type revoked struct {
			device int64
			node   string
		}
		changed := []revoked{}
		for rows.Next() {
			var r revoked
			if err = rows.Scan(&r.device, &r.node); err != nil {
				rows.Close()
				return nil, err
			}
			changed = append(changed, r)
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return nil, err
		}
		for _, r := range changed {
			if err = audit(ctx, tx, actorID, r.device, "revoking", r.node, "account deactivated"); err != nil {
				return nil, err
			}
			nodes = append(nodes, r.node)
		}
	}
	if err = audit(ctx, tx, actorID, 0, event, email, ""); err != nil {
		return nil, err
	}
	return nodes, tx.Commit()
}

// AuditEntry is one administrator-visible event. It never contains keys or configs.
type AuditEntry struct {
	ID         int64
	Actor      string
	DeviceID   sql.NullInt64
	DeviceName string
	Event      string
	Target     string
	Detail     string
	CreatedAt  time.Time
}

func (s *Store) AuditLog(ctx context.Context, limit int) ([]AuditEntry, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT a.id,coalesce(u.email,u.display_name,'reconciler'),a.device_id,coalesce(d.name,''),a.event,a.target,a.detail,a.created_at
		FROM audit_log a LEFT JOIN users u ON u.id=a.actor_id LEFT JOIN devices d ON d.id=a.device_id ORDER BY a.id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []AuditEntry{}
	for rows.Next() {
		var e AuditEntry
		if err = rows.Scan(&e.ID, &e.Actor, &e.DeviceID, &e.DeviceName, &e.Event, &e.Target, &e.Detail, &e.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

// RecordEvent stores an audit event outside another transaction (e.g. failed login).
func (s *Store) RecordEvent(ctx context.Context, actorID int64, event, target, detail string) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO audit_log(actor_id,event,target,detail) VALUES(nullif($1,0),$2,$3,$4)`, actorID, event, target, detail)
	return err
}

// audit records a change in the caller's transaction; 0 means "no actor/device".
func audit(ctx context.Context, tx *sql.Tx, actorID, deviceID int64, event, target, detail string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO audit_log(actor_id,device_id,event,target,detail) VALUES(nullif($1,0),nullif($2,0),$3,$4,$5)`, actorID, deviceID, event, target, detail)
	return err
}
