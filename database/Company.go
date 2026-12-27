package database

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CompanyDAO struct {
	pool *pgxpool.Pool
}

func NewCompanyDAO(pool *pgxpool.Pool) *CompanyDAO {
	return &CompanyDAO{pool: pool}
}
func (dao *CompanyDAO) InsertNewEmployee(name string, pos string, ctx context.Context) (*TypeEmployee, error) {
	sqlQuery := `INSERT INTO Employees (FullName, Position) VALUES ($1, $2) RETURNING ID,FullName,Position`
	row := dao.pool.QueryRow(ctx, sqlQuery, name, pos)
	var employee TypeEmployee
	if err := row.Scan(&employee.ID, &employee.FullName, &employee.Position); err != nil {
		return nil, err
	}
	return &employee, nil

}
func (dao *CompanyDAO) GetAllEmployees(ctx context.Context) ([]TypeEmployee, error) {
	sqlQuery := `SELECT ID,FullName,Position FROM Employees`
	rows, err := dao.pool.Query(ctx, sqlQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	employees := make([]TypeEmployee, 0)
	for rows.Next() {
		var emlpoyee TypeEmployee
		if err := rows.Scan(&emlpoyee.ID, &emlpoyee.FullName, &emlpoyee.Position); err != nil {
			return nil, err
		}
		employees = append(employees, emlpoyee)
	}
	return employees, nil
}
func (dao *CompanyDAO) DeleteEmployee(ctx context.Context, id int) error {
	sqlQuery := `DELETE FROM Employees WHERE ID=ANY($1)`
	_, err := dao.pool.Exec(ctx, sqlQuery, id)
	if err != nil {
		return err
	}
	return nil
}
