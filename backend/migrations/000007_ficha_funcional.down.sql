ALTER TABLE funcionarios
    DROP COLUMN grau_instrucao;

ALTER TABLE setores
    DROP FOREIGN KEY fk_setores_setor_pai,
    DROP KEY idx_setores_setor_pai_id,
    DROP COLUMN setor_pai_id;
