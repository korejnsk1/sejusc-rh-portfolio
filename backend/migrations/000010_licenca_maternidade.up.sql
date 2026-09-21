-- tipo: generaliza funcionario_ferias/estagiario_ferias (000001/000009) pra
-- guardar também licença maternidade, que tem exatamente a mesma mecânica
-- prática de férias (um período de datas marcado na folha de frequência) —
-- só muda o rótulo mostrado ("FÉRIAS" vs "LICENÇA MATERNIDADE", ver
-- frequencia.Situacao). Lista fechada (mesmo padrão de status/vinculo/
-- grau_instrucao) em vez de texto livre. DEFAULT 'ferias' pra não quebrar
-- os registros já existentes, que nasceram todos como férias.
ALTER TABLE funcionario_ferias
    ADD COLUMN tipo ENUM('ferias', 'licenca_maternidade') NOT NULL DEFAULT 'ferias' AFTER data_fim;

ALTER TABLE estagiario_ferias
    ADD COLUMN tipo ENUM('ferias', 'licenca_maternidade') NOT NULL DEFAULT 'ferias' AFTER data_fim;
