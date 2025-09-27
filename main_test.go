package main

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	_ "modernc.org/sqlite"
)

func setupDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Не удалось открыть БД: %v", err)
	}

	_, err = db.Exec(`
		CREATE TABLE clients (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			fio TEXT NOT NULL,
			login TEXT NOT NULL,
			birthday TEXT,
			email TEXT
		);
	`)
	if err != nil {
		t.Fatalf("Не удалось создать таблицу: %v", err)
	}

	return db
}

func Test_SelectClient_WhenOk(t *testing.T) {
	db := setupDB(t)
	defer db.Close()

	cl := Client{
		FIO:      "Иван Иванов",
		Login:    "ivan",
		Birthday: "19900101",
		Email:    "ivan@example.com",
	}
	id, err := insertClient(db, cl)
	assert.NoError(t, err)
	assert.Equal(t, 1, id)

	clientID := 1

	client, err := selectClient(db, clientID)
	assert.NoError(t, err)

	assert.Equal(t, clientID, client.ID)
	assert.NotEmpty(t, client.FIO)
	assert.NotEmpty(t, client.Login)
	assert.NotEmpty(t, client.Birthday)
	assert.NotEmpty(t, client.Email)
}

func Test_SelectClient_WhenNoClient(t *testing.T) {
	db := setupDB(t)
	defer db.Close()

	clientID := -1

	client, err := selectClient(db, clientID)
	assert.Error(t, err)
	assert.Equal(t, sql.ErrNoRows, err)

	assert.Equal(t, Client{}, client)
}

func Test_InsertClient_ThenSelectAndCheck(t *testing.T) {
	db := setupDB(t)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := insertClient(db, cl)
	assert.NoError(t, err)
	assert.Greater(t, id, 0)

	cl.ID = int(id)

	saved, err := selectClient(db, id)
	assert.NoError(t, err)

	assert.Equal(t, cl.ID, saved.ID)
	assert.Equal(t, cl.FIO, saved.FIO)
	assert.Equal(t, cl.Login, saved.Login)
	assert.Equal(t, cl.Birthday, saved.Birthday)
	assert.Equal(t, cl.Email, saved.Email)
}

func Test_InsertClient_DeleteClient_ThenCheck(t *testing.T) {
	db := setupDB(t)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := insertClient(db, cl)
	assert.NoError(t, err)
	assert.Greater(t, id, 0)

	_, err = selectClient(db, id)
	assert.NoError(t, err)

	err = deleteClient(db, id)
	assert.NoError(t, err)

	_, err = selectClient(db, id)
	assert.Error(t, err)
	assert.Equal(t, sql.ErrNoRows, err)
}
