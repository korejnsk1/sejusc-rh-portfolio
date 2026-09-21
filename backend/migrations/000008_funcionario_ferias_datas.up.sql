-- data_inicio/data_fim: datas reais do período de férias, além dos campos
-- de texto livre já existentes (periodo_aquisicao/periodo_utilizacao, que
-- continuam existindo — não removidos, registros antigos não têm data).
-- Sem uma data de verdade não dava pra marcar os dias de férias na folha
-- de frequência (o mesmo problema que recesso_inicio/recesso_final de
-- estagiário já resolve, ver migrations/000001 e frequencia/dias_uteis.go).
ALTER TABLE funcionario_ferias
    ADD COLUMN data_inicio DATE DEFAULT NULL AFTER periodo_utilizacao,
    ADD COLUMN data_fim DATE DEFAULT NULL AFTER data_inicio;
