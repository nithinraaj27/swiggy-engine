package dispatch

import (
	"database/sql"
	"errors"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) saveOrder(restaurant, item string) (Order, error) {
	query := `INSERT INTO orders (restaurant, item, status)
				VALUES ($1, $2, 'PENDING')
				RETURNING id, status, driver_id, ordered_at;`

	var o Order
	o.Restaurant = restaurant
	o.Item = item

	var driver sql.NullInt64
	if err := r.db.QueryRow(query, restaurant, item).Scan(&o.Id, &o.Status, &driver, &o.OrderedAt); err != nil {
		return Order{}, err
	}
	if driver.Valid {
		v := int(driver.Int64)
		o.DriverID = &v
	} else {
		o.DriverID = nil
	}

	return o, nil
}

func (r *Repository) AssignDriver(orderID, driverID int) (Order, error) {

	query := `UPDATE orders SET status = 'DISPATCHED', driver_id=$1 
				WHERE id = $2 RETURNING 
				id, restaurant, item, status, driver_id, ordered_at;`

	var o Order
	var driver sql.NullInt64
	err := r.db.QueryRow(query, driverID, orderID).Scan(&o.Id, &o.Restaurant, &o.Item, &o.Status, &driver, &o.OrderedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Order{}, errors.New("Order Not found in database")
		}
		return Order{}, err
	}

	if driver.Valid {
		v := int(driver.Int64)
		o.DriverID = &v
	} else {
		o.DriverID = nil
	}

	return o, nil
}

func (r *Repository) fetchAll() ([]Order, error) {

	query := `SELECT id, restaurant, item, status, driver_id, ordered_at FROM orders ORDER BY id DESC;`

	rows, err := r.db.Query(query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var list []Order

	for rows.Next() {
		var o Order
		var driver sql.NullInt64
		err := rows.Scan(&o.Id, &o.Restaurant, &o.Item, &o.Status, &driver, &o.OrderedAt)
		if err != nil {
			return nil, err
		}
		if driver.Valid {
			v := int(driver.Int64)
			o.DriverID = &v
		} else {
			o.DriverID = nil
		}
		list = append(list, o)
	}

	return list, nil
}
