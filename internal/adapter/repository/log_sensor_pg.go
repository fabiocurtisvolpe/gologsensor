package repository

import (
	"context"
	"database/sql"
	"log-sensor/internal/domain"
	"time"
)

type LogSensorPgRepository struct {
	db  *sql.DB
	ins *sql.Stmt
}

func NewLogSensorPgRepository(db *sql.DB) *LogSensorPgRepository {
	// Preparar statement uma única vez na inicialização
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	stmt, err := db.PrepareContext(ctx, `
        INSERT INTO log_sensor (mac, data_hora, s1, s2, s3)
        VALUES ($1, $2, $3, $4, $5)
    `)
	if err != nil {
		// Em caso de erro, retorna repositório com stmt nil
		// Save() fará fallback para ExecContext sem prepared statement
		return &LogSensorPgRepository{db: db, ins: nil}
	}

	return &LogSensorPgRepository{db: db, ins: stmt}
}

func (r *LogSensorPgRepository) Save(log domain.LogSensor) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if r.ins != nil {
		// Usar prepared statement se disponível
		_, err := r.ins.ExecContext(ctx, log.Mac, log.DataHora, log.S1, log.S2, log.S3)
		return err
	}

	// Fallback para query direta se prepared statement falhar
	_, err := r.db.ExecContext(ctx, `
        INSERT INTO log_sensor (mac, data_hora, s1, s2, s3)
        VALUES ($1, $2, $3, $4, $5)
    `, log.Mac, log.DataHora, log.S1, log.S2, log.S3)
	return err
}
