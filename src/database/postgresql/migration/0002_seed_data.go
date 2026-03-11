package migration

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

var seedDataMigration = &Migration{
	Number: 2,
	Name:   "seed initial data (customers, points, exchange rates)",
	Forwards: func(pool *pgxpool.Pool) error {
		ctx := context.Background()

		// Insert customers
		customersSQL := `
			INSERT INTO customers (customer_id, name, email, phone)
			VALUES 
				('CUST001', 'John Doe', 'john.doe@example.com', '0812345678'),
				('CUST002', 'Jane Smith', 'jane.smith@example.com', '0823456789')
			ON CONFLICT (customer_id) DO NOTHING;
		`
		_, err := pool.Exec(ctx, customersSQL)
		if err != nil {
			return errors.Wrap(err, "unable to insert customers")
		}

		// Insert point types: spades, heart, club
		pointsSQL := `
			INSERT INTO points (point_type, description)
			VALUES 
				('spades', 'Spades points - highest tier'),
				('heart', 'Heart points - middle tier'),
				('club', 'Club points - lowest tier')
			ON CONFLICT (point_type) DO NOTHING;
		`
		_, err = pool.Exec(ctx, pointsSQL)
		if err != nil {
			return errors.Wrap(err, "unable to insert points")
		}

		// Insert exchange rates: spades > heart > club
		// Exchange rates: 1 spades = 2 heart, 1 heart = 2 club
		// So: 1 spades = 4 club

		// spades -> heart: 1 spades = 2 heart
		exchangeRateSpadesToHeartSQL := `
			INSERT INTO exchange_rates (from_point_id, to_point_id, rate)
			SELECT 
				spades.id,
				heart.id,
				2.0
			FROM points spades, points heart
			WHERE spades.point_type = 'spades' AND spades.deleted_at IS NULL
			AND heart.point_type = 'heart' AND heart.deleted_at IS NULL
			AND NOT EXISTS (
				SELECT 1 FROM exchange_rates 
				WHERE from_point_id = spades.id
				AND to_point_id = heart.id
				AND deleted_at IS NULL
			)
		`
		_, err = pool.Exec(ctx, exchangeRateSpadesToHeartSQL)
		if err != nil {
			return errors.Wrap(err, "unable to insert exchange rate spades to heart")
		}

		// heart -> club: 1 heart = 2 club
		exchangeRateHeartToClubSQL := `
			INSERT INTO exchange_rates (from_point_id, to_point_id, rate)
			SELECT 
				heart.id,
				club.id,
				2.0
			FROM points heart, points club
			WHERE heart.point_type = 'heart' AND heart.deleted_at IS NULL
			AND club.point_type = 'club' AND club.deleted_at IS NULL
			AND NOT EXISTS (
				SELECT 1 FROM exchange_rates 
				WHERE from_point_id = heart.id
				AND to_point_id = club.id
				AND deleted_at IS NULL
			)
		`
		_, err = pool.Exec(ctx, exchangeRateHeartToClubSQL)
		if err != nil {
			return errors.Wrap(err, "unable to insert exchange rate heart to club")
		}

		// spades -> club: 1 spades = 4 club (direct conversion)
		exchangeRateSpadesToClubSQL := `
			INSERT INTO exchange_rates (from_point_id, to_point_id, rate)
			SELECT 
				spades.id,
				club.id,
				4.0
			FROM points spades, points club
			WHERE spades.point_type = 'spades' AND spades.deleted_at IS NULL
			AND club.point_type = 'club' AND club.deleted_at IS NULL
			AND NOT EXISTS (
				SELECT 1 FROM exchange_rates 
				WHERE from_point_id = spades.id
				AND to_point_id = club.id
				AND deleted_at IS NULL
			)
		`
		_, err = pool.Exec(ctx, exchangeRateSpadesToClubSQL)
		if err != nil {
			return errors.Wrap(err, "unable to insert exchange rate spades to club")
		}

		return nil
	},
}

func init() {
	Migrations = append(Migrations, seedDataMigration)
}
