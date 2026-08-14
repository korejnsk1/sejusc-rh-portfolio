-- Substitui `secretaria_lotacao` (texto livre, sem catálogo nem
-- validação — "SEAI" e "S.E.A.I" viravam dois "setores" diferentes por
-- acidente) por uma tabela de verdade, referenciada por FK. Sem
-- deleted_at/DELETE — mesmo padrão de `usuarios`: "apagar" um setor é só
-- desativar (`ativo=0`), nunca some de fato porque funcionários e
-- estagiários apontam pra ele. `ON DELETE RESTRICT` (padrão implícito do
-- MySQL, sem cláusula) já impede um DELETE físico enquanto alguém
-- referenciar o setor — não precisa checar isso na aplicação.
CREATE TABLE setores (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    nome       VARCHAR(255)    NOT NULL,
    ativo      TINYINT(1)      NOT NULL DEFAULT 1,
    created_at TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    UNIQUE KEY uq_setores_nome (nome)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Semeia a tabela com todo valor distinto já usado em produção, nas duas
-- tabelas (UNION, não UNION ALL, já deduplica entre funcionarios e
-- estagiarios).
INSERT INTO setores (nome)
SELECT DISTINCT secretaria_lotacao FROM (
    SELECT secretaria_lotacao FROM funcionarios
    WHERE secretaria_lotacao IS NOT NULL AND secretaria_lotacao <> ''
    UNION
    SELECT secretaria_lotacao FROM estagiarios
    WHERE secretaria_lotacao IS NOT NULL AND secretaria_lotacao <> ''
) AS lotacoes_existentes;

-- funcionarios: adiciona setor_id, faz o backfill por nome, só então
-- troca a coluna de texto pela FK (nesta ordem — precisa do texto ainda
-- presente pra casar com `setores.nome` no UPDATE).
ALTER TABLE funcionarios
    ADD COLUMN setor_id BIGINT UNSIGNED DEFAULT NULL AFTER secretaria_lotacao,
    ADD KEY idx_funcionarios_setor_id (setor_id);

UPDATE funcionarios f
JOIN setores s ON s.nome = f.secretaria_lotacao
SET f.setor_id = s.id;

ALTER TABLE funcionarios
    DROP COLUMN secretaria_lotacao,
    ADD CONSTRAINT fk_funcionarios_setor FOREIGN KEY (setor_id) REFERENCES setores (id);

-- estagiarios: mesma sequência.
ALTER TABLE estagiarios
    ADD COLUMN setor_id BIGINT UNSIGNED DEFAULT NULL AFTER secretaria_lotacao,
    ADD KEY idx_estagiarios_setor_id (setor_id);

UPDATE estagiarios e
JOIN setores s ON s.nome = e.secretaria_lotacao
SET e.setor_id = s.id;

ALTER TABLE estagiarios
    DROP COLUMN secretaria_lotacao,
    ADD CONSTRAINT fk_estagiarios_setor FOREIGN KEY (setor_id) REFERENCES setores (id);
