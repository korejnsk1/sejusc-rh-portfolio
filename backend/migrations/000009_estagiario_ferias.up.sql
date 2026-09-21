-- estagiario_ferias: mesmo papel de funcionario_ferias (migrations/000001),
-- mas nasce só com datas de verdade (data_inicio/data_fim) — sem os campos
-- de texto livre legados (periodo_aquisicao/periodo_utilizacao), que só
-- existem no lado de funcionário por causa de dados históricos já
-- cadastrados assim. Usada pra marcar os dias como "FÉRIAS" na folha de
-- frequência do estagiário, independente do recesso acadêmico
-- (recesso_inicio/recesso_final, já existente em `estagiarios`).
CREATE TABLE estagiario_ferias (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    estagiario_id BIGINT UNSIGNED NOT NULL,
    data_inicio   DATE            DEFAULT NULL,
    data_fim      DATE            DEFAULT NULL,
    created_at    TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_estagiario_ferias_estagiario_id (estagiario_id),
    CONSTRAINT fk_estagiario_ferias_estagiario FOREIGN KEY (estagiario_id) REFERENCES estagiarios (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
