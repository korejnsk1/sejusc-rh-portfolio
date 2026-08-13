-- Suporta logout/revogação de refresh token: como o refresh token é um
-- JWT stateless (sem tabela de sessões), a forma mais simples de revogar
-- é guardar "revogado a partir de quando" no próprio usuário — qualquer
-- refresh token emitido ANTES desse instante passa a ser rejeitado, sem
-- precisar rastrear tokens individuais. Cobre todas as sessões do
-- usuário de uma vez (não distingue por dispositivo) — suficiente pro
-- caso de uso deste sistema.
ALTER TABLE usuarios
    ADD COLUMN sessoes_revogadas_em DATETIME DEFAULT NULL AFTER ultimo_login_em;
