package main

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	_ "modernc.org/sqlite"
)

func Test_SelectClient_WhenOk(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	store := NewClientStore(db)

	clientID := 1

	client, err := store.Select(clientID)
	if err != nil {
		t.Fatal("Ошибка при поиске клиента:", err)
	}

	assert.Equal(t, clientID, client.ID)
	assert.NotEmpty(t, client.FIO)
	assert.NotEmpty(t, client.Login)
	assert.NotEmpty(t, client.Birthday)
	assert.NotEmpty(t, client.Email)
}

func Test_SelectClient_WhenNoClient(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	store := NewClientStore(db) // ← создаём хранилище

	clientID := -1

	client, err := store.Select(clientID) // ← вызываем Select

	assert.Error(t, err)
	assert.ErrorIs(t, err, sql.ErrNoRows)

	assert.Equal(t, 0, client.ID)
	assert.Empty(t, client.FIO)
	assert.Empty(t, client.Login)
	assert.Empty(t, client.Birthday)
	assert.Empty(t, client.Email)
}

func Test_InsertClient_ThenSelectAndCheck(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	store := NewClientStore(db) // ← создаём хранилище

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := store.Insert(cl) // ← вызываем Insert
	assert.NoError(t, err)
	assert.NotZero(t, id)

	cl.ID = id

	clientFromDB, err := store.Select(id) // ← вызываем Select
	assert.NoError(t, err)

	assert.Equal(t, cl.ID, clientFromDB.ID)
	assert.Equal(t, cl.FIO, clientFromDB.FIO)
	assert.Equal(t, cl.Login, clientFromDB.Login)
	assert.Equal(t, cl.Birthday, clientFromDB.Birthday)
	assert.Equal(t, cl.Email, clientFromDB.Email)
}
func Test_InsertClient_DeleteClient_ThenCheck(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	store := NewClientStore(db) // ← создаём хранилище

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := store.Insert(cl) // ← Insert
	assert.NoError(t, err)
	assert.NotZero(t, id)

	_, err = store.Select(id) // ← Select
	assert.NoError(t, err)

	err = store.Delete(id) // ← Delete
	assert.NoError(t, err)

	_, err = store.Select(id) // ← Select
	assert.Error(t, err)
	assert.ErrorIs(t, err, sql.ErrNoRows)
}
