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
	res, err := s.db.Exec("INSERT INTO parcel (client, status, address, created_at) VALUES (:client, :status, :address, :created_at)",
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt))
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	rows := s.db.QueryRow(`SELECT number, client, status, address, created_at 
						FROM parcel WHERE number = :number`, sql.Named("number", number))
	p := Parcel{}
	err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return Parcel{}, err
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {

	rows, err := s.db.Query(`SELECT number, client, status, address, created_at
						FROM parcel WHERE client = :client`, sql.Named("client", client))
	if err != nil {
		return []Parcel{}, err
	}
	defer rows.Close()

	var res []Parcel
	for rows.Next() {
		data := Parcel{}
		err := rows.Scan(&data.Number, &data.Client, &data.Status, &data.Address, &data.CreatedAt)
		if err != nil {
			return []Parcel{}, err
		}
		res = append(res, data)
	}
	if err := rows.Err(); err != nil {
		return []Parcel{}, err
	}
	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	_, err := s.db.Exec(`UPDATE parcel SET status = :status WHERE number = :number`,
		sql.Named("status", status),
		sql.Named("number", number))
	if err != nil {
		return err
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {

	var stat string
	row := s.db.QueryRow("SELECT status FROM parcel WHERE number = :number", sql.Named("number", number))
	err := row.Scan(&stat)
	if err != nil {
		return err
	}

	if stat != "registered" {
		return fmt.Errorf("cannot update address: current status is %q, required \"registered\"", stat)
	}
	_, err = s.db.Exec(`UPDATE parcel SET address = :address WHERE number = :number`,
		sql.Named("address", address),
		sql.Named("number", number))
	if err != nil {
		return err
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {
	var stat string
	row := s.db.QueryRow("SELECT status FROM parcel WHERE number = :number", sql.Named("number", number))
	err := row.Scan(&stat)
	if err != nil {
		return err
	}
	if stat != "registered" {
		return fmt.Errorf("cannot delete: current status is %q, required \"registered\"", stat)
	}
	_, err = s.db.Exec(`DELETE FROM parcel WHERE number = :number`, sql.Named("number", number))
	if err != nil {
		return err
	}
	return nil
}
