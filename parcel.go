package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
	add, err := s.db.Exec("INSERT INTO parcel (client, status, address, created_at) VALUES (:client, :status, :address, :created_at)",
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt))
	if err != nil {
		return 0, fmt.Errorf("error adding row to table %w", err)
	}
	// верните идентификатор последней добавленной записи
	id, err := add.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error returning identifier%w", err)
	}
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	row := s.db.QueryRow("SELECT number, client, status, address, created_at FROM parcel WHERE number = :number", sql.Named("number", number))
	// заполните объект Parcel данными из таблицы
	p := Parcel{}
	err := row.Scan(&p.Number,
		&p.Client,
		&p.Status,
		&p.Address,
		&p.CreatedAt)
	switch {
	case err == sql.ErrNoRows:
		return Parcel{}, fmt.Errorf("parcel not found")
	case err != nil:
		return Parcel{}, fmt.Errorf("error reading by number: %w", err)
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	r, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = :client", sql.Named("client", client))
	if err != nil {
		return []Parcel{}, fmt.Errorf("error reading by client: %w", err)
	}
	// заполните срез Parcel данными из таблицы
	var res []Parcel
	p := Parcel{}
	for r.Next() {
		err := r.Scan(&p.Number,
			&p.Client,
			&p.Status,
			&p.Address,
			&p.CreatedAt)
		if err != nil {
			return []Parcel{}, fmt.Errorf("client scanning error: %w", err)
		}
		res = append(res, p)
	}
	err = r.Err()
	if err != nil {
		return []Parcel{}, fmt.Errorf("cursor error: %w", err)
	}
	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	_, err := s.db.Exec("UPDATE parcel SET status = :status WHERE number = :number",
		sql.Named("status", status),
		sql.Named("number", number))
	if err != nil {
		return fmt.Errorf("status update error: %w", err)
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	status := "registered"
	_, err := s.db.Exec("UPDATE parcel SET address = :address WHERE number = :number AND status = :status",
		sql.Named("address", address),
		sql.Named("number", number),
		sql.Named("status", status))
	if err != nil {
		return fmt.Errorf("address change error: %w", err)
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	status := "registered"
	_, err := s.db.Exec("DELETE FROM parcel WHERE number = :number AND status = :status",
		sql.Named("number", number),
		sql.Named("status", status))
	if err != nil {
		return fmt.Errorf("error deleting by number %w", err)
	}
	return nil
}
