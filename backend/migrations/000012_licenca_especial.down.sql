-- Reverte pro ENUM de 000011 — só é seguro se nenhuma linha usa
-- 'licenca_especial' ainda (senão a MODIFY falha, comportamento correto do
-- MySQL: não trunca dado silenciosamente).
ALTER TABLE funcionario_ferias
    MODIFY COLUMN tipo ENUM('ferias', 'licenca_maternidade', 'licenca_paternidade', 'licenca_medica') NOT NULL DEFAULT 'ferias';

ALTER TABLE estagiario_ferias
    MODIFY COLUMN tipo ENUM('ferias', 'licenca_maternidade', 'licenca_paternidade', 'licenca_medica') NOT NULL DEFAULT 'ferias';
