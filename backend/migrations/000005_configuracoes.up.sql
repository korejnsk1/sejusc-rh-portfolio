-- Configurações globais do sistema (hoje só a URL do painel Power BI do
-- Dashboard, que antes vinha hard-coded no frontend). Linha única
-- (id sempre 1, travado pelo CHECK) em vez de uma tabela chave/valor
-- genérica — não há necessidade de mais de uma configuração ainda, e uma
-- tabela chave/valor exigiria parsing de tipo em cada leitura pra um único
-- campo. Se surgirem mais configurações, essa tabela ganha novas colunas.
CREATE TABLE configuracoes (
    id            TINYINT UNSIGNED NOT NULL,
    painel_bi_url VARCHAR(2048)    NOT NULL DEFAULT '',
    updated_por   BIGINT UNSIGNED  DEFAULT NULL,
    updated_at    TIMESTAMP        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    CONSTRAINT chk_configuracoes_singleton CHECK (id = 1),
    CONSTRAINT fk_configuracoes_updated_por FOREIGN KEY (updated_por) REFERENCES usuarios (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Semeia a linha única com a URL que já estava hard-coded em
-- frontend/src/pages/Dashboard.jsx, pra não regredir o comportamento atual
-- assim que essa migration rodar.
INSERT INTO configuracoes (id, painel_bi_url) VALUES (
    1,
    'https://app.powerbi.com/view?r=eyJrIjoiMWFlZWRmYzItOGRiOC00ZjU0LWIzOTgtMzMzYjc5OTk1NDc0IiwidCI6Ijg1NDczOTk4LTFmODEtNDAxMS1iYzk3LTg3YWUwNGU2MTIwNCJ9'
);
