package storage

import (
	"context"
	"errors"
	"testing"
)

func TestConversationLifecycle(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.CreateConversation(ctx, "New chat")
	if err != nil {
		t.Fatal(err)
	}
	user, answer, err := s.AddTurn(ctx, c.ID, "hello", "m", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.FinishMessage(ctx, answer.ID, "hi there", "", 0, StatusComplete); err != nil {
		t.Fatal(err)
	}

	if _, _, err := s.AddTurn(ctx, c.ID, "again", "m", ""); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	msgs, err := s.Messages(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 4 || msgs[0].ID != user.ID || msgs[1].Content != "hi there" {
		t.Fatalf("messages not kept: %+v", msgs)
	}
	if msgs[3].Status != StatusInterrupted {
		t.Fatalf("unfinished answer status = %q", msgs[3].Status)
	}
	got, _ := s.Conversation(ctx, c.ID)
	if got.Title != "hello" {
		t.Fatalf("title = %q", got.Title)
	}

	if err := s.RenameConversation(ctx, c.ID, "Renamed"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteConversation(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Conversation(ctx, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	if msgs, _ := s.Messages(ctx, c.ID); len(msgs) != 0 {
		t.Fatal("messages survived deleting their conversation")
	}
	if err := s.DeleteConversation(ctx, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete err = %v", err)
	}
	if _, _, err := s.AddTurn(ctx, c.ID, "x", "m", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("AddTurn on missing conversation: %v", err)
	}
}

func TestNewerDatabaseIsRefused(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`PRAGMA user_version = 99`); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if _, err := Open(dir); err == nil {
		t.Fatal("expected an error for a database from a newer version")
	}
}

func TestConversationListHasPreviewAndStatus(t *testing.T) {
	ctx := context.Background()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	empty, _ := s.CreateConversation(ctx, "Empty")
	asked, _ := s.CreateConversation(ctx, "Asked")
	s.AddTurn(ctx, asked.ID, "the question", "m", "")
	answered, _ := s.CreateConversation(ctx, "Answered")
	_, reply, _ := s.AddTurn(ctx, answered.ID, "another question", "m", "")
	s.FinishMessage(ctx, reply.ID, "the answer", "", 0, StatusComplete)

	list, err := s.Conversations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[int64]Conversation{}
	for _, c := range list {
		got[c.ID] = c
	}
	if c := got[empty.ID]; c.Preview != "" || c.Status != "" {
		t.Errorf("empty conversation: %+v", c)
	}
	if c := got[asked.ID]; c.Preview != "the question" || c.Status != StatusGenerating {
		t.Errorf("unanswered conversation: %+v", c)
	}
	if c := got[answered.ID]; c.Preview != "the answer" || c.Status != StatusComplete {
		t.Errorf("answered conversation: %+v", c)
	}
}

func TestSettingsAndDeleteAll(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	if v, err := s.Setting(ctx, "model"); err != nil || v != "" {
		t.Fatalf("unset setting = %q, %v", v, err)
	}
	for _, v := range []string{"a", "b"} {
		if err := s.SetSetting(ctx, "model", v); err != nil {
			t.Fatal(err)
		}
	}
	if v, _ := s.Setting(ctx, "model"); v != "b" {
		t.Fatalf("setting = %q", v)
	}

	for i := 0; i < 3; i++ {
		c, _ := s.CreateConversation(ctx, "t")
		s.AddTurn(ctx, c.ID, "secret words", "m", "")
	}
	if st, _ := s.Stats(ctx); st.Conversations != 3 || st.Messages != 6 {
		t.Fatalf("stats = %+v", st)
	}
	if err := s.DeleteAllConversations(ctx); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.Stats(ctx); st.Conversations != 0 || st.Messages != 0 {
		t.Fatalf("stats after delete = %+v", st)
	}
	if v, _ := s.Setting(ctx, "model"); v != "b" {
		t.Fatal("deleting conversations removed a setting")
	}
	if c, _ := s.CreateConversation(ctx, "t"); c.ID != 1 {
		t.Fatalf("ids were not reset: %d", c.ID)
	}
}
