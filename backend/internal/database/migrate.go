package database

import (
	"database/sql"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"

	"aeb-project/backend/configs"
)

func RunMigrationsAndSeed(db *sql.DB, cfg *configs.Config) {
	statements := []string{
		// 1. Administrative Staff Accounts
		`CREATE TABLE IF NOT EXISTS users (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			email VARCHAR(191) NOT NULL UNIQUE,
			password_hash VARCHAR(255) NOT NULL,
			full_name VARCHAR(150) NOT NULL,
			role ENUM(
				'MASTER_ADMIN',
				'AED_HANDLER',
				'DEPUTY_REGISTRAR',
				'ASSISTANT_REGISTRAR',
				'BURSAR'
			) NOT NULL,
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			created_by BIGINT UNSIGNED NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			CONSTRAINT fk_users_created_by FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		// 2. Active JWT-Backed User Sessions
		`CREATE TABLE IF NOT EXISTS user_sessions (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			session_token_id VARCHAR(64) NOT NULL UNIQUE,
			user_id BIGINT UNSIGNED NOT NULL,
			ip_address VARCHAR(45) NULL,
			user_agent VARCHAR(255) NULL,
			expires_at TIMESTAMP NOT NULL,
			revoked_at TIMESTAMP NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			INDEX idx_user_sessions_user_id (user_id),
			INDEX idx_user_sessions_expires_at (expires_at),
			CONSTRAINT fk_user_sessions_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		// 3. Annual CBSL AWLR Interest Rates
		`CREATE TABLE IF NOT EXISTS annual_interest_rates (
			rate_year SMALLINT UNSIGNED PRIMARY KEY,
			awlr_rate DECIMAL(6,4) NOT NULL,
			circular_ref VARCHAR(150) NOT NULL,
			effective_from DATE NOT NULL,
			updated_by BIGINT UNSIGNED NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			CONSTRAINT chk_awlr_rate_non_negative CHECK (awlr_rate >= 0),
			CONSTRAINT fk_rates_updated_by FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		// 4. Master Bond Violators Table
		`CREATE TABLE IF NOT EXISTS bond_violators (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			upf_number VARCHAR(30) NOT NULL UNIQUE,
			violator_group ENUM('ACTIVE', 'OLD') NOT NULL DEFAULT 'ACTIVE',
			payment_activity ENUM('ACTIVE_PAYER', 'NON_PAYING') NOT NULL DEFAULT 'NON_PAYING',
			status_code TINYINT UNSIGNED NOT NULL DEFAULT 6,
			action_category VARCHAR(2) NOT NULL DEFAULT '03',

			title VARCHAR(20) NOT NULL,
			initials VARCHAR(50) NOT NULL,
			last_name VARCHAR(120) NOT NULL,
			nic_number VARCHAR(20) NULL,
			permanent_address TEXT NULL,

			designation VARCHAR(120) NOT NULL,
			department VARCHAR(150) NOT NULL,
			faculty VARCHAR(150) NOT NULL,
			first_appointment_date DATE NULL,
			agreement_date DATE NULL,
			bonded_period_start DATE NULL,
			bonded_period_end DATE NULL,
			study_type ENUM('LOCAL', 'FOREIGN') NULL,
			study_country_institute VARCHAR(255) NULL,
			returned_assumed_duty BOOLEAN NULL,

			vop_date DATE NULL,
			nature_of_default TINYINT UNSIGNED NULL,
			initial_bond_value DECIMAL(15,2) NOT NULL DEFAULT 0.00,
			bond_value_effective_date DATE NULL,
			bond_value_adjustment DECIMAL(15,2) NOT NULL DEFAULT 0.00,
			bond_revision_remarks VARCHAR(255) NULL,
			other_dues DECIMAL(15,2) NOT NULL DEFAULT 0.00,

			upf_balance DECIMAL(15,2) NULL,
			upf_balance_as_at_date DATE NULL,
			gratuity_entitlement ENUM('ENTITLED', 'NOT_ENTITLED', 'UNKNOWN') NOT NULL DEFAULT 'UNKNOWN',
			estimated_gratuity_amount DECIMAL(15,2) NOT NULL DEFAULT 0.00,
			other_recovery_consent VARCHAR(150) NULL,

			interest_frozen BOOLEAN NOT NULL DEFAULT FALSE,
			interest_freeze_reason ENUM(
				'NONE',
				'PRIOR_AGREED_PLAN',
				'LEGAL_ACTION',
				'SALARY_DEDUCTION',
				'GRACE_PERIOD',
				'MANUAL_OVERRIDE'
			) NOT NULL DEFAULT 'NONE',
			grace_period_end_date DATE NULL,
			interest_freeze_remarks VARCHAR(255) NULL,

			legal_action_taken BOOLEAN NOT NULL DEFAULT FALSE,
			current_action_position TEXT NULL,
			remarks TEXT NULL,
			transferred_to_old_at DATE NULL,

			created_by BIGINT UNSIGNED NULL,
			updated_by BIGINT UNSIGNED NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

			INDEX idx_violators_group (violator_group),
			INDEX idx_violators_status (status_code),
			INDEX idx_violators_activity (payment_activity),
			INDEX idx_violators_faculty (faculty),
			INDEX idx_violators_department (department),
			INDEX idx_violators_vop_date (vop_date),
			INDEX idx_violators_last_name (last_name),

			CONSTRAINT chk_status_code CHECK (status_code BETWEEN 1 AND 7),
			CONSTRAINT chk_action_category CHECK (action_category IN ('01','02','03','04','05','06','07')),
			CONSTRAINT chk_nature_of_default CHECK (nature_of_default IS NULL OR nature_of_default BETWEEN 1 AND 3),
			CONSTRAINT chk_initial_bond_non_neg CHECK (initial_bond_value >= 0),
			CONSTRAINT chk_other_dues_non_neg CHECK (other_dues >= 0),
			CONSTRAINT fk_violators_created_by FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL,
			CONSTRAINT fk_violators_updated_by FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		// 5. Violator Sureties / Guarantors
		`CREATE TABLE IF NOT EXISTS violator_sureties (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			violator_id BIGINT UNSIGNED NOT NULL,
			surety_order TINYINT UNSIGNED NOT NULL,
			full_name VARCHAR(150) NOT NULL,
			address TEXT NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

			UNIQUE KEY uq_violator_surety_order (violator_id, surety_order),
			CONSTRAINT chk_surety_order CHECK (surety_order BETWEEN 1 AND 3),
			CONSTRAINT fk_sureties_violator FOREIGN KEY (violator_id) REFERENCES bond_violators(id) ON DELETE CASCADE
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		// 6. Receipt-Backed Monthly Payments Ledger
		`CREATE TABLE IF NOT EXISTS payments (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			violator_id BIGINT UNSIGNED NOT NULL,
			payment_year SMALLINT UNSIGNED NOT NULL,
			payment_month TINYINT UNSIGNED NOT NULL,
			payment_date DATE NOT NULL,

			receipt_number VARCHAR(50) NULL,
			receipt_type VARCHAR(30) NULL,
			payment_type ENUM('DIRECT', 'SALARY', 'UPF', 'GRATUITY') NOT NULL DEFAULT 'DIRECT',
			cheque_number VARCHAR(50) NULL,
			cheque_realised BOOLEAN NOT NULL DEFAULT TRUE,
			account_code VARCHAR(50) NULL,

			total_amount DECIMAL(15,2) NOT NULL,
			allocated_bond_value DECIMAL(15,2) NOT NULL DEFAULT 0.00,
			allocated_other_dues DECIMAL(15,2) NOT NULL DEFAULT 0.00,
			allocated_interest DECIMAL(15,2) NOT NULL DEFAULT 0.00,

			remarks VARCHAR(255) NULL,
			created_by BIGINT UNSIGNED NULL,
			updated_by BIGINT UNSIGNED NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

			INDEX idx_payments_violator_year (violator_id, payment_year),
			INDEX idx_payments_date (payment_date),
			INDEX idx_payments_receipt_no (receipt_number),

			CONSTRAINT chk_payment_month CHECK (payment_month BETWEEN 1 AND 12),
			CONSTRAINT chk_payment_amounts_non_neg CHECK (
				total_amount > 0
				AND allocated_bond_value >= 0
				AND allocated_other_dues >= 0
				AND allocated_interest >= 0
			),
			CONSTRAINT chk_payment_allocation_sum CHECK (
				total_amount = allocated_bond_value + allocated_other_dues + allocated_interest
			),
			CONSTRAINT fk_payments_violator FOREIGN KEY (violator_id) REFERENCES bond_violators(id) ON DELETE CASCADE,
			CONSTRAINT fk_payments_created_by FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL,
			CONSTRAINT fk_payments_updated_by FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		// 7. Two-Stage UPF Recovery Applications
		`CREATE TABLE IF NOT EXISTS upf_applications (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			violator_id BIGINT UNSIGNED NOT NULL,
			upf_submission_date DATE NOT NULL,
			effective_interest_year SMALLINT UNSIGNED NOT NULL,
			pending_upf_amount DECIMAL(15,2) NOT NULL,
			estimated_gratuity DECIMAL(15,2) NOT NULL DEFAULT 0.00,
			status ENUM('PENDING_UPF', 'SETTLED_UPF', 'REJECTED') NOT NULL DEFAULT 'PENDING_UPF',

			settled_date DATE NULL,
			actual_received_amount DECIMAL(15,2) NULL,
			receipt_number VARCHAR(50) NULL,
			settlement_payment_id BIGINT UNSIGNED NULL,

			remarks TEXT NULL,
			created_by BIGINT UNSIGNED NULL,
			updated_by BIGINT UNSIGNED NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

			INDEX idx_upf_violator_status (violator_id, status),
			INDEX idx_upf_submission_date (upf_submission_date),

			CONSTRAINT chk_pending_upf_non_neg CHECK (pending_upf_amount >= 0 AND estimated_gratuity >= 0),
			CONSTRAINT chk_settled_upf_non_neg CHECK (actual_received_amount IS NULL OR actual_received_amount >= 0),
			CONSTRAINT fk_upf_violator FOREIGN KEY (violator_id) REFERENCES bond_violators(id) ON DELETE CASCADE,
			CONSTRAINT fk_upf_settlement_payment FOREIGN KEY (settlement_payment_id) REFERENCES payments(id) ON DELETE SET NULL,
			CONSTRAINT fk_upf_created_by FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL,
			CONSTRAINT fk_upf_updated_by FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		// 8. Annual Compound Interest Ledger
		`CREATE TABLE IF NOT EXISTS annual_interest_ledgers (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			violator_id BIGINT UNSIGNED NOT NULL,
			interest_year SMALLINT UNSIGNED NOT NULL,
			calculation_date DATE NOT NULL,
			opening_principal_base DECIMAL(15,2) NOT NULL,
			pending_upf_deducted DECIMAL(15,2) NOT NULL DEFAULT 0.00,
			prior_unpaid_interest DECIMAL(15,2) NOT NULL DEFAULT 0.00,
			applied_rate DECIMAL(6,4) NOT NULL,
			interest_amount DECIMAL(15,2) NOT NULL DEFAULT 0.00,
			is_frozen BOOLEAN NOT NULL DEFAULT FALSE,
			freeze_reason VARCHAR(50) NULL,
			calculated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

			UNIQUE KEY uq_violator_interest_year (violator_id, interest_year),
			CONSTRAINT chk_interest_non_neg CHECK (interest_amount >= 0),
			CONSTRAINT fk_interest_violator FOREIGN KEY (violator_id) REFERENCES bond_violators(id) ON DELETE CASCADE
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		// 9. Historical Annual Summaries (2020-2025) for Report Table 1
		`CREATE TABLE IF NOT EXISTS historical_annual_summaries (
			year_end_date DATE PRIMARY KEY,
			period_label VARCHAR(60) NOT NULL,
			total_bond_liability DECIMAL(15,2) NOT NULL,
			amount_recovered DECIMAL(15,2) NOT NULL,
			total_outstanding_liability DECIMAL(15,2) NOT NULL,
			total_violators INT UNSIGNED NOT NULL,
			settled_violators INT UNSIGNED NOT NULL,
			remaining_violators INT UNSIGNED NOT NULL,
			notes VARCHAR(255) NULL,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,

		// 10. Immutable Append-Only System Audit Logs
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
			user_id BIGINT UNSIGNED NULL,
			user_email VARCHAR(191) NOT NULL,
			user_role VARCHAR(30) NOT NULL,
			action VARCHAR(60) NOT NULL,
			entity_type VARCHAR(50) NOT NULL,
			entity_identifier VARCHAR(60) NOT NULL,
			description VARCHAR(500) NOT NULL,
			old_values JSON NULL,
			new_values JSON NULL,
			ip_address VARCHAR(45) NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

			INDEX idx_audit_created_at (created_at),
			INDEX idx_audit_user_email (user_email),
			INDEX idx_audit_entity (entity_type, entity_identifier),
			INDEX idx_audit_action (action),

			CONSTRAINT fk_audit_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`,
	}

	for i, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			log.Fatalf("Migration failed at table #%d: %v", i+1, err)
		}
	}
	log.Println("All 10 MySQL tables verified/created successfully.")

	seedMasterAdmin(db, cfg)
	seedInterestRates(db)
	seedHistoricalSummaries(db)
}

func seedMasterAdmin(db *sql.DB, cfg *configs.Config) {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'MASTER_ADMIN'").Scan(&count); err != nil {
		log.Fatalf("Failed checking MASTER_ADMIN user: %v", err)
	}
	if count > 0 {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.InitialAdminPassword), 12)
	if err != nil {
		log.Fatalf("Failed hashing initial admin password: %v", err)
	}

	_, err = db.Exec(
		"INSERT INTO users (email, password_hash, full_name, role, is_active) VALUES (?, ?, ?, 'MASTER_ADMIN', TRUE)",
		cfg.InitialAdminEmail,
		string(hash),
		cfg.InitialAdminName,
	)
	if err != nil {
		log.Fatalf("Failed seeding MASTER_ADMIN: %v", err)
	}
	log.Printf("Seeded initial MASTER_ADMIN account (%s)", cfg.InitialAdminEmail)
}

func seedInterestRates(db *sql.DB) {
	rates := []struct {
		year          int
		rate          float64
		circularRef   string
		effectiveFrom string
	}{
		{2024, 14.2100, "UGC Finance Circular Letter No. 01/2024 (CBSL AWLR as at 31.12.2023)", "2024-01-01"},
		{2025, 11.9300, "UGC Finance Circular Letter No. 01/2024 (CBSL AWLR as at 31.12.2024)", "2025-01-01"},
	}

	for _, r := range rates {
		_, err := db.Exec(
			`INSERT IGNORE INTO annual_interest_rates (rate_year, awlr_rate, circular_ref, effective_from)
			 VALUES (?, ?, ?, ?)`,
			r.year, r.rate, r.circularRef, r.effectiveFrom,
		)
		if err != nil {
			log.Fatalf("Failed seeding interest rate for %d: %v", r.year, err)
		}
	}
}

func seedHistoricalSummaries(db *sql.DB) {
	rows := []struct {
		date        string
		label       string
		totalLiab   float64
		recovered   float64
		outstanding float64
		totalViol   int
		settled     int
		remaining   int
	}{
		{"2020-12-31", "2020.12.31", 126426345.18, 11398753.09, 115027592.09, 38, 0, 38},
		{"2021-12-31", "2021.12.31", 134091435.40, 28017781.31, 106073654.09, 44, 6, 38},
		{"2022-12-31", "2022.12.31", 270566488.06, 56652435.27, 213914052.79, 59, 8, 51},
		{"2023-12-31", "2023.12.31", 396350561.80, 115326086.64, 281024475.16, 66, 21, 45},
		{"2024-12-31", "2024.12.31", 425662356.53, 136908422.49, 288753934.04, 67, 16, 51},
		{"2025-12-31", "2025.12.31", 521367145.75, 201689906.54, 319677239.21, 77, 20, 57},
	}

	for _, s := range rows {
		_, err := db.Exec(
			`INSERT IGNORE INTO historical_annual_summaries
			 (year_end_date, period_label, total_bond_liability, amount_recovered, total_outstanding_liability, total_violators, settled_violators, remaining_violators)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			s.date, s.label, s.totalLiab, s.recovered, s.outstanding, s.totalViol, s.settled, s.remaining,
		)
		if err != nil {
			log.Fatalf("Failed seeding historical summary %s: %v", s.date, err)
		}
	}
	fmt.Println("Database migrations and initial seed data completed.")
}
