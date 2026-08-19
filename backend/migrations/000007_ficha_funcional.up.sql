-- Motivado por um modelo real de "Ficha Funcional" trazido pelo usuário
-- (18/08/2026) — dois campos que a ficha exige e o sistema ainda não
-- tinha em lugar nenhum.

-- setor_pai_id: setores hoje são uma lista plana (migrations/000004), mas
-- a ficha tem um campo "EXECUTIVA/PASTA" que é a divisão de TOPO da
-- hierarquia organizacional de um setor (ex.: o setor "GTI" fica dentro
-- de "DEADM", que fica dentro de "SECEX" — "SECEX" é a Executiva/Pasta).
-- Auto-referência simples (adjacency list) em vez de uma tabela de
-- hierarquia própria — suficiente pra caminhar até a raiz (setor sem pai)
-- em runtime (ver SetorRepository.ResolverExecutivaPasta). Nullable e sem
-- valor padrão: todos os 145 setores já existentes nascem sem pai
-- (equivalente a "já são de topo") — quem quiser a hierarquia de verdade
-- cadastra aos poucos pela tela de administração, nada quebra enquanto
-- isso não acontece.
ALTER TABLE setores
    ADD COLUMN setor_pai_id BIGINT UNSIGNED DEFAULT NULL AFTER nome,
    ADD KEY idx_setores_setor_pai_id (setor_pai_id),
    ADD CONSTRAINT fk_setores_setor_pai FOREIGN KEY (setor_pai_id) REFERENCES setores (id) ON DELETE SET NULL;

-- grau_instrucao: não existia nenhuma coluna equivalente (nem sequer no
-- schema herdado do V3) — campo novo de verdade, não um gap de
-- mapeamento como os outros desta rodada. Lista fechada (decisão do
-- usuário) em vez de texto livre, mesmo padrão de `status`/`vinculo`.
ALTER TABLE funcionarios
    ADD COLUMN grau_instrucao ENUM(
        'fundamental_incompleto', 'fundamental_completo',
        'medio_incompleto', 'medio_completo',
        'superior_incompleto', 'superior_completo',
        'pos_graduacao', 'mestrado', 'doutorado'
    ) DEFAULT NULL AFTER estado_civil;
