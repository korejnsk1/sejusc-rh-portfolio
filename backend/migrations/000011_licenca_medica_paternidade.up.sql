-- Amplia o ENUM de tipo (000010) com mais dois tipos de licença — mesma
-- mecânica prática de férias/licença maternidade, só muda o rótulo (ver
-- frequencia.Situacao). MODIFY COLUMN preserva os valores já gravados
-- ('ferias'/'licenca_maternidade' continuam válidos) e o DEFAULT.
ALTER TABLE funcionario_ferias
    MODIFY COLUMN tipo ENUM('ferias', 'licenca_maternidade', 'licenca_paternidade', 'licenca_medica') NOT NULL DEFAULT 'ferias';

ALTER TABLE estagiario_ferias
    MODIFY COLUMN tipo ENUM('ferias', 'licenca_maternidade', 'licenca_paternidade', 'licenca_medica') NOT NULL DEFAULT 'ferias';
