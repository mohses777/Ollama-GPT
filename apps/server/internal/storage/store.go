package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("not found")

const (
	StatusGenerating  = "generating"
	StatusComplete    = "complete"
	StatusStopped     = "stopped"
	StatusInterrupted = "interrupted"
	StatusError       = "error"
)

type Conversation struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
	Preview   string `json:"preview,omitempty"`
	Status    string `json:"status,omitempty"`
}

type Message struct {
	ID             int64        `json:"id"`
	ConversationID int64        `json:"conversation_id"`
	Role           string       `json:"role"`
	Content        string       `json:"content"`
	Thinking       string       `json:"thinking,omitempty"`
	ThinkingMs     int64        `json:"thinking_ms,omitempty"`
	Sources        []Source     `json:"sources,omitempty"`
	Attachments    []Attachment `json:"attachments,omitempty"`
	Status         string       `json:"status"`
	Model          string       `json:"model,omitempty"`
	CreatedAt      int64        `json:"created_at"`
}

var migrations = []string{
	`CREATE TABLE conversations (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		title      TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	);
	CREATE TABLE messages (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		conversation_id INTEGER NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
		role            TEXT NOT NULL CHECK (role IN ('user', 'assistant')),
		content         TEXT NOT NULL,
		status          TEXT NOT NULL,
		model           TEXT NOT NULL DEFAULT '',
		created_at      INTEGER NOT NULL
	);
	CREATE INDEX messages_by_conversation ON messages(conversation_id, id);`,
	`CREATE TABLE settings (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);`,
	`ALTER TABLE messages ADD COLUMN thinking TEXT NOT NULL DEFAULT '';
	ALTER TABLE messages ADD COLUMN thinking_ms INTEGER NOT NULL DEFAULT 0;`,
	`CREATE TABLE attachments (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		conversation_id INTEGER REFERENCES conversations(id) ON DELETE CASCADE,
		message_id      INTEGER REFERENCES messages(id) ON DELETE CASCADE,
		name            TEXT NOT NULL,
		kind            TEXT NOT NULL,
		size            INTEGER NOT NULL,
		pages           INTEGER NOT NULL DEFAULT 0,
		status          TEXT NOT NULL,
		error           TEXT NOT NULL DEFAULT '',
		created_at      INTEGER NOT NULL
	);
	CREATE TABLE chunks (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		attachment_id INTEGER NOT NULL REFERENCES attachments(id) ON DELETE CASCADE,
		page          INTEGER NOT NULL,
		ord           INTEGER NOT NULL,
		text          TEXT NOT NULL,
		embedding     BLOB
	);
	CREATE INDEX chunks_by_attachment ON chunks(attachment_id, ord);
	ALTER TABLE messages ADD COLUMN sources TEXT NOT NULL DEFAULT '';`,
}

type Store struct{ db *sql.DB }

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "workspace.db")+
		"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=secure_delete(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("prepare database: %w", err)
	}

	if _, err := db.Exec(`UPDATE messages SET status = ? WHERE status = ?`,
		StatusInterrupted, StatusGenerating); err != nil {
		db.Close()
		return nil, err
	}
	if err := s.DropUnsentAttachments(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	var version int
	if err := s.db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	if version > len(migrations) {
		return fmt.Errorf("database version %d is newer than this app supports", version)
	}
	for ; version < len(migrations); version++ {
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err = tx.Exec(migrations[version]); err == nil {
			_, err = tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, version+1))
		}
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", version+1, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func now() int64 { return time.Now().UnixMilli() }

func (s *Store) CreateConversation(ctx context.Context, title string) (Conversation, error) {
	c := Conversation{Title: title, CreatedAt: now()}
	c.UpdatedAt = c.CreatedAt
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO conversations(title, created_at, updated_at) VALUES (?, ?, ?)`,
		c.Title, c.CreatedAt, c.UpdatedAt)
	if err != nil {
		return c, err
	}
	c.ID, err = res.LastInsertId()
	return c, err
}

func (s *Store) Conversations(ctx context.Context) ([]Conversation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, c.title, c.created_at, c.updated_at,
		COALESCE(NULLIF((SELECT substr(content, 1, 200) FROM messages
			WHERE conversation_id = c.id AND role = 'assistant' ORDER BY id DESC LIMIT 1), ''),
			(SELECT substr(content, 1, 200) FROM messages
			WHERE conversation_id = c.id AND role = 'user' ORDER BY id DESC LIMIT 1), ''),
		COALESCE((SELECT status FROM messages
			WHERE conversation_id = c.id AND role = 'assistant' ORDER BY id DESC LIMIT 1), '')
		FROM conversations c ORDER BY c.updated_at DESC, c.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Conversation{}
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt, &c.Preview, &c.Status); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (s *Store) Conversation(ctx context.Context, id int64) (Conversation, error) {
	c := Conversation{ID: id}
	err := s.db.QueryRowContext(ctx, `SELECT title, created_at, updated_at
		FROM conversations WHERE id = ?`, id).Scan(&c.Title, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return c, err
}

func (s *Store) RenameConversation(ctx context.Context, id int64, title string) error {
	return affected(s.db.ExecContext(ctx, `UPDATE conversations SET title = ? WHERE id = ?`, title, id))
}

func (s *Store) DeleteConversation(ctx context.Context, id int64) error {
	return affected(s.db.ExecContext(ctx, `DELETE FROM conversations WHERE id = ?`, id))
}

func (s *Store) Messages(ctx context.Context, conversationID int64) ([]Message, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, conversation_id, role, content, thinking, thinking_ms, sources, status, model, created_at
		FROM messages WHERE conversation_id = ? ORDER BY id`, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Message{}
	for rows.Next() {
		var m Message
		var sources string
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.Thinking, &m.ThinkingMs, &sources, &m.Status, &m.Model, &m.CreatedAt); err != nil {
			return nil, err
		}
		m.Sources = parseSources(sources)
		list = append(list, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	attached, err := s.attachmentsByMessage(ctx, conversationID)
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].Attachments = attached[list[i].ID]
	}
	return list, nil
}

func (s *Store) AddTurn(ctx context.Context, conversationID int64, content, model, title string) (user, answer Message, err error) {
	t := now()
	user = Message{ConversationID: conversationID, Role: "user", Content: content, Status: StatusComplete, CreatedAt: t}
	answer = Message{ConversationID: conversationID, Role: "assistant", Status: StatusGenerating, Model: model, CreatedAt: t}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return user, answer, err
	}
	defer tx.Rollback()
	if err = affected(tx.ExecContext(ctx, `UPDATE conversations
		SET updated_at = ?, title = CASE WHEN ? = '' THEN title ELSE ? END WHERE id = ?`,
		t, title, title, conversationID)); err != nil {
		return user, answer, err
	}
	for _, m := range []*Message{&user, &answer} {
		res, err := tx.ExecContext(ctx, `INSERT INTO messages(conversation_id, role, content, status, model, created_at)
			VALUES (?, ?, ?, ?, ?, ?)`, m.ConversationID, m.Role, m.Content, m.Status, m.Model, m.CreatedAt)
		if err != nil {
			return user, answer, err
		}
		if m.ID, err = res.LastInsertId(); err != nil {
			return user, answer, err
		}
	}
	return user, answer, tx.Commit()
}

func (s *Store) FinishMessage(ctx context.Context, id int64, content, thinking string, thinkingMs int64, status string) error {
	return affected(s.db.ExecContext(ctx,
		`UPDATE messages SET content = ?, thinking = ?, thinking_ms = ?, status = ? WHERE id = ?`,
		content, thinking, thinkingMs, status, id))
}

func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		err = ErrNotFound
	}
	return err
}

type Stats struct {
	Conversations int `json:"conversations"`
	Messages      int `json:"messages"`
}

func (s *Store) Stats(ctx context.Context) (Stats, error) {
	var st Stats
	err := s.db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM conversations), (SELECT COUNT(*) FROM messages)`).
		Scan(&st.Conversations, &st.Messages)
	return st, err
}

func (s *Store) Setting(ctx context.Context, key string) (string, error) {
	var value string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return value, err
}

func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO settings(key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

func (s *Store) DeleteAllConversations(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM conversations`); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM attachments`); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sqlite_sequence WHERE name IN ('conversations', 'messages')`); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `VACUUM`); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	return err
}
