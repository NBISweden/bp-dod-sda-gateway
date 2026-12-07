package postgres

import (
	"context"
	"database/sql"
	"errors"
)

const GetOnDemandDatasetFromImageAccessionsHashQuery = "GetOnDemandDatasetFromImageAccessionsHash"

func init() {
	queries[GetOnDemandDatasetFromImageAccessionsHashQuery] = `SELECT accession 
FROM on_demand_dataset  
WHERE image_accessions_hash = $1;`
}

func (db *pgDb) getOnDemandDatasetFromImageAccessionsHash(ctx context.Context, tx *sql.Tx, imageAccessionHash string) (string, error) {
	stmt, err := db.getPreparedStmt(tx, GetOnDemandDatasetFromImageAccessionsHashQuery)
	if err != nil {
		return "", err
	}

	var accession string

	if err := stmt.QueryRowContext(ctx, imageAccessionHash).Scan(&accession); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}

		return "", err
	}

	return accession, nil
}
