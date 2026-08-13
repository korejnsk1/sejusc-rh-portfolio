-- Adiciona o tamanho do arquivo em bytes a `documentos` — não existia na
-- migration inicial (000001) e é útil pra listar documentos sem precisar
-- ler cada arquivo do disco só pra saber o tamanho.
ALTER TABLE documentos
    ADD COLUMN tamanho_bytes BIGINT UNSIGNED DEFAULT NULL AFTER checksum_sha256;
