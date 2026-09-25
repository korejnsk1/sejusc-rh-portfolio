-- Reverte pro ENUM de 000010 — só é seguro se nenhuma linha usa os dois
-- tipos novos ainda (senão a MODIFY falha, comportamento correto do MySQL:
-- não trunca dado silenciosamente pra um valor de ENUM que deixou de existir).
ALTER TABLE funcionario_ferias
    MODIFY COLUMN tipo ENUM('ferias', 'licenca_maternidade') NOT NULL DEFAULT 'ferias';

ALTER TABLE estagiario_ferias
    MODIFY COLUMN tipo ENUM('ferias', 'licenca_maternidade') NOT NULL DEFAULT 'ferias';
