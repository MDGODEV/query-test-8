package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type Client struct {
	ID       int
	FIO      string
	Login    string
	Birthday string
	Email    string
}

type ClientStore struct {
	db *sql.DB
}

func NewClientStore(db *sql.DB) ClientStore {
	return ClientStore{db: db}
}

func main() {
	db, err := sql.Open("sqlite", "demo.db")
	if err != nil {
		fmt.Println("Ошибка подключения к БД:", err)
		return
	}
	defer db.Close()

	store := NewClientStore(db)

	newClient := Client{
		FIO:      "Иванов Иван Иванович",
		Login:    "ivanov",
		Birthday: "19900101",
		Email:    "ivanov@mail.ru",
	}

	id, err := store.Insert(newClient)
	if err != nil {
		fmt.Println("Ошибка добавления:", err)
		return
	}
	fmt.Printf("Добавлен клиент с ID: %d\n", id)

	client, err := store.Select(id)
	if err != nil {
		fmt.Println("Ошибка получения:", err)
		return
	}
	fmt.Printf("Найден клиент: ID=%d, FIO=%s, Login=%s\n", client.ID, client.FIO, client.Login)

	err = store.Delete(id)
	if err != nil {
		fmt.Println("Ошибка удаления:", err)
		return
	}
	fmt.Println("Клиент удалён")

}

func (s ClientStore) Select(id int) (Client, error) {
	cl := Client{}

	row := s.db.QueryRow("SELECT id, fio, login, birthday, email FROM clients WHERE id = :id", sql.Named("id", id))
	err := row.Scan(&cl.ID, &cl.FIO, &cl.Login, &cl.Birthday, &cl.Email)
	if err != nil {
		return cl, err
	}

	return cl, nil
}

func (s ClientStore) Insert(c Client) (int, error) {
	res, err := s.db.Exec("INSERT INTO clients (fio, login, birthday, email) VALUES (:fio, :login, :birthday, :email)",
		sql.Named("fio", c.FIO),
		sql.Named("login", c.Login),
		sql.Named("birthday", c.Birthday),
		sql.Named("email", c.Email))
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

func (s ClientStore) Delete(id int) error {
	_, err := s.db.Exec("DELETE FROM clients WHERE id = :id", sql.Named("id", id))
	return err
}
