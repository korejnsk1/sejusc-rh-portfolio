-- Reverte 000004: volta secretaria_lotacao como texto livre, dropa
-- setor_id/FK, dropa a tabela setores. Ordem inversa da up.sql —
-- precisa reconstruir o texto (via JOIN) antes de poder derrubar a
-- tabela que ele referencia.
ALTER TABLE funcionarios
    ADD COLUMN secretaria_lotacao VARCHAR(255) DEFAULT NULL AFTER setor_id;

UPDATE funcionarios f
JOIN setores s ON s.id = f.setor_id
SET f.secretaria_lotacao = s.nome;

ALTER TABLE funcionarios
    DROP FOREIGN KEY fk_funcionarios_setor,
    DROP KEY idx_funcionarios_setor_id,
    DROP COLUMN setor_id;

ALTER TABLE estagiarios
    ADD COLUMN secretaria_lotacao VARCHAR(255) DEFAULT NULL AFTER setor_id;

UPDATE estagiarios e
JOIN setores s ON s.id = e.setor_id
SET e.secretaria_lotacao = s.nome;

ALTER TABLE estagiarios
    DROP FOREIGN KEY fk_estagiarios_setor,
    DROP KEY idx_estagiarios_setor_id,
    DROP COLUMN setor_id;

DROP TABLE setores;
