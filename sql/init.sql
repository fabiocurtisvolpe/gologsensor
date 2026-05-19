CREATE TABLE IF NOT EXISTS log_sensor
(
    id        BIGSERIAL PRIMARY KEY,
    mac       VARCHAR(12) NOT NULL,
    data_hora TIMESTAMP   NOT NULL,
    s1        BIGINT      NOT NULL,
    s2        BIGINT      NOT NULL,
    s3        BIGINT      NOT NULL
);
