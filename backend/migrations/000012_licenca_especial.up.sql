-- Amplia o ENUM de tipo (000010/000011) com licença especial — mesma
-- mecânica prática de férias/demais licenças, só muda o rótulo (ver
-- frequencia.Situacao). MODIFY COLUMN preserva os valores já gravados e o
-- DEFAULT.
ALTER TABLE funcionario_ferias
    MODIFY COLUMN tipo ENUM('ferias', 'licenca_maternidade', 'licenca_paternidade', 'licenca_medica', 'licenca_especial') NOT NULL DEFAULT 'ferias';

ALTER TABLE estagiario_ferias
    MODIFY COLUMN tipo ENUM('ferias', 'licenca_maternidade', 'licenca_paternidade', 'licenca_medica', 'licenca_especial') NOT NULL DEFAULT 'ferias';
