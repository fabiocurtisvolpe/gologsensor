package usecase

import (
	"errors"
	"log-sensor/internal/domain"
	"strconv"
	"time"
)

type CreateLogSensorUseCase struct {
	repo domain.LogSensorRepository
}

func NewCreateLogSensorUseCase(r domain.LogSensorRepository) *CreateLogSensorUseCase {
	return &CreateLogSensorUseCase{repo: r}
}

// parsePayload extrai e valida os dados de um payload
// Formato esperado: #AABBCCDDEEFF20250101123045S10000000001S20000000002S30000000003
func (uc *CreateLogSensorUseCase) parsePayload(payload string) (domain.LogSensor, error) {
	if len(payload) != 63 {
		return domain.LogSensor{}, errors.New("tamanho inválido")
	}

	if payload[0] != '#' {
		return domain.LogSensor{}, errors.New("payload inválido")
	}

	p := payload[1:]

	mac := p[0:12]
	dataStr := p[12:26] // yyyyMMddHHmmss

	layout := "20060102150405"
	dataHora, err := time.Parse(layout, dataStr)
	if err != nil {
		return domain.LogSensor{}, err
	}

	s1Str := p[26:38]
	s2Str := p[38:50]
	s3Str := p[50:]

	if s1Str[0] != 'S' || s1Str[1] != '1' {
		return domain.LogSensor{}, errors.New("esperado S1")
	}
	if s2Str[0] != 'S' || s2Str[1] != '2' {
		return domain.LogSensor{}, errors.New("esperado S2")
	}
	if s3Str[0] != 'S' || s3Str[1] != '3' {
		return domain.LogSensor{}, errors.New("esperado S3")
	}

	s1, err := strconv.ParseInt(s1Str[2:], 10, 64)
	if err != nil {
		return domain.LogSensor{}, err
	}
	s2, err := strconv.ParseInt(s2Str[2:], 10, 64)
	if err != nil {
		return domain.LogSensor{}, err
	}
	s3, err := strconv.ParseInt(s3Str[2:], 10, 64)
	if err != nil {
		return domain.LogSensor{}, err
	}

	return domain.LogSensor{
		Mac:      mac,
		DataHora: dataHora,
		S1:       s1,
		S2:       s2,
		S3:       s3,
	}, nil
}

// Execute processa um único payload
func (uc *CreateLogSensorUseCase) Execute(payload string) error {
	log, err := uc.parsePayload(payload)
	if err != nil {
		return err
	}

	return uc.repo.Save(log)
}
