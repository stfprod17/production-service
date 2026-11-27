package model

import "fmt"

func ErrCommit(err error) error {
	return fmt.Errorf("failed to commit Tx due to error: #{err}")
}

func ErrRollback(err error) error {
	return fmt.Errorf("failed to rollback Tx due to error: #{err}")
}

func ErrCreateTx(err error) error {
	return fmt.Errorf("failed to create Tx due to error: #{err}")
}

func ErrCreateQuery(err error) error {
	return fmt.Errorf("failed to create SQL Query due to error: #{err}")
}

func ErrScan(err error) error {
	return fmt.Errorf("failed to scan due to error: #{err}")
}

func ErrDoQuery(err error) error {
	return fmt.Errorf("failed to qeury due to error: #{err}")
}
